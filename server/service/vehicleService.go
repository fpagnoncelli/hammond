package service

import (
	"errors"
	"fmt"
	"strings"

	"hammond/db"
	"hammond/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errIDInUse = errors.New("this id is already in use")

func CreateVehicle(model models.CreateVehicleRequest, userId string) (*db.Vehicle, error) {
	vehicle := db.Vehicle{
		Nickname:          model.Nickname,
		Registration:      model.Registration,
		Model:             model.Model,
		VIN:               model.VIN,
		Make:              model.Make,
		YearOfManufacture: model.YearOfManufacture,
		EngineSize:        model.EngineSize,
		FuelUnit:          *model.FuelUnit,
		FuelType:          *model.FuelType,
		SeparateTanks:     model.SeparateTanks,
		Notes:             model.Notes,
		IsArchived:        model.IsArchived,
		UsesHours:         model.UsesHours,
	}
	if model.Photo != nil {
		vehicle.Photo = *model.Photo
	}
	vehicle.TankCapacities = tankCapacities(model.TankCapacities)
	setOwnership(&vehicle, model)

	tx := db.DB.Create(&vehicle)
	if tx.Error != nil {
		return nil, tx.Error
	}
	association := db.UserVehicle{
		UserID:    userId,
		VehicleID: vehicle.ID,
		IsOwner:   true,
	}
	tx = db.DB.Create(&association)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &vehicle, nil

}

func GetVehicleOwner(vehicleId string) (string, error) {
	return db.GetVehicleOwner(vehicleId)
}

func GetVehicleUsers(vehicleId string) (*[]db.UserVehicle, error) {
	return db.GetVehicleUsers(vehicleId)
}

// CanAccessVehicle tells whether the user owns the vehicle or has it shared.
func CanAccessVehicle(vehicleId, userId string) (bool, error) {
	return db.IsVehicleUser(vehicleId, userId)
}

func IsVehicleOwner(vehicleId, userId string) (bool, error) {
	return db.IsVehicleOwner(vehicleId, userId)
}

func DeleteVehicle(vehicleId string) error {
	db.DeleteExpenseByVehicleId(vehicleId)
	db.DeleteFillupByVehicleId(vehicleId)
	db.DeleteRemindersByVehicleId(vehicleId)
	db.DeleteOdoReadingsByVehicleId(vehicleId)
	db.DB.Where("vehicle_id = ?", vehicleId).Delete(&db.ChangeLog{})
	files, err := db.DeleteVehicleById(vehicleId)
	if err != nil {
		return err
	}
	for _, file := range files {
		removeFile(file)
	}
	return nil
}

func ShareVehicle(vehicleId, userId, access string) error {
	if _, err := db.GetUserById(userId); err != nil {
		return err
	}
	return db.ShareVehicle(vehicleId, userId, access)
}
func TransferVehicle(vehicleId, ownerId, newUserID string) error {
	vehicleOwnerId, err := GetVehicleOwner(vehicleId)
	if err != nil {
		return err
	}
	if vehicleOwnerId != ownerId {
		return fmt.Errorf("Only vehicle owner can transfer the vehicle")
	}
	// Otherwise the vehicle would be left without an owner.
	shared, err := CanAccessVehicle(vehicleId, newUserID)
	if err != nil {
		return err
	}
	if !shared {
		return fmt.Errorf("share the vehicle with the new owner first")
	}

	return db.TransferVehicle(vehicleId, ownerId, newUserID)
}
func UnshareVehicle(vehicleId, userId string) error {
	return db.UnshareVehicle(vehicleId, userId)
}

func GetVehicleById(vehicleID string) (*db.Vehicle, error) {
	return db.GetVehicleById(vehicleID)
}
func GetFillupsByVehicleId(vehicleId string) (*[]db.Fillup, error) {
	return db.GetFillupsByVehicleId(vehicleId)
}
func GetExpensesByVehicleId(vehicleId string) (*[]db.Expense, error) {
	return db.GetExpensesByVehicleId(vehicleId)
}
func GetFillupById(fillupId string) (*db.Fillup, error) {
	return db.GetFillupById(fillupId)
}
func GetExpenseById(expenseId string) (*db.Expense, error) {
	return db.GetExpenseById(expenseId)
}
func UpdateVehicle(vehicleID string, model models.UpdateVehicleRequest) error {
	toUpdate, err := GetVehicleById(vehicleID)
	if err != nil {
		return err
	}
	//return db.DB.Model(&toUpdate).Updates(db.Vehicle{
	toUpdate.Nickname = model.Nickname
	toUpdate.Registration = model.Registration
	toUpdate.VIN = model.VIN
	toUpdate.Model = model.Model
	toUpdate.Make = model.Make
	toUpdate.YearOfManufacture = model.YearOfManufacture
	toUpdate.EngineSize = model.EngineSize
	toUpdate.FuelUnit = *model.FuelUnit
	toUpdate.FuelType = *model.FuelType
	toUpdate.SeparateTanks = model.SeparateTanks
	toUpdate.Notes = model.Notes
	toUpdate.IsArchived = model.IsArchived
	toUpdate.UsesHours = model.UsesHours
	if model.Photo != nil {
		toUpdate.Photo = *model.Photo
	}
	if model.TankCapacities != nil {
		toUpdate.TankCapacities = tankCapacities(model.TankCapacities)
	}
	setOwnership(toUpdate, model.CreateVehicleRequest)
	//}).Error

	return db.DB.Omit(clause.Associations).Save(toUpdate).Error
}
func setOwnership(vehicle *db.Vehicle, model models.CreateVehicleRequest) {
	if model.PurchasePrice != nil {
		vehicle.PurchasePrice = *model.PurchasePrice
	}
	if model.PurchaseOdo != nil {
		vehicle.PurchaseOdo = *model.PurchaseOdo
	}
	if model.SalePrice != nil {
		vehicle.SalePrice = *model.SalePrice
	}
}

func GetAllVehicles() (*[]db.Vehicle, error) {
	return db.GetAllVehicles("")
}

func GetUserVehicles(id string) (*[]db.Vehicle, error) {
	return db.GetUserVehicles(id, 0)
}

// GetUserVehiclesNewest is GetUserVehicles with only the newest fillups and expenses of each.
func GetUserVehiclesNewest(id string, entries int) (*[]db.Vehicle, error) {
	return db.GetUserVehicles(id, entries)
}

func CreateFillup(model models.CreateFillupRequest) (*db.Fillup, error) {

	user, err := db.GetUserById(model.UserID)
	if err != nil {
		return nil, err
	}

	fillup := db.Fillup{
		Base:            db.Base{ID: model.ID},
		VehicleID:       model.VehicleID,
		FuelUnit:        *model.FuelUnit,
		FuelQuantity:    model.FuelQuantity,
		PerUnitPrice:    model.PerUnitPrice,
		TotalAmount:     model.TotalAmount,
		Discount:        model.Discount,
		OdoReading:      model.OdoReading,
		IsTankFull:      model.IsTankFull,
		HasMissedFillup: model.HasMissedFillup,
		Comments:        model.Comments,
		FillingStation:  model.FillingStation,
		ChargeLocation:  model.ChargeLocation,
		UserID:          model.UserID,
		Date:            model.Date,
		Currency:        user.Currency,
		DistanceUnit:    db.EntryDistanceUnit(model.VehicleID, user.DistanceUnit),
		FuelSubType:     model.FuelSubType,
		Source:          "API",
	}

	tx := db.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&fillup)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		existing, err := GetFillupById(fillup.ID)
		if err != nil {
			return nil, err
		}
		if existing.VehicleID != model.VehicleID {
			return nil, errIDInUse
		}
		return existing, nil
	}

	return &fillup, nil

}

