package service

import (
	"errors"
	"log"
	"sort"
	"time"

	"hammond/db"
	"hammond/models"

	"gorm.io/gorm"
)

// How early a reminder is shown as due soon.
const (
	soonDays      = 30
	soonDaysShort = 7 // when it repeats every month or two
	soonDistance  = 1000
)

var (
	ErrAutoExpense = errors.New("an automatic expense needs a date from today on and an amount, without distance")
	errAlreadyDone = errors.New("this reminder was already done")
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
			model := models.ReminderModel{
				Reminder:    reminder,
				VehicleName: vehicle.Nickname,
				Status:      reminderStatus(reminder, today, odo),
			}
			if reminder.Amount > 0 {
				user, err := db.GetUserById(reminder.UserID)
				if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
					return nil, err
				}
				model.Currency = user.Currency
			}
			reminders = append(reminders, model)
		}
	}
	order := map[models.ReminderStatus]int{models.ReminderOverdue: 0, models.ReminderSoon: 1, models.ReminderLater: 2, models.ReminderAuto: 3}
	sort.SliceStable(reminders, func(i, j int) bool { return order[reminders[i].Status] < order[reminders[j].Status] })
	return reminders, nil
}

// reminderStatus compares days as text, which works because of their format.
func reminderStatus(r db.Reminder, today string, odo int) models.ReminderStatus {
	days := soonDays
	if r.RepeatMonths == 1 || r.RepeatMonths == 2 {
		days = soonDaysShort
	}
	soonDay := addDays(today, days)
	switch {
	case r.AutoExpense:
		return models.ReminderAuto
	case r.DueDate != "" && r.DueDate < today, r.DueOdo > 0 && odo >= r.DueOdo:
		return models.ReminderOverdue
	case r.DueDate != "" && r.DueDate <= soonDay, r.DueOdo > 0 && odo+soonDistance >= r.DueOdo:
		return models.ReminderSoon
	}
	return models.ReminderLater
}

func SaveReminder(reminder *db.Reminder, model models.SaveReminderRequest, userId string) error {
	today := time.Now().Format(models.DayLayout)
	// The day may have just changed for one of server and user.
	if model.AutoExpense && (model.DueDate < addDays(today, -1) || model.Amount == 0 || model.DueOdo > 0 || model.RepeatDistance > 0) {
		return ErrAutoExpense
	}
	reminder.Title = model.Title
	reminder.Comments = model.Comments
	if reminder.DueDate != model.DueDate {
		reminder.DueDate, reminder.DueDay = model.DueDate, dayOfMonth(model.DueDate)
	}
	reminder.DueOdo = model.DueOdo
	reminder.RepeatMonths = model.RepeatMonths
	reminder.RepeatDistance = model.RepeatDistance
	reminder.RepeatUntil = model.RepeatUntil
	reminder.Amount = model.Amount
	reminder.AutoExpense = model.AutoExpense
	reminder.UserID = userId
	if err := db.DB.Save(reminder).Error; err != nil {
		return err
	}
	if reminder.AutoExpense && reminder.DueDate <= today {
		return recordDue(*reminder, today)
	}
	return nil
}

// RecordDueExpenses creates the automatic expenses due by today, those missed
// while Hammond was not running included.
func RecordDueExpenses() {
	today := time.Now().Format(models.DayLayout)
	reminders, err := db.GetAutoExpenseReminders(today)
	if err != nil {
		log.Printf("automatic expenses: %v", err)
		return
	}
	for _, reminder := range reminders {
		if err := recordDue(reminder, today); err != nil {
			log.Printf("automatic expense of reminder %s: %v", reminder.ID, err)
		}
	}
}

func recordDue(reminder db.Reminder, today string) error {
	userId, err := payer(reminder)
	if err != nil {
		return err
	}
	for reminder.DueDate != "" && reminder.DueDate <= today {
		done := models.CompleteReminderRequest{Date: reminder.DueDate, Amount: &reminder.Amount}
		if err := CompleteReminder(&reminder, done, userId); err != nil {
			return err
		}
	}
	return nil
}

