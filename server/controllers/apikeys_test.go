package controllers

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"hammond/db"
)

func (a *testApp) withKey(key, method, path string, body any) *httptest.ResponseRecorder {
	a.t.Helper()
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/api"+path, strings.NewReader(string(payload)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	w := httptest.NewRecorder()
	a.r.ServeHTTP(w, req)
	return w
}

func (a *testApp) newKey(u *db.User, canWrite bool) (key, id string) {
	a.t.Helper()
	var out struct {
		Key    string
		ApiKey db.ApiKey
	}
	json.Unmarshal(a.want(201, u, "POST", "/me/apikeys", map[string]any{"name": "test", "canWrite": canWrite}).Body.Bytes(), &out)
	if !strings.HasPrefix(out.Key, "hmd_") {
		a.t.Fatal("no key")
	}
	return out.Key, out.ApiKey.ID
}

func TestApiKeys(t *testing.T) {
	a := newTestApp(t)
	admin, anna := a.user("admin", db.ADMIN), a.user("anna", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	read, readID := a.newKey(anna, false)
	write, _ := a.newKey(anna, true)

	status := func(want int, key, method, path string, body any) {
		t.Helper()
		if w := a.withKey(key, method, path, body); w.Code != want {
			t.Errorf("%s %s = %d, want %d: %s", method, path, w.Code, want, w.Body)
		}
	}
	status(200, read, "GET", "/me/vehicles", nil)
	status(200, read, "GET", "/vehicles/"+vehicle+"/fillups", nil)
	status(403, read, "POST", "/vehicles/"+vehicle+"/fillups", fillupBody(vehicle, anna.ID))
	status(201, write, "POST", "/vehicles/"+vehicle+"/fillups", fillupBody(vehicle, anna.ID))
	status(403, write, "DELETE", "/vehicles/"+vehicle, nil)
	status(403, write, "POST", "/me/apikeys", map[string]any{"name": "more"})
	status(403, write, "POST", "/changePassword", map[string]string{"oldPassword": "x", "newPassword": "yyyyyyyy"})
	status(401, "hmd_not-a-key", "GET", "/me/vehicles", nil)
	if w := a.withKey(read, "GET", "/me/vehicles", nil); !strings.Contains(w.Body.String(), "panda") {
		t.Error("the key does not act as its user")
	}

	adminKey, _ := a.newKey(admin, true)
	status(403, adminKey, "GET", "/users", nil)
	status(403, adminKey, "GET", "/backups", nil)
	status(403, adminKey, "POST", "/settings", map[string]string{})

	// Keys are per user, and stop with the user or when deleted.
	a.want(404, admin, "DELETE", "/me/apikeys/"+readID, nil)
	a.want(200, anna, "DELETE", "/me/apikeys/"+readID, nil)
	status(401, read, "GET", "/me/vehicles", nil)
	a.want(200, admin, "POST", "/users/"+anna.ID+"/disable", nil)
	status(401, write, "GET", "/me/vehicles", nil)
}

func TestCalendar(t *testing.T) {
	a := newTestApp(t)
	anna := a.user("anna", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	a.want(200, anna, "POST", "/vehicles/"+vehicle+"/reminders", map[string]any{"title": "Bollo, auto", "dueDate": "2027-03-31"})
	key, _ := a.newKey(anna, false)

	w := a.do(nil, "GET", "/calendar/"+key+".ics", nil)
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(body, "DTSTART;VALUE=DATE:20270331") || !strings.Contains(body, `SUMMARY:panda: Bollo\, auto`) {
		t.Fatalf("calendar = %d: %s", w.Code, body)
	}
	a.want(404, nil, "GET", "/calendar/hmd_wrong.ics", nil)

	// The token of the calendar opens nothing else, and stops with its key.
	var created struct {
		Calendar string
		ApiKey   db.ApiKey
	}
	json.Unmarshal(a.want(201, anna, "POST", "/me/apikeys", map[string]any{"name": "cal", "canWrite": true}).Body.Bytes(), &created)
	a.want(200, nil, "GET", "/calendar/"+created.Calendar+".ics", nil)
	a.want(404, nil, "GET", "/calendar/"+created.Calendar+"0.ics", nil)
	a.want(404, nil, "GET", "/calendar/"+created.ApiKey.ID+".ics", nil)
	if w := a.withKey(created.Calendar, "GET", "/me/vehicles", nil); w.Code != 401 {
		t.Errorf("the calendar token reads vehicles: %d", w.Code)
	}
	a.want(200, anna, "DELETE", "/me/apikeys/"+created.ApiKey.ID, nil)
	a.want(404, nil, "GET", "/calendar/"+created.Calendar+".ics", nil)
	if w := a.want(200, nil, "GET", "/openapi.yaml", nil); !strings.Contains(w.Body.String(), "/vehicles/{id}/fillups") {
		t.Error("no API description")
	}
}

func TestApiKeyRoutesExist(t *testing.T) {
	a := newTestApp(t)
	routes := map[string]bool{}
	for _, r := range a.r.Routes() {
		routes[r.Method+" "+r.Path] = true
	}
	for path := range apiKeyReads {
		if !routes["GET "+path] {
			t.Errorf("no route GET %s", path)
		}
	}
	for route := range apiKeyWrites {
		if !routes[route] {
			t.Errorf("no route %s", route)
		}
	}
}
