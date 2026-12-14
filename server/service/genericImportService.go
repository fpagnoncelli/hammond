package service

import (
	"hammond/db"
	"hammond/models"
	"strconv"
	"time"
)

func GenericParseRefuelings(content []models.ImportFillup, user *db.User, vehicle *db.Vehicle, timezone string) ([]db.Fillup, []string) {
	var errors []string
	var fillups []db.Fillup
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, []string{err.Error()}
	}
	for index, record := range content {
		date, err := time.Parse(time.RFC3339, record.Date)
		if err != nil {
			errors = append(errors, "Found an invalid date/time at row "+strconv.Itoa(index+2))
			continue
		}

		var missedFillup bool
		if record.HasMissedFillup == nil {
			missedFillup = false
		} else {
			missedFillup = *record.HasMissedFillup
		}

		fillups = append(fillups, db.Fillup{
			VehicleID:       vehicle.ID,
			UserID:          user.ID,
			Date:            date.In(loc),
			IsTankFull:      record.IsTankFull,
			HasMissedFillup: &missedFillup,
			FuelQuantity:    float32(record.FuelQuantity),
			PerUnitPrice:    float32(record.PerUnitPrice),
			FillingStation:  record.FillingStation,
			OdoReading:      record.OdoReading,
			TotalAmount:     float32(record.TotalAmount),
			FuelUnit:        vehicle.FuelUnit,
			Currency:        user.Currency,
			DistanceUnit:    user.DistanceUnit,
			Comments:        record.Comments,
			Source:          "Generic Import",
		})
	}

	return fillups, errors
}
