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

		fuelUnit := vehicle.FuelUnit
		if record.FuelUnit != nil {
			fuelUnit = db.FuelUnit(*record.FuelUnit)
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
			FuelUnit:        fuelUnit,
			FuelSubType:     record.FuelSubType,
			ChargeLocation:  record.ChargeLocation,
			Discount:        record.Discount,
			Currency:        user.Currency,
			DistanceUnit:    entryUnit(vehicle, user),
			Comments:        record.Comments,
			Source:          "Generic Import",
		})
	}

	return fillups, errors
}

func GenericParseExpenses(content []models.ImportExpense, user *db.User, vehicle *db.Vehicle, timezone string) ([]db.Expense, []string) {
	var errors []string
	var expenses []db.Expense
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return nil, []string{err.Error()}
	}
	for index, record := range content {
		date, err := time.Parse(time.RFC3339, record.Date)
		if err != nil {
			errors = append(errors, "Found an invalid expense date at entry "+strconv.Itoa(index+1))
			continue
		}
		expenses = append(expenses, db.Expense{
			VehicleID:    vehicle.ID,
			UserID:       user.ID,
			Date:         date.In(loc),
			Amount:       record.Amount,
			OdoReading:   record.OdoReading,
			ExpenseType:  record.ExpenseType,
			Category:     record.Category,
			Comments:     record.Comments,
			Currency:     user.Currency,
			DistanceUnit: entryUnit(vehicle, user),
			Source:       "Generic Import",
		})
	}
	return expenses, errors
}

// entryUnit is db.EntryDistanceUnit for a vehicle already loaded.
func entryUnit(vehicle *db.Vehicle, user *db.User) db.DistanceUnit {
	if vehicle.UsesHours {
		return db.KILOMETERS
	}
	return user.DistanceUnit
}
