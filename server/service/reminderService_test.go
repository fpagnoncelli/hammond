package service

import (
	"testing"

	"hammond/db"
	"hammond/models"
)

func TestReminderStatus(t *testing.T) {
	for _, test := range []struct {
		date string
		odo  int
		want models.ReminderStatus
	}{
		{"2026-06-14", 0, models.ReminderOverdue},
		{"2026-06-15", 0, models.ReminderSoon}, // today
		{"2026-07-15", 0, models.ReminderSoon},
		{"2026-07-16", 0, models.ReminderLater},
		{"", 50000, models.ReminderOverdue},
		{"", 51000, models.ReminderSoon},
		{"", 51001, models.ReminderLater},
		{"2027-01-01", 50000, models.ReminderOverdue}, // whichever comes first
	} {
		if got := reminderStatus(db.Reminder{DueDate: test.date, DueOdo: test.odo}, "2026-06-15", 50000); got != test.want {
			t.Errorf("%q, %d: got %s, want %s", test.date, test.odo, got, test.want)
		}
	}
}

func TestReminderStatusByRepetition(t *testing.T) {
	for _, test := range []struct {
		r    db.Reminder
		want models.ReminderStatus
	}{
		{db.Reminder{DueDate: "2026-06-22", RepeatMonths: 1}, models.ReminderSoon},
		{db.Reminder{DueDate: "2026-06-23", RepeatMonths: 1}, models.ReminderLater},
		{db.Reminder{DueDate: "2026-06-15", AutoExpense: true}, models.ReminderAuto},
	} {
		if got := reminderStatus(test.r, "2026-06-15", 0); got != test.want {
			t.Errorf("%+v: got %s, want %s", test.r, got, test.want)
		}
	}
}

func TestNextDue(t *testing.T) {
	for name, test := range map[string]struct {
		r    db.Reminder
		done string
		date string
		odo  int
	}{
		"tax paid early":       {db.Reminder{DueDate: "2026-06-30", RepeatMonths: 12}, "2026-06-01", "2027-06-30", 0},
		"tax paid late":        {db.Reminder{DueDate: "2026-06-30", RepeatMonths: 12}, "2026-08-10", "2027-06-30", 0},
		"skipped periods":      {db.Reminder{DueDate: "2024-01-31", RepeatMonths: 1}, "2026-02-10", "2026-02-28", 0},
		"back to the 31st":     {db.Reminder{DueDate: "2026-02-28", DueDay: 31, RepeatMonths: 1}, "2026-02-28", "2026-03-31", 0},
		"service":              {db.Reminder{DueDate: "2026-06-30", DueOdo: 60000, RepeatMonths: 12, RepeatDistance: 15000}, "2026-05-10", "2027-05-10", 65000},
		"only distance":        {db.Reminder{DueOdo: 60000, RepeatDistance: 15000}, "2026-05-10", "", 65000},
		"date from the repeat": {db.Reminder{DueOdo: 60000, RepeatMonths: 24}, "2026-05-10", "2028-05-10", 0},
	} {
		if date, odo := nextDue(test.r, test.done, 50000); date != test.date || odo != test.odo {
			t.Errorf("%s: got %q, %d, want %q, %d", name, date, odo, test.date, test.odo)
		}
	}
}
