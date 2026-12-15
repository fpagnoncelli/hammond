package service

import (
	"math"
	"testing"
	"time"

	"hammond/db"
)

func fill(odo int, litres float32, full, missed bool) db.Fillup {
	return db.Fillup{
		OdoReading:      odo,
		FuelQuantity:    litres,
		TotalAmount:     litres * 2,
		FuelUnit:        db.LITRE,
		DistanceUnit:    db.KILOMETERS,
		IsTankFull:      &full,
		HasMissedFillup: &missed,
		Date:            time.Date(2026, 1, 1, 0, 0, odo, 0, time.UTC),
	}
}

func near(a, b float32) bool { return math.Abs(float64(a-b)) < 0.001 }

func TestComputeMileageFullToFull(t *testing.T) {
	data := []db.Fillup{
		fill(1000, 40, true, false),
		fill(1300, 10, false, false), // partial
		fill(1500, 20, true, false),  // 30 L over 500 km
		fill(2000, 25, true, false),  // 25 L over 500 km
	}
	got := computeMileage(data, "litre_100km")
	if len(got) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(got))
	}
	// newest first
	if got[0].OdoReading != 2000 || !near(got[0].Mileage, 5) {
		t.Errorf("2000: got odo %d mileage %v, want 5", got[0].OdoReading, got[0].Mileage)
	}
	if got[1].OdoReading != 1500 || !near(got[1].Mileage, 6) {
		t.Errorf("1500: got %v, want 6 (partial fuel included)", got[1].Mileage)
	}
	if got[2].Mileage != 0 {
		t.Errorf("partial fillup should have no mileage, got %v", got[2].Mileage)
	}
	if !near(got[1].CostPerMile, 60.0/500) {
		t.Errorf("cost per km: got %v", got[1].CostPerMile)
	}

	kml := computeMileage(data, "km_litre")
	if !near(kml[1].Mileage, 500.0/30) {
		t.Errorf("km/l: got %v", kml[1].Mileage)
	}
}

func TestComputeMileageMissedFillupBreaksRange(t *testing.T) {
	data := []db.Fillup{
		fill(1000, 40, true, false),
		fill(1500, 30, true, true), // a fillup before this one is missing
		fill(1900, 20, true, false),
	}
	got := computeMileage(data, "litre_100km")
	if got[1].Mileage != 0 {
		t.Errorf("range with missed fillup should be 0, got %v", got[1].Mileage)
	}
	if !near(got[0].Mileage, 5) {
		t.Errorf("next range should be computed again, got %v", got[0].Mileage)
	}
}

func TestComputeMileageNoDivideByZero(t *testing.T) {
	data := []db.Fillup{
		fill(1000, 40, true, false),
		fill(1000, 10, true, false), // same odometer
	}
	got := computeMileage(data, "litre_100km")
	if math.IsInf(float64(got[0].Mileage), 0) || math.IsNaN(float64(got[0].Mileage)) || got[0].Mileage != 0 {
		t.Errorf("expected 0, got %v", got[0].Mileage)
	}
}

func TestComputeMileageUnitConversion(t *testing.T) {
	a := fill(1000, 10, true, false)
	b := fill(1100, 4, true, false)
	b.DistanceUnit, a.DistanceUnit = db.MILES, db.MILES
	b.FuelUnit = db.US_GALLON
	got := computeMileage([]db.Fillup{a, b}, "litre_100km")
	want := float32(4*3.785412) / float32(100*1.609344) * 100
	if !near(got[0].Mileage, want) {
		t.Errorf("got %v want %v", got[0].Mileage, want)
	}
}

func TestComputeMileageEmpty(t *testing.T) {
	if got := computeMileage(nil, "mpg"); got == nil || len(got) != 0 {
		t.Errorf("expected empty non-nil slice, got %#v", got)
	}
}

func TestComputeMileageGallons(t *testing.T) {
	// The same fuel, 10 UK gallons over 100 miles, whatever the unit.
	for unit, quantity := range map[db.FuelUnit]float32{db.LITRE: 45.4609, db.GALLON: 10, db.US_GALLON: 12.0095} {
		a, b := fill(1000, 10, true, false), fill(1100, quantity, true, false)
		a.DistanceUnit, b.DistanceUnit = db.MILES, db.MILES
		b.FuelUnit = unit
		for option, want := range map[string]float32{"mpg_uk": 10, "mpg": 8.32674} {
			if got := computeMileage([]db.Fillup{a, b}, option)[0].Mileage; !near(got, want) {
				t.Errorf("unit %v, %s: got %v, want %v", unit, option, got, want)
			}
		}
	}
}

func TestComputeMileageByTank(t *testing.T) {
	of := func(f db.Fillup, subType string) db.Fillup {
		f.FuelSubType = subType
		return f
	}
	data := []db.Fillup{
		of(fill(185200, 40.609, true, false), "GPL"),
		of(fill(185400, 11.25, false, false), "Benzina"),
		of(fill(185672, 40.53, true, false), "gpl "),
		of(fill(186000, 30, true, false), "Benzina"),
		of(fill(187000, 60, true, false), "Benzina"),
	}
	got := computeMileageByTank(data, "litre_100km")
	if len(got) != 3 {
		t.Fatalf("got %d entries, want 3", len(got))
	}
	if got[0].OdoReading != 187000 || !near(got[0].Mileage, 6) {
		t.Errorf("petrol: %v at %d", got[0].Mileage, got[0].OdoReading)
	}
	// The petrol bought in between does not count.
	if got[2].OdoReading != 185672 || !near(got[2].Mileage, 40.53/472*100) {
		t.Errorf("LPG: %v at %d", got[2].Mileage, got[2].OdoReading)
	}
}

func TestComputeMileageUnknownOdometer(t *testing.T) {
	unknownFull := fill(0, 30, true, false)
	unknownFull.Date = time.Date(2026, 1, 1, 0, 0, 1700, 0, time.UTC)
	unknownPartial := fill(0, 10, false, false)
	unknownPartial.Date = time.Date(2026, 1, 1, 0, 0, 2500, 0, time.UTC)
	data := []db.Fillup{
		fill(1000, 40, true, false),
		fill(1500, 25, true, false), // 25 L over 500 km
		unknownFull,                 // no reading: ends nothing, starts nothing
		fill(2000, 20, true, false), // range starts at an unknown reading
		unknownPartial,              // partial without reading: fuel still counts
		fill(3000, 50, true, false), // 10 + 50 L over 1000 km
	}
	got := computeMileage(data, "litre_100km")
	if len(got) != 5 {
		t.Fatalf("expected 5 entries, got %d", len(got))
	}
	want := []float32{6, 0, 0, 0, 5} // newest first
	for i, w := range want {
		if !near(got[i].Mileage, w) {
			t.Errorf("entry %d: want %v, got %v", i, w, got[i].Mileage)
		}
	}
}