func CreateExpense(model models.CreateExpenseRequest) (*db.Expense, error) {
	user, err := db.GetUserById(model.UserID)
	if err != nil {
		return nil, err
	}

	expense := db.Expense{
		Base:         db.Base{ID: model.ID},
		VehicleID:    model.VehicleID,
		Amount:       model.Amount,
		OdoReading:   model.OdoReading,
		ExpenseType:  model.ExpenseType,
		Category:     model.Category,
		Comments:     model.Comments,
		UserID:       model.UserID,
		Date:         model.Date,
		Currency:     user.Currency,
		DistanceUnit: db.EntryDistanceUnit(model.VehicleID, user.DistanceUnit),
		Source:       "API",
	}

	tx := db.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&expense)
	if tx.Error != nil {
		return nil, tx.Error
	}
	if tx.RowsAffected == 0 {
		existing, err := GetExpenseById(expense.ID)
		if err != nil {
			return nil, err
		}
		if existing.VehicleID != model.VehicleID {
			return nil, errIDInUse
		}
		return existing, nil
	}
	// Only for a new expense: sending it again must not move the reminder twice.
	if model.ReminderID != "" {
		if err := CompleteReminderWithExpense(model.ReminderID, &expense, model.UserID); err != nil {
			return nil, err
		}
	}

	return &expense, nil

}

