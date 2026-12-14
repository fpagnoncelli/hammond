package controllers

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"

	"hammond/db"
	"hammond/models"
	"hammond/service"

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

func TestAutomaticExpenses(t *testing.T) {
	a := newTestApp(t)
	ann, bob := a.user("ann", db.USER), a.user("bob", db.USER)
	db.DB.Model(bob).Update("currency", "USD")
	car := idOf(t, a.want(201, ann, "POST", "/vehicles", vehicleBody("car")))
	a.want(200, ann, "POST", "/vehicles/"+car+"/users/"+bob.ID, gin.H{})
	url := "/vehicles/" + car + "/reminders"
	day := func(months int) string { return time.Now().AddDate(0, months, 0).Format(models.DayLayout) }
	loan := func(changes gin.H) gin.H {
		r := gin.H{"title": "Loan", "dueDate": day(0), "repeatMonths": 1, "amount": 200, "autoExpense": true}
		maps.Copy(r, changes)
		return r
	}
	for _, wrong := range []gin.H{{"dueDate": "2020-01-01"}, {"amount": 0}, {"dueOdo": 10}, {"repeatDistance": 10}} {
		a.want(422, ann, "POST", url, loan(wrong))
	}

	// Due today: recorded at once, and only once.
	id := idOf(t, a.want(200, bob, "POST", url, loan(nil)))
	service.RecordDueExpenses()
	var expense db.Expense
	db.DB.First(&expense)
	if n := count(t, &db.Expense{}); n != 1 || expense.UserID != bob.ID || expense.Currency != "USD" || expense.ExpenseType != "Loan" || expense.Amount != 200 {
		t.Fatalf("%d expenses, the first is %+v", n, expense)
	}

	// Hammond was off for a while, and Bob no longer uses the car.
	a.want(200, ann, "DELETE", "/vehicles/"+car+"/users/"+bob.ID, nil)
	db.DB.Model(&db.Reminder{}).Where("id = ?", id).Updates(map[string]any{"due_date": "2025-01-31", "due_day": 31, "repeat_until": "2025-04-15"})
	db.DB.Model(&db.Vehicle{}).Where("id = ?", car).Update("is_archived", true)
	service.RecordDueExpenses()
	if n := count(t, &db.Expense{}); n != 1 {
		t.Errorf("%d expenses on an archived vehicle", n)
	}
	db.DB.Model(&db.Vehicle{}).Where("id = ?", car).Update("is_archived", false)
	service.RecordDueExpenses()
	service.RecordDueExpenses()
	var expenses []db.Expense
	db.DB.Where("user_id = ?", ann.ID).Order("date").Find(&expenses)
	var days []string
	for _, e := range expenses {
		days = append(days, e.Date.Local().Format(models.DayLayout))
	}
	if want := []string{"2025-01-31", "2025-02-28", "2025-03-31"}; !slices.Equal(days, want) {
		t.Errorf("recorded on %v, want %v", days, want)
	}
	if n := count(t, &db.Reminder{}); n != 0 {
		t.Error("the loan is paid off, but the reminder is still there")
	}
}
