package models

import "hammond/db"

const DayLayout = "2006-01-02"

// SaveReminderRequest needs a due date, a due odometer reading or both.
type SaveReminderRequest struct {
	Title          string `json:"title" binding:"required"`
	Comments       string `json:"comments"`
	DueDate        string `json:"dueDate" binding:"required_without=DueOdo,omitempty,datetime=2006-01-02"`
	DueOdo         int    `json:"dueOdo" binding:"min=0"`
	RepeatMonths   int    `json:"repeatMonths" binding:"min=0,max=1200"`
	RepeatDistance int    `json:"repeatDistance" binding:"min=0"`
	RepeatUntil    string `json:"repeatUntil" binding:"omitempty,datetime=2006-01-02"`

	Amount      float32 `json:"amount" binding:"min=0"`
	AutoExpense bool    `json:"autoExpense"`
}

// CompleteReminderRequest also creates an expense when there is an amount.
type CompleteReminderRequest struct {
	Date       string   `json:"date" binding:"required,datetime=2006-01-02"`
	OdoReading int      `json:"odoReading" binding:"min=0"`
	Amount     *float32 `json:"amount" binding:"omitempty,min=0"`
}

type ReminderStatus string

const (
	ReminderOverdue ReminderStatus = "overdue"
	ReminderSoon    ReminderStatus = "soon"
	ReminderLater   ReminderStatus = "later"
	ReminderAuto    ReminderStatus = "auto" // nothing to do
)

type ReminderModel struct {
	db.Reminder
	VehicleName string         `json:"vehicleName"`
	Status      ReminderStatus `json:"status"`
	Currency    string         `json:"currency"` // of the amount
}
