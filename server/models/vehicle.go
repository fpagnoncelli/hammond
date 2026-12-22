package models

import (
	"time"

	"hammond/db"

	_ "github.com/go-playground/validator/v10"
)

type SearchByIdQuery struct {
	Id string `binding:"required" uri:"id" json:"id" form:"id"`
}

// VehiclesQuery limits the fillups and expenses returned with each vehicle; 0 for all.
type VehiclesQuery struct {
	Entries int `form:"entries" binding:"min=0"`
}
type SubItemQuery struct {
	Id    string `binding:"required" uri:"id" json:"id" form:"id"`
	SubId string `binding:"required" uri:"subId" json:"subId" form:"subId"`
}
type CreateVehicleRequest struct {
	Nickname          string       `form:"nickname" json:"nickname" binding:"required"`
	Registration      string       `form:"registration" json:"registration" binding:"required"`
	VIN               string       `form:"vin" json:"vin"`
	Make              string       `form:"make" json:"make" binding:"required"`
	Model             string       `form:"model" json:"model" binding:"required"`
	YearOfManufacture int          `form:"yearOfManufacture" json:"yearOfManufacture"`
	EngineSize        float32      `form:"engineSize" json:"engineSize"`
	FuelUnit          *db.FuelUnit `form:"fuelUnit" json:"fuelUnit" binding:"required"`

	FuelType *db.FuelType `form:"fuelType" json:"fuelType" binding:"required"`

	SeparateTanks bool   `form:"separateTanks" json:"separateTanks"`
	Notes         string `form:"notes" json:"notes"`
	IsArchived    bool   `form:"isArchived" json:"isArchived"`
	// Unchanged when missing, like Photo.
	TankCapacities map[string]float32 `json:"tankCapacities" binding:"omitempty,max=10,dive,keys,max=50,endkeys,min=0,max=10000"`
	UsesHours bool `form:"usesHours" json:"usesHours"`
	// Unchanged when missing.
	PurchasePrice *float32 `json:"purchasePrice" binding:"omitnil,min=0"`
	PurchaseOdo   *int     `json:"purchaseOdo" binding:"omitnil,min=0"`
	SalePrice     *float32 `json:"salePrice" binding:"omitnil,min=0"`
	// Unchanged when missing.
	Photo *string `form:"photo" json:"photo" binding:"omitnil,max=400000,eq=|startswith=data:image/jpeg;base64"`
}

type UpdateVehicleRequest struct {
	CreateVehicleRequest
}
type UserVehicleSimpleModel struct {
	ID        string `json:"id"`
	UserID    string `json:"userId"`
	VehicleID string `json:"vehicleId"`
	IsOwner   bool   `json:"isOwner"`
	Access    string `json:"access"`
	Name      string `json:"name"`
}

type ShareVehicleRequest struct {
	Access string `json:"access" binding:"omitempty,oneof=read fillups"`
}

type CreateFillupRequest struct {
	// Optional: sending the same id again does not create another entry.
	ID              string       `form:"id" json:"id" binding:"omitempty,uuid"`
	VehicleID       string       `form:"vehicleId" json:"vehicleId" binding:"required"`
	FuelUnit        *db.FuelUnit `form:"fuelUnit" json:"fuelUnit" binding:"required"`
	FuelQuantity    float32      `form:"fuelQuantity" json:"fuelQuantity" binding:"required"`
	PerUnitPrice    float32      `form:"perUnitPrice" json:"perUnitPrice" binding:"min=0"`
	TotalAmount     float32      `form:"totalAmount" json:"totalAmount" binding:"min=0"`
	Discount        float32      `form:"discount" json:"discount" binding:"min=0"`
	OdoReading      int          `form:"odoReading" json:"odoReading" binding:"min=0"` // 0: not recorded
	IsTankFull      *bool        `form:"isTankFull" json:"isTankFull" binding:"required"`
	HasMissedFillup *bool        `form:"hasMissedFillup" json:"HasMissedFillup"`
	Comments        string       `form:"comments" json:"comments" `
	FillingStation  string       `form:"fillingStation" json:"fillingStation"`
	ChargeLocation  string       `form:"chargeLocation" json:"chargeLocation" binding:"omitempty,oneof=home public"`
	UserID          string       `form:"userId" json:"userId" binding:"required"`
	Date            time.Time    `form:"date" json:"date" binding:"required" time_format:"2006-01-02"`
	FuelSubType     string       `form:"fuelSubType" json:"fuelSubType"`
}

