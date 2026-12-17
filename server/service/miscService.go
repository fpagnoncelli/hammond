package service

import (
	"errors"
	"fmt"

	"hammond/db"
	"hammond/models"
)

func CanInitializeSystem() (bool, error) {
	return db.CanInitializeSystem()
}

func UpdateSettings(currency string, distanceUnit db.DistanceUnit) error {
	code, ok := models.NormalizeCurrency(currency)
	if !ok {
		return fmt.Errorf("unknown currency %q", currency)
	}
	setting := db.GetOrCreateSetting()
	setting.Currency = code
	setting.DistanceUnit = distanceUnit
	return db.UpdateSettings(setting)
}
func UpdateUserSettings(userId, currency string, distanceUnit db.DistanceUnit, dateFormat string) error {
	code, ok := models.NormalizeCurrency(currency)
	if !ok {
		return fmt.Errorf("unknown currency %q", currency)
	}
	user, err := db.GetUserById(userId)
	if err != nil {
		return err
	}

	user.Currency = code
	user.DistanceUnit = distanceUnit
	user.DateFormat = dateFormat
	return db.UpdateUser(user)
}

// SetDefaultVehicle accepts only a vehicle the user can access, or "".
func SetDefaultVehicle(userId, vehicleId string) error {
	if vehicleId != "" {
		ok, err := db.IsVehicleUser(vehicleId, userId)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("unknown vehicle")
		}
	}
	return db.DB.Model(&db.User{}).Where("id = ?", userId).Update("default_vehicle_id", vehicleId).Error
}

func GetSettings() *db.Setting {
	return db.GetOrCreateSetting()
}
