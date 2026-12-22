package service

import (
	"sort"
	"strings"
	"time"

	"hammond/db"
	"hammond/models"
)

const (
	kmInMile         = 1.609344
	litresInGallon   = 4.54609
	litresInUSGallon = 3.785412
)

func GetMileageByVehicleId(vehicleId string, since time.Time, mileageOption string) (mileage []models.MileageModel, err error) {
	vehicle, err := db.GetVehicleById(vehicleId)
	if err != nil {
		return nil, err
	}
	data, err := db.GetFillupsByVehicleIdSince(vehicleId, since)
	if err != nil {
		return nil, err
	}
	if vehicle.UsesHours {
		// Engine hours are never converted: read them in the unit of the option.
		unit := db.KILOMETERS
		if isMpg(mileageOption) {
			unit = db.MILES
		}
		for i := range *data {
			(*data)[i].DistanceUnit = unit
		}
	}
	if vehicle.SeparateTanks {
		return computeMileageByTank(*data, mileageOption), nil
	}
	return computeMileage(*data, mileageOption), nil
}

// computeMileageByTank is computeMileage for vehicles with a tank for each fuel
// subtype: the fuel of one does not count for the others.
func computeMileageByTank(data []db.Fillup, mileageOption string) []models.MileageModel {
	tanks := map[string][]db.Fillup{}
	for _, f := range data {
		tank := strings.ToLower(strings.TrimSpace(f.FuelSubType))
		tanks[tank] = append(tanks[tank], f)
	}
	mileages := []models.MileageModel{}
	for _, fillups := range tanks {
		mileages = append(mileages, computeMileage(fillups, mileageOption)...)
	}
	sort.SliceStable(mileages, func(i, j int) bool { return newer(mileages[i].Date, mileages[i].OdoReading, mileages[j].Date, mileages[j].OdoReading) })
	return mileages
}

// computeMileage returns one entry per fillup except the oldest, newest first.
//
// Mileage is measured from one full tank to the next: the fuel of every
// fillup after the previous full tank (partial fillups included) divided by
// the distance driven since then. Fillups that are not a full tank, or whose
// range contains a missed fillup, get a mileage of 0. A fillup without an
// odometer reading (0) cannot end or start a measured range.
func computeMileage(data []db.Fillup, mileageOption string) []models.MileageModel {
	fillups := make([]db.Fillup, len(data))
	copy(fillups, data)
	sort.SliceStable(fillups, func(i, j int) bool {
		return newer(fillups[j].Date, fillups[j].OdoReading, fillups[i].Date, fillups[i].OdoReading)
	})

	mileages := make([]models.MileageModel, 0, len(fillups))
	lastFull := -1
	var fuelSinceFull, costSinceFull float32
	brokenSinceFull := false

	for i, f := range fillups {
		fuelSinceFull += fuelQuantity(f, mileageOption)
		costSinceFull += f.TotalAmount
		if isTrue(f.HasMissedFillup) {
			brokenSinceFull = true
		}

		entry := models.MileageModel{
			FillupID:     f.ID,
			FuelSubType:  f.FuelSubType,
			Date:         f.Date,
			VehicleID:    f.VehicleID,
			FuelUnit:     f.FuelUnit,
			FuelQuantity: f.FuelQuantity,
			PerUnitPrice: f.PerUnitPrice,
			OdoReading:   f.OdoReading,
			Currency:     f.Currency,
			DistanceUnit: f.DistanceUnit,
		}

		if isTrue(f.IsTankFull) {
			if lastFull >= 0 && !brokenSinceFull && f.OdoReading > 0 {
				distance := odoReading(f, mileageOption) - odoReading(fillups[lastFull], mileageOption)
				if distance > 0 && fuelSinceFull > 0 {
					if mileageOption == "litre_100km" {
						entry.Mileage = fuelSinceFull / distance * 100
					} else {
						entry.Mileage = distance / fuelSinceFull
					}
					entry.CostPerMile = costSinceFull / distance
					entry.Distance, entry.Fuel = distance, fuelSinceFull
				}
			}
			lastFull = i
			fuelSinceFull, costSinceFull = 0, 0
			brokenSinceFull = f.OdoReading <= 0
		}

		if i > 0 {
			mileages = append(mileages, entry)
		}
	}

	// Newest first, as before.
	for l, r := 0, len(mileages)-1; l < r; l, r = l+1, r-1 {
		mileages[l], mileages[r] = mileages[r], mileages[l]
	}
	return mileages
}

// newer orders by date, then by odometer within the same day.
func newer(dateA time.Time, odoA int, dateB time.Time, odoB int) bool {
	if !dateA.Equal(dateB) {
		return dateA.After(dateB)
	}
	return odoA > odoB
}

func isTrue(b *bool) bool { return b != nil && *b }

// odoReading converts the reading to miles for mpg and to km otherwise.
func odoReading(f db.Fillup, mileageOption string) float32 {
	odo := float32(f.OdoReading)
	if f.DistanceUnit == db.MILES {
		odo *= kmInMile
	}
	if isMpg(mileageOption) {
		odo /= kmInMile
	}
	return odo
}

// fuelQuantity converts volumes to US or UK gallons for mpg and to litres
// otherwise. Other units, such as kWh, stay as they are.
func fuelQuantity(f db.Fillup, mileageOption string) float32 {
	litres := f.FuelQuantity
	switch f.FuelUnit {
	case db.LITRE:
	case db.GALLON:
		litres *= litresInGallon
	case db.US_GALLON:
		litres *= litresInUSGallon
	default:
		return f.FuelQuantity
	}
	switch mileageOption {
	case "mpg":
		return litres / litresInUSGallon
	case "mpg_uk":
		return litres / litresInGallon
	}
	return litres
}

func isMpg(mileageOption string) bool {
	return mileageOption == "mpg" || mileageOption == "mpg_uk"
}
