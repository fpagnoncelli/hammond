package service

import (
	"slices"
	"strings"
	"time"

	"hammond/db"
)

// Calendar lists the dated reminders of the user's active vehicles as iCalendar.
func Calendar(userId string) (string, error) {
	vehicles, err := GetUserVehicles(userId)
	if err != nil {
		return "", err
	}
	active := slices.DeleteFunc(*vehicles, func(v db.Vehicle) bool { return v.IsArchived })
	reminders, err := GetReminders(active)
	if err != nil {
		return "", err
	}
	stamp := time.Now().UTC().Format("20060102T150405Z")
	var b strings.Builder
	line := func(s string) {
		// Lines longer than 75 octets continue on the next one, after a space.
		for len(s) > 75 {
			cut := 75
			for cut > 0 && s[cut]&0xC0 == 0x80 {
				cut--
			}
			b.WriteString(s[:cut] + "\r\n")
			s = " " + s[cut:]
		}
		b.WriteString(s + "\r\n")
	}
	line("BEGIN:VCALENDAR")
	line("VERSION:2.0")
	line("PRODID:-//Hammond//Reminders//EN")
	line("X-WR-CALNAME:Hammond")
	for _, r := range reminders {
		due, err := time.Parse("2006-01-02", r.DueDate)
		if err != nil {
			continue // reminders by distance only have no date
		}
		line("BEGIN:VEVENT")
		line("UID:" + r.ID + "@hammond")
		line("DTSTAMP:" + stamp)
		line("DTSTART;VALUE=DATE:" + due.Format("20060102"))
		line("DTEND;VALUE=DATE:" + due.AddDate(0, 0, 1).Format("20060102"))
		line("SUMMARY:" + icalText(r.VehicleName+": "+r.Title))
		if r.Comments != "" {
			line("DESCRIPTION:" + icalText(r.Comments))
		}
		line("END:VEVENT")
	}
	line("END:VCALENDAR")
	return b.String(), nil
}

func icalText(s string) string {
	return strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", "").Replace(s)
}
