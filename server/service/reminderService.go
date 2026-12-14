package service

import (
	"sort"
	"time"

	"hammond/db"
	"hammond/models"
)

// How early a reminder is shown as due soon.
const (
	soonDays     = 30
	soonDistance = 1000
)

func GetReminders(vehicles []db.Vehicle) ([]models.ReminderModel, error) {
	today := time.Now().Format(models.DayLayout)
	reminders := []models.ReminderModel{}
	for _, vehicle := range vehicles {
		found, err := db.GetReminders(vehicle.ID)
		if err != nil {
			return nil, err
		}
		if len(found) == 0 {
			continue
		}
		odo, err := db.GetLatestOdoReading(vehicle.ID)
		if err != nil {
			return nil, err
		}
		for _, reminder := range found {
			reminders = append(reminders, models.ReminderModel{
				Reminder:    reminder,
				VehicleName: vehicle.Nickname,
				Status:      reminderStatus(reminder, today, odo),
			})
		}
	}
	order := map[models.ReminderStatus]int{models.ReminderOverdue: 0, models.ReminderSoon: 1, models.ReminderLater: 2}
	sort.SliceStable(reminders, func(i, j int) bool { return order[reminders[i].Status] < order[reminders[j].Status] })
	return reminders, nil
}

// reminderStatus compares days as text, which works because of their format.
func reminderStatus(r db.Reminder, today string, odo int) models.ReminderStatus {
	soon, _ := time.Parse(models.DayLayout, today)
	soonDay := soon.AddDate(0, 0, soonDays).Format(models.DayLayout)
	switch {
	case r.DueDate != "" && r.DueDate < today, r.DueOdo > 0 && odo >= r.DueOdo:
		return models.ReminderOverdue
	case r.DueDate != "" && r.DueDate <= soonDay, r.DueOdo > 0 && odo+soonDistance >= r.DueOdo:
		return models.ReminderSoon
	}
	return models.ReminderLater
}

func SaveReminder(reminder *db.Reminder, model models.SaveReminderRequest) error {
	reminder.Title = model.Title
	reminder.Comments = model.Comments
	reminder.DueDate = model.DueDate
	reminder.DueOdo = model.DueOdo
	reminder.RepeatMonths = model.RepeatMonths
	reminder.RepeatDistance = model.RepeatDistance
	return db.DB.Save(reminder).Error
}

// CompleteReminder records the expense, if any, and moves the reminder to its
// next due date, or deletes it when it does not repeat.
func CompleteReminder(reminder *db.Reminder, model models.CompleteReminderRequest, userId string) error {
	if model.Amount != nil {
		date, err := time.ParseInLocation(models.DayLayout, model.Date, time.Local)
		if err != nil {
			return err
		}
		if _, err := CreateExpense(models.CreateExpenseRequest{
			VehicleID:   reminder.VehicleID,
			UserID:      userId,
			Amount:      *model.Amount,
			OdoReading:  model.OdoReading,
			ExpenseType: reminder.Title,
			Comments:    reminder.Comments,
			Date:        date,
		}); err != nil {
			return err
		}
	}
	if reminder.RepeatMonths == 0 && reminder.RepeatDistance == 0 {
		return db.DeleteReminder(reminder.ID)
	}
	if model.OdoReading == 0 {
		odo, err := db.GetLatestOdoReading(reminder.VehicleID)
		if err != nil {
			return err
		}
		model.OdoReading = odo
	}
	reminder.DueDate, reminder.DueOdo = nextDue(*reminder, model.Date, model.OdoReading)
	return db.DB.Save(reminder).Error
}

// nextDue counts from the previous due date for what only depends on the
// calendar, such as taxes: paying early or late does not move it. What also
// depends on the distance, such as servicing, counts from when it was done.
func nextDue(r db.Reminder, done string, odo int) (dueDate string, dueOdo int) {
	if r.RepeatDistance > 0 {
		dueOdo = odo + r.RepeatDistance
	}
	if r.RepeatMonths == 0 {
		return "", dueOdo
	}
	start := r.DueDate
	if start == "" || r.RepeatDistance > 0 {
		start = done
	}
	for i := 1; dueDate <= done; i++ {
		dueDate = addMonths(start, i*r.RepeatMonths)
	}
	return dueDate, dueOdo
}

// addMonths stays in the month it lands on: 31 January + 1 is 28 February.
func addMonths(day string, months int) string {
	date, _ := time.Parse(models.DayLayout, day)
	first := time.Date(date.Year(), date.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(date.Day(), lastDay)-1).Format(models.DayLayout)
}
