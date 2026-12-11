package service

import (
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

func GetSettings() *db.Setting {
	return db.GetOrCreateSetting()
}
