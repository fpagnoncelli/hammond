package controllers

import (
	"encoding/json"
	"testing"

	"hammond/db"
	"hammond/models"

	"github.com/gin-gonic/gin"
)

func TestReminders(t *testing.T) {
	a := newTestApp(t)
	ann, bob := a.user("ann", db.USER), a.user("bob", db.USER)
	car := idOf(t, a.want(201, ann, "POST", "/vehicles", vehicleBody("car")))
	url := "/vehicles/" + car + "/reminders"
	mine := func(u *db.User) (out []models.ReminderModel) {
		if err := json.Unmarshal(a.want(200, u, "GET", "/me/reminders", nil).Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	tax := gin.H{"title": "Tax", "dueDate": "2020-01-31", "repeatMonths": 1200}
	id := idOf(t, a.want(200, ann, "POST", url, tax))
	a.want(200, ann, "POST", url, gin.H{"title": "Tyres", "dueOdo": 90000})
	a.want(422, ann, "POST", url, gin.H{"title": "Never"})
	a.want(422, ann, "POST", url, gin.H{"title": "Bad date", "dueDate": "31/01/2020"})

	for _, r := range [][2]string{{"GET", ""}, {"POST", ""}, {"PUT", "/" + id}, {"DELETE", "/" + id}, {"POST", "/" + id + "/done"}} {
		a.want(404, bob, r[0], url+r[1], tax)
	}
	if got := mine(bob); len(got) != 0 {
		t.Errorf("bob sees %v", got)
	}
	if got := mine(ann); len(got) != 2 || got[0].Title != "Tax" || got[0].Status != models.ReminderOverdue || got[0].VehicleName != "car" {
		t.Errorf("reminders: %+v", got)
	}

	// Done with an amount: an expense, and the next date.
	a.want(200, ann, "POST", url+"/"+id+"/done", gin.H{"date": "2026-01-10", "amount": 150.5})
	var expense db.Expense
	db.DB.First(&expense)
	if expense.ExpenseType != "Tax" || expense.Amount != 150.5 || expense.UserID != ann.ID || expense.Currency != "EUR" {
		t.Errorf("expense: %+v", expense)
	}
	if got := mine(ann); got[0].DueDate != "2120-01-31" || got[0].Status != models.ReminderLater {
		t.Errorf("after it was done: %+v", got[0])
	}

	// Without repetition it goes away, and without an amount there is no expense.
	a.want(200, ann, "PUT", url+"/"+id, gin.H{"title": "Tax", "dueDate": "2027-01-31"})
	a.want(200, ann, "POST", url+"/"+id+"/done", gin.H{"date": "2027-01-10"})
	if len(mine(ann)) != 1 || count(t, &db.Expense{}) != 1 {
		t.Error("the reminder is still there, or an expense was created")
	}
	a.want(200, ann, "DELETE", "/vehicles/"+car, nil)
	if n := count(t, &db.Reminder{}); n != 0 {
		t.Errorf("%d reminders left by the deleted vehicle", n)
	}
}
