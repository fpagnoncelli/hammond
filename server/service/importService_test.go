package service

import (
	"testing"
	"time"

	"hammond/db"
	"hammond/models"
)

func TestParseAmount(t *testing.T) {
	for in, want := range map[string]float32{
		"1.659": 1.659, "67.19": 67.19, "67,19": 67.19, "40": 40, "0": 0,
		"$1,234.50": 1234.5, "€ 1.234,50": 1234.5, "1,234": 1234, "1,234,567": 1234567, "1.234.567": 1234567,
	} {
		if got, err := parseAmount(in); err != nil || got != want {
			t.Errorf("%q: got %v, %v, want %v", in, got, err, want)
		}
	}
	if _, err := parseAmount("free"); err == nil {
		t.Error("text accepted as an amount")
	}
}

func TestParseOdometer(t *testing.T) {
	for _, in := range []string{"12345", "12,345", "12.345", "12345.6"} {
		if got, err := parseOdometer(in); err != nil || got != 12345 {
			t.Errorf("%q: got %v, %v", in, got, err)
		}
	}
}

func TestGenericImportDates(t *testing.T) {
	parse := func(date string) ([]db.Fillup, []string) {
		return GenericParseRefuelings([]models.ImportFillup{{Date: date}}, &db.User{}, &db.Vehicle{}, "Europe/Rome")
	}
	fillups, errors := parse("2026-07-01T22:30:00.000Z")
	if len(errors) != 0 || !fillups[0].Date.Equal(time.Date(2026, 7, 1, 22, 30, 0, 0, time.UTC)) {
		t.Errorf("got %v, %v", fillups, errors)
	}
	if fillups, errors := parse("yesterday"); len(errors) != 1 || len(fillups) != 0 {
		t.Errorf("invalid date: got %v, %v", fillups, errors)
	}
}
