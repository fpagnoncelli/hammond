package service

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"time"

	"hammond/db"
)

func FuellyParseAll(content []byte, userId string) ([]db.Fillup, []db.Expense, []string) {
	stream := bytes.NewReader(content)
	reader := csv.NewReader(stream)
	records, err := reader.ReadAll()

	var errors []string
	if err == nil && len(records) > 0 && len(records[0]) < 18 {
		err = fmt.Errorf("this is not a Fuelly export: 18 columns are expected")
	}
	if err != nil {
		return nil, nil, []string{err.Error()}
	}
	user, err := GetUserById(userId)
	if err != nil {
		errors = append(errors, err.Error())
		return nil, nil, errors
	}

	vehicles, err := GetUserVehicles(userId)
	if err != nil {
		errors = append(errors, err.Error())
		return nil, nil, errors
	}

	// Only the vehicles the user may change, by the type of entry.
	writable := map[string]map[string][]db.Vehicle{"Gas": {}, "Service": {}}
	for _, vehicle := range *vehicles {
		access, err := db.GetVehicleAccess(vehicle.ID, userId)
		if err != nil {
			return nil, nil, []string{err.Error()}
		}
		if access == db.AccessFull || access == db.AccessFillups {
			writable["Gas"][vehicle.Nickname] = append(writable["Gas"][vehicle.Nickname], vehicle)
		}
		if access == db.AccessFull {
			writable["Service"][vehicle.Nickname] = append(writable["Service"][vehicle.Nickname], vehicle)
		}
	}

	var fillups []db.Fillup
	var expenses []db.Expense
	layout := "2006-01-02 15:04"
	altLayout := "2006-01-02 3:04 PM"

	for index, record := range records {
		if index == 0 {
			continue
		}

		var vehicle db.Vehicle
		if named, known := writable[record[0]]; known {
			switch matches := named[record[4]]; len(matches) {
			case 0:
				errors = append(errors, "Found an unmapped vehicle entry at row "+strconv.Itoa(index+1))
			case 1:
				vehicle = matches[0]
			default:
				errors = append(errors, "Found an ambiguous vehicle name at row "+strconv.Itoa(index+1))
			}
		}
		dateStr := record[2] + " " + record[3]
		date, err := time.ParseInLocation(layout, dateStr, time.Local)
		if err != nil {
			date, err = time.ParseInLocation(altLayout, dateStr, time.Local)
		}
		if err != nil {
			errors = append(errors, "Found an invalid date/time at row "+strconv.Itoa(index+1))
		}

		totalCost, err := parseAmount(record[9])
		if err != nil {
			errors = append(errors, "Found an invalid total cost at row "+strconv.Itoa(index+1))
		}

		odoreading, err := parseOdometer(record[5])
		if err != nil {
			errors = append(errors, "Found an invalid odo reading at row "+strconv.Itoa(index+1))
		}
		location := record[12]

		//Create Fillup
		if record[0] == "Gas" {
			rate, err := parseAmount(record[7])
			if err != nil {
				errors = append(errors, "Found an invalid cost per gallon at row "+strconv.Itoa(index+1))
			}
			quantity, err := parseAmount(record[8])
			if err != nil {
				errors = append(errors, "Found an invalid quantity at row "+strconv.Itoa(index+1))
			}
			notes := fmt.Sprintf("Octane:%s\nGas Brand:%s\nLocation%s\nTags:%s\nPayment Type:%s\nTire Pressure:%s\nNotes:%s\nMPG:%s",
				record[10], record[11], record[12], record[13], record[14], record[15], record[16], record[1],
			)

			isTankFull := record[6] == "Full"
			fal := false
			fillups = append(fillups, db.Fillup{
				VehicleID:       vehicle.ID,
				FuelUnit:        vehicle.FuelUnit,
				FuelQuantity:    quantity,
				PerUnitPrice:    rate,
				TotalAmount:     totalCost,
				OdoReading:      odoreading,
				IsTankFull:      &isTankFull,
				Comments:        notes,
				FillingStation:  location,
				HasMissedFillup: &fal,
				UserID:          userId,
				Date:            date,
				Currency:        user.Currency,
				DistanceUnit:    user.DistanceUnit,
				Source:          "Fuelly",
			})

		}
		if record[0] == "Service" {
			notes := fmt.Sprintf("Tags:%s\nPayment Type:%s\nNotes:%s",
				record[13], record[14], record[16],
			)
			expenses = append(expenses, db.Expense{
				VehicleID:    vehicle.ID,
				Amount:       totalCost,
				OdoReading:   odoreading,
				Comments:     notes,
				ExpenseType:  record[17],
				UserID:       userId,
				Currency:     user.Currency,
				Date:         date,
				DistanceUnit: user.DistanceUnit,
				Source:       "Fuelly",
			})
		}

	}
	return fillups, expenses, errors
}
