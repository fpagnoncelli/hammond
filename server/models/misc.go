package models

import "hammond/db"

type UpdateSettingModel struct {
	Currency     string           `json:"currency" form:"currency" query:"currency"`
	DateFormat   string           `json:"dateFormat" form:"dateFormat" query:"dateFormat"`
	Language     *string          `json:"language" form:"language" query:"language"`
	DistanceUnit *db.DistanceUnit `json:"distanceUnit" form:"distanceUnit" query:"distanceUnit" `
	// Optional; "" clears it.
	DefaultVehicleID *string `json:"defaultVehicleId" form:"defaultVehicleId"`
}

type ClarksonMigrationModel struct {
	Url string `json:"url" form:"url" query:"url"`
}