// payer is who set the amount, or the owner if they no longer use the vehicle.
func payer(reminder db.Reminder) (string, error) {
	isUser, err := db.IsVehicleUser(reminder.VehicleID, reminder.UserID)
	if err != nil || isUser {
		return reminder.UserID, err
	}
	return db.GetVehicleOwnerId(reminder.VehicleID)
}

// CompleteReminder records the expense, if any, and moves the reminder to its
// next due date, or deletes it when there is none.
// CompleteReminderWithExpense moves the reminder on from an expense that was
// just recorded.
func CompleteReminderWithExpense(reminderId string, expense *db.Expense, userId string) error {
	reminder, err := db.GetReminder(expense.VehicleID, reminderId)
	if err != nil {
		return err
	}
	err = CompleteReminder(reminder, models.CompleteReminderRequest{
		Date:       expense.Date.Format(models.DayLayout),
		OdoReading: expense.OdoReading,
	}, userId)
	if errors.Is(err, errAlreadyDone) {
		return nil
	}
	return err
}

func CompleteReminder(reminder *db.Reminder, model models.CompleteReminderRequest, userId string) error {
	user, err := db.GetUserById(userId)
	if err != nil {
		return err
	}
	date, err := time.ParseInLocation(models.DayLayout, model.Date, time.Local)
	if err != nil {
		return err
	}
	odo := model.OdoReading
	if odo == 0 && reminder.RepeatDistance > 0 {
		if odo, err = db.GetLatestOdoReading(reminder.VehicleID); err != nil {
			return err
		}
	}
	next := *reminder
	next.DueDate, next.DueOdo = nextDue(*reminder, model.Date, odo)
	if next.RepeatUntil != "" && next.DueDate > next.RepeatUntil {
		next.DueDate = ""
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		// Only if nobody else did it in the meantime.
		current := tx.Where("id = ? AND due_date = ? AND due_odo = ?", reminder.ID, reminder.DueDate, reminder.DueOdo)
		if next.DueDate == "" && next.DueOdo == 0 {
			current = current.Delete(&db.Reminder{})
		} else {
			current = current.Model(&db.Reminder{}).Select("due_date", "due_odo").Updates(next)
		}
		if current.Error != nil {
			return current.Error
		}
		if current.RowsAffected == 0 {
			return errAlreadyDone
		}
		if model.Amount == nil {
			return nil
		}
		return tx.Create(&db.Expense{
			VehicleID:    reminder.VehicleID,
			UserID:       userId,
			Amount:       *model.Amount,
			OdoReading:   model.OdoReading,
			ExpenseType:  reminder.Title,
			Comments:     reminder.Comments,
			Date:         date,
			Currency:     user.Currency,
			DistanceUnit: db.EntryDistanceUnit(reminder.VehicleID, user.DistanceUnit),
			Source:       "Reminder",
		}).Error
	})
	if err == nil {
		*reminder = next
	}
	return err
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
	start, day := r.DueDate, r.DueDay
	if start == "" || r.RepeatDistance > 0 {
		start, day = done, 0
	}
	if day == 0 {
		day = dayOfMonth(start)
	}
	for i := 1; dueDate <= done; i++ {
		dueDate = addMonths(start, i*r.RepeatMonths, day)
	}
	return dueDate, dueOdo
}

// addMonths stays in the month it lands on: for day 31, January + 1 is 28 February.
func addMonths(start string, months, day int) string {
	date, _ := time.Parse(models.DayLayout, start)
	first := time.Date(date.Year(), date.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	lastDay := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(day, lastDay)-1).Format(models.DayLayout)
}

func addDays(day string, days int) string {
	date, _ := time.Parse(models.DayLayout, day)
	return date.AddDate(0, 0, days).Format(models.DayLayout)
}

func dayOfMonth(day string) int {
	date, err := time.Parse(models.DayLayout, day)
	if err != nil {
		return 0
	}
	return date.Day()
}