func UpdateFillup(fillupId string, model models.UpdateFillupRequest) error {
	toUpdate, err := GetFillupById(fillupId)
	if err != nil {
		return err
	}
	if toUpdate.VehicleID != model.VehicleID {
		if err := db.MoveEntryAttachments(fillupId, model.VehicleID); err != nil {
			return err
		}
	}
	// Listing the columns also saves empty values, e.g. a removed comment.
	return db.DB.Model(&toUpdate).Select("VehicleID", "FuelUnit", "FuelQuantity", "PerUnitPrice", "TotalAmount", "Discount",
		"OdoReading", "IsTankFull", "HasMissedFillup", "Comments", "FillingStation", "ChargeLocation", "UserID", "FuelSubType", "Date",
	).Updates(db.Fillup{
		VehicleID:       model.VehicleID,
		FuelUnit:        *model.FuelUnit,
		FuelQuantity:    model.FuelQuantity,
		PerUnitPrice:    model.PerUnitPrice,
		TotalAmount:     model.TotalAmount,
		Discount:        model.Discount,
		OdoReading:      model.OdoReading,
		IsTankFull:      model.IsTankFull,
		HasMissedFillup: model.HasMissedFillup,
		Comments:        model.Comments,
		FillingStation:  model.FillingStation,
		ChargeLocation:  model.ChargeLocation,
		UserID:          model.UserID,
		FuelSubType:     model.FuelSubType,
		Date:            model.Date,
	}).Error
}

func UpdateExpense(fillupId string, model models.UpdateExpenseRequest) error {
	toUpdate, err := GetExpenseById(fillupId)
	if err != nil {
		return err
	}
	if toUpdate.VehicleID != model.VehicleID {
		if err := db.MoveEntryAttachments(fillupId, model.VehicleID); err != nil {
			return err
		}
	}
	return db.DB.Model(&toUpdate).Select("VehicleID", "Amount", "OdoReading", "ExpenseType", "Category", "Comments", "UserID", "Date").Updates(db.Expense{
		VehicleID:   model.VehicleID,
		Amount:      model.Amount,
		OdoReading:  model.OdoReading,
		ExpenseType: model.ExpenseType,
		Category:    model.Category,
		Comments:    model.Comments,
		UserID:      model.UserID,
		Date:        model.Date,
	}).Error
}

func DeleteFillupById(fillupId string) error {
	return db.DeleteFillupById(fillupId)
}
func DeleteExpenseById(expenseId string) error {
	return db.DeleteExpenseById(expenseId)
}

// CreateVehicleAttachment links the file to the vehicle; a document with an
// expiry date also gets a reminder for that day.
func CreateVehicleAttachment(vehicleId, attachmentId string, data models.CreateVehicleAttachmentModel, userId string) error {
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&db.VehicleAttachment{
			AttachmentID: attachmentId,
			VehicleID:    vehicleId,
			Title:        data.Title,
			EntryID:      data.EntryID,
			DocType:      data.DocType,
			ExpiresOn:    data.ExpiresOn,
		}).Error; err != nil {
			return err
		}
		if data.ExpiresOn == "" {
			return nil
		}
		return tx.Create(&db.Reminder{VehicleID: vehicleId, Title: data.Title, DueDate: data.ExpiresOn, UserID: userId}).Error
	})
}
func GetVehicleAttachments(vehicleId string) (*[]db.Attachment, error) {

	return db.GetVehicleAttachments(vehicleId)
}
func GetDistinctFuelSubtypesForVehicle(vehicleId string) ([]string, error) {
	var names []string
	tx := db.DB.Model(&db.Fillup{}).Where("vehicle_id=? and fuel_sub_type is not null", vehicleId).Distinct().Pluck("fuel_sub_type", &names)
	return names, tx.Error
}

func GetUserStats(userId string, model models.UserStatsQueryModel) ([]models.VehicleStatsModel, error) {

	vehicles, err := GetUserVehicles(userId)
	if err != nil {
		return nil, err
	}

	var vehicleIds []string
	for _, v := range *vehicles {
		vehicleIds = append(vehicleIds, v.ID)
	}

	expenses, err := db.FindExpensesForDateRange(vehicleIds, model.Start, model.End)
	if err != nil {
		return nil, err
	}
	fillups, err := db.FindFillupsForDateRange(vehicleIds, model.Start, model.End)
	if err != nil {
		return nil, err
	}
	toReturn := models.VehicleStatsModel{}
	stats := toReturn.SetStats(fillups, expenses)

	return stats, nil
}

// tankCapacities keys the capacities like the fuel subtypes are compared, and
// drops the empty ones.
func tankCapacities(in map[string]float32) map[string]float32 {
	out := map[string]float32{}
	for tank, capacity := range in {
		if capacity > 0 {
			out[strings.ToLower(strings.TrimSpace(tank))] = capacity
		}
	}
	return out
}