type UpdateFillupRequest struct {
	CreateFillupRequest
}

type UpdateExpenseRequest struct {
	CreateExpenseRequest
}

type CreateExpenseRequest struct {
	// Optional: sending the same id again does not create another entry.
	ID        string `form:"id" json:"id" binding:"omitempty,uuid"`
	VehicleID string `form:"vehicleId" json:"vehicleId" binding:"required"`

	Amount     float32 `form:"amount" json:"amount"`
	OdoReading int     `form:"odoReading" json:"odoReading"`

	Comments    string    `form:"comments" json:"comments" `
	ExpenseType string    `form:"expenseType" json:"expenseType"`
	Category    string    `form:"category" json:"category" binding:"omitempty,oneof=service repair tyres inspection insurance tax parking toll cleaning other"`
	UserID      string    `form:"userId" json:"userId" binding:"required"`
	Date        time.Time `form:"date" json:"date" binding:"required" time_format:"2006-01-02"`
	// Optional, on create: a reminder of the vehicle this expense completes.
	ReminderID string `form:"reminderId" json:"reminderId" binding:"omitempty,uuid"`
}

type CreateVehicleAttachmentModel struct {
	Title   string `form:"title" json:"title" binding:"required"`
	EntryID string `form:"entryId" json:"entryId"`
	DocType   string `form:"docType" json:"docType" binding:"omitempty,oneof=registration insurance inspection manual other"`
	ExpiresOn string `form:"expiresOn" json:"expiresOn" binding:"omitempty,datetime=2006-01-02"`
}

type VehicleStatsModel struct {
	CountFillups        int     `json:"countFillups"`
	CountExpenses       int     `json:"countExpenses"`
	ExpenditureFillups  float32 `json:"expenditureFillups"`
	ExpenditureExpenses float32 `json:"expenditureExpenses"`
	ExpenditureTotal    float32 `json:"expenditureTotal"`
	AvgFillupCost       float32 `json:"avgFillupCost"`
	AvgExpenseCost      float32 `json:"avgExpenseCost"`
	AvgFuelQty          float32 `json:"avgFuelQty"`
	AvgFuelPrice        float32 `json:"avgFuelPrice"`
	Currency            string  `json:"currency"`
}

func (m *VehicleStatsModel) SetStats(fillups *[]db.Fillup, expenses *[]db.Expense) []VehicleStatsModel {

	currencyMap := make(map[string]int)
	for _, v := range *fillups {
		currencyMap[v.Currency] = 1
	}
	for _, v := range *expenses {
		currencyMap[v.Currency] = 1
	}
	var toReturn []VehicleStatsModel
	for currency, _ := range currencyMap {
		model := VehicleStatsModel{}
		var totalExpenditure, fillupTotal, expenseTotal, totalFuel, averageFuelCost, averageFuelQty, averageFillup, averageExpense float32
		var countFillup, countExpense int
		for _, v := range *fillups {
			if v.Currency == currency {
				fillupTotal = fillupTotal + v.TotalAmount
				totalFuel = totalFuel + v.FuelQuantity
				countFillup++
			}
		}
		for _, v := range *expenses {
			if v.Currency == currency {
				expenseTotal = expenseTotal + v.Amount
				countExpense++
			}
		}

		totalExpenditure = expenseTotal + fillupTotal

		if countFillup > 0 {
			averageFillup = fillupTotal / float32(countFillup)
			averageFuelCost = fillupTotal / totalFuel
			averageFuelQty = totalFuel / float32(countFillup)
		}
		if countExpense > 0 {
			averageExpense = expenseTotal / float32(countExpense)
		}

		model.CountFillups = countFillup
		model.CountExpenses = countExpense
		model.ExpenditureFillups = fillupTotal
		model.ExpenditureExpenses = expenseTotal
		model.ExpenditureTotal = totalExpenditure
		model.AvgFillupCost = averageFillup
		model.AvgExpenseCost = averageExpense
		model.AvgFuelPrice = averageFuelCost
		model.AvgFuelQty = averageFuelQty
		model.Currency = currency

		toReturn = append(toReturn, model)
	}
	return toReturn
}

type UserStatsQueryModel struct {
	Start time.Time `json:"start" query:"start" form:"start"`
	End   time.Time `json:"end" query:"end" form:"end"`
}
