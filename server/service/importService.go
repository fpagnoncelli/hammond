package service

import (
	"bytes"

	"hammond/db"
	"hammond/models"
)

func WriteToDB(fillups []db.Fillup, expenses []db.Expense) []string {
	var errors []string
	tx := db.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	if err := tx.Error; err != nil {
		errors = append(errors, err.Error())
		return errors
	}
	if fillups != nil {
		if err := tx.Create(&fillups).Error; err != nil {
			tx.Rollback()
			errors = append(errors, err.Error())
			return errors
		}
	}
	if expenses != nil {
		if err := tx.Create(&expenses).Error; err != nil {
			tx.Rollback()
			errors = append(errors, err.Error())
			return errors
		}
	}
	err := tx.Commit().Error
	if err != nil {
		errors = append(errors, err.Error())
	}
	return errors

}

func DrivvoImport(content []byte, userId string, vehicleId string, importLocation bool) []string {
	var errors []string
	if tooManyRows(content) {
		return []string{models.ErrTooManyRows.Error()}
	}
	user, err := GetUserById(userId)
	if err != nil {
		errors = append(errors, err.Error())
		return errors
	}

	vehicle, err := GetVehicleById(vehicleId)
	if err != nil {
		errors = append(errors, err.Error())
		return errors
	}

	endParseIndex := bytes.Index(content, []byte("#Income"))
	if endParseIndex == -1 {
		endParseIndex = bytes.Index(content, []byte("#Route"))
		if endParseIndex == -1 {
			endParseIndex = len(content)
		}

	}

	serviceEndIndex := bytes.Index(content, []byte("#Expense"))
	if serviceEndIndex == -1 {
		serviceEndIndex = endParseIndex
	}

	refuelEndIndex := bytes.Index(content, []byte("#Service"))
	if refuelEndIndex == -1 {
		refuelEndIndex = serviceEndIndex
	}

	var fillups []db.Fillup
	fillups, errors = DrivvoParseRefuelings(content[:refuelEndIndex], user, vehicle, importLocation)

	var allExpenses []db.Expense
	services, parseErrors := DrivvoParseExpenses(content[refuelEndIndex:serviceEndIndex], user, vehicle)
	if parseErrors != nil {
		errors = append(errors, parseErrors...)
	}
	allExpenses = append(allExpenses, services...)

	expenses, parseErrors := DrivvoParseExpenses(content[serviceEndIndex:endParseIndex], user, vehicle)
	if parseErrors != nil {
		errors = append(errors, parseErrors...)
	}

	allExpenses = append(allExpenses, expenses...)

	if len(errors) != 0 {
		return errors
	}

	return WriteToDB(fillups, allExpenses)
}

// FuellyImport returns the vehicles it wrote to.
func FuellyImport(content []byte, userId string) (vehicleIds []string, errors []string) {
	if tooManyRows(content) {
		return nil, []string{models.ErrTooManyRows.Error()}
	}
	fillups, expenses, errors := FuellyParseAll(content, userId)
	if len(errors) != 0 {
		return nil, errors
	}
	for _, fillup := range fillups {
		vehicleIds = append(vehicleIds, fillup.VehicleID)
	}
	for _, expense := range expenses {
		vehicleIds = append(vehicleIds, expense.VehicleID)
	}
	return vehicleIds, WriteToDB(fillups, expenses)
}

func tooManyRows(csv []byte) bool {
	return bytes.Count(csv, []byte("\n")) > models.MaxImportRows
}

func GenericImport(content models.ImportData, userId string) []string {
	var errors []string
	user, err := GetUserById(userId)
	if err != nil {
		errors = append(errors, err.Error())
		return errors
	}

	vehicle, err := GetVehicleById(content.VehicleId)
	if err != nil {
		errors = append(errors, err.Error())
		return errors
	}

	fillups, errors := GenericParseRefuelings(content.Data, user, vehicle, content.TimeZone)
	expenses, expenseErrors := GenericParseExpenses(content.Expenses, user, vehicle, content.TimeZone)
	errors = append(errors, expenseErrors...)
	if len(errors) != 0 {
		return errors
	}
	if len(fillups) == 0 && len(expenses) == 0 {
		return []string{"nothing to import"}
	}
	if len(fillups) == 0 {
		fillups = nil
	}
	if len(expenses) == 0 {
		expenses = nil
	}
	return WriteToDB(fillups, expenses)
}