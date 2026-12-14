package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"hammond/db"
	"hammond/models"
	"hammond/service"

	"github.com/gin-gonic/gin"
)

func TestNotifications(t *testing.T) {
	a := newTestApp(t)
	ann, bob := a.user("ann", db.USER), a.user("bob", db.USER)
	car := idOf(t, a.want(201, ann, "POST", "/vehicles", vehicleBody("Panda")))
	url := "/vehicles/" + car + "/reminders"

	var sent []string
	down := false
	server := func(name string) *httptest.Server {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Topic, Message string
				Reminders      []models.ReminderModel
			}
			json.NewDecoder(r.Body).Decode(&body)
			if name == "ntfy" && down {
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			if name == "ntfy" && r.Header.Get("Authorization") != "Bearer secret" {
				t.Error("no token")
			}
			for _, reminder := range body.Reminders {
				body.Message += reminder.Title
			}
			sent = append(sent, name+" "+body.Topic+" "+body.Message)
		}))
		t.Cleanup(s.Close)
		return s
	}
	morning := time.Date(2026, 1, 1, 8, 0, 0, 0, time.Local)
	run := func(now time.Time, want ...string) {
		t.Helper()
		sent = nil
		service.NotifyReminders(now)
		if got := strings.Join(sent, "; "); got != strings.Join(want, "; ") {
			t.Errorf("sent %q, want %q", got, want)
		}
	}

	a.want(422, ann, "POST", "/me/notifications/test", nil)
	t.Setenv("NTFY_URL", server("ntfy").URL+"/")
	t.Setenv("NTFY_TOKEN", "secret")
	t.Setenv("NOTIFY_WEBHOOK_URL", server("hook").URL)
	a.want(422, ann, "PUT", "/me/notifications", gin.H{"ntfyTopic": "../x"})
	for _, u := range []*db.User{ann, bob} {
		a.want(200, u, "PUT", "/me/notifications", gin.H{"ntfyTopic": u.Name, "language": "it"})
	}
	if body := a.want(200, ann, "GET", "/me/notifications", nil).Body.String(); !strings.Contains(body, `"ntfyTopic":"ann"`) || !strings.Contains(body, `"emailAvailable":false`) {
		t.Errorf("settings: %s", body)
	}
	if body := a.want(200, ann, "GET", "/vehicles/"+car, nil).Body.String(); strings.Contains(body, "ntfyTopic") {
		t.Error("the topic is visible to the other users of the vehicle")
	}
	a.want(200, ann, "POST", "/me/notifications/test", nil)

	id := idOf(t, a.want(200, ann, "POST", url, gin.H{"title": "Bollo", "dueDate": "2020-01-31", "dueOdo": 900000, "repeatMonths": 12}))
	a.want(200, ann, "POST", url, gin.H{"title": "Later", "dueOdo": 900000})
	run(morning.Add(-time.Hour)) // too early
	down = true
	run(morning, "hook  Bollo")
	down = false
	overdue := "ntfy ann Bollo (Panda): scaduta, 2020-01-31, 900000 mi"
	run(morning, overdue) // again, only where it failed
	run(morning)

	// A new due date is a new notification.
	soon := time.Now().AddDate(0, 0, 10).Format(models.DayLayout)
	a.want(200, ann, "PUT", url+"/"+id, gin.H{"title": "Bollo", "dueDate": soon, "repeatMonths": 12})
	run(morning, "ntfy ann Bollo (Panda): in scadenza, "+soon, "hook  Bollo")
	db.DB.Model(&db.Vehicle{}).Where("id = ?", car).Update("is_archived", true)
	db.DB.Where("1 = 1").Delete(&db.ReminderNotice{})
	run(morning)

	a.want(200, ann, "DELETE", url+"/"+id, nil)
	run(morning)
	if n := count(t, &db.ReminderNotice{}); n != 0 {
		t.Errorf("%d notices of deleted reminders", n)
	}
}
