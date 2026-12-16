package models

type ImportData struct {
	Data      []ImportFillup  `json:"data"`
	Expenses  []ImportExpense `json:"expenses"`
	VehicleId string          `json:"vehicleId" binding:"required"`
	TimeZone  string          `json:"timezone" binding:"required"`
}

type ImportFillup struct {
	VehicleID       string  `json:"vehicleId"`
	FuelQuantity    float32 `json:"fuelQuantity"`
	PerUnitPrice    float32 `json:"perUnitPrice"`
	TotalAmount     float32 `json:"totalAmount"`
	OdoReading      int     `json:"odoReading"`
	IsTankFull      *bool   `json:"isTankFull"`
	HasMissedFillup *bool   `json:"hasMissedFillup"`
	Comments        string  `json:"comments"`
	FillingStation  string  `json:"fillingStation"`
	UserID          string  `json:"userId"`
	Date            string  `json:"date"`
	FuelSubType     string  `json:"fuelSubType"`
	// Optional: the vehicle's unit when missing, e.g. kWh for charges.
	FuelUnit       *int    `json:"fuelUnit" binding:"omitnil,min=0,max=5"`
	ChargeLocation string  `json:"chargeLocation" binding:"omitempty,oneof=home public"`
	Discount       float32 `json:"discount" binding:"min=0"`
}

type ImportExpense struct {
	Date        string  `json:"date"` // RFC 3339
	Amount      float32 `json:"amount"`
	OdoReading  int     `json:"odoReading" binding:"min=0"`
	ExpenseType string  `json:"expenseType"`
	Category    string  `json:"category" binding:"omitempty,oneof=service repair tyres inspection insurance tax parking toll cleaning other"`
	Comments    string  `json:"comments"`
}
