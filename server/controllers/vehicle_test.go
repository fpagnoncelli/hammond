package controllers

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"hammond/db"
	"hammond/models"

	"github.com/gin-gonic/gin"
)

func TestSendingAnEntryTwiceCreatesItOnce(t *testing.T) {
	a := newTestApp(t)
	ann, bob := a.user("ann", db.USER), a.user("bob", db.USER)
	annCar := idOf(t, a.want(201, ann, "POST", "/vehicles", vehicleBody("car")))
	bobCar := idOf(t, a.want(201, bob, "POST", "/vehicles", vehicleBody("car")))
	const id = "0b5c1c9e-7f1c-4c67-9d8e-3f1d2a4b5c6d"

	fillup, expense := fillupBody(annCar, ann.ID), expenseBody(annCar, ann.ID)
	fillup["id"], expense["id"] = id, id
	for range 2 {
		if got := idOf(t, a.want(201, ann, "POST", "/vehicles/"+annCar+"/fillups", fillup)); got != id {
			t.Errorf("fillup id %s", got)
		}
		if got := idOf(t, a.want(201, ann, "POST", "/vehicles/"+annCar+"/expenses", expense)); got != id {
			t.Errorf("expense id %s", got)
		}
	}
	// The id of somebody else's entry neither shows nor changes it.
	stolen := fillupBody(bobCar, bob.ID)
	stolen["id"] = id
	a.want(422, bob, "POST", "/vehicles/"+bobCar+"/fillups", stolen)

	fillup["id"] = "not-a-uuid"
	a.want(422, ann, "POST", "/vehicles/"+annCar+"/fillups", fillup)
	if f, e := count(t, &db.Fillup{}), count(t, &db.Expense{}); f != 1 || e != 1 {
		t.Errorf("%d fillups and %d expenses, want 1 and 1", f, e)
	}
}

func TestFillupValues(t *testing.T) {
	a := newTestApp(t)
	ann := a.user("ann", db.USER)
	car := idOf(t, a.want(201, ann, "POST", "/vehicles", vehicleBody("car")))
	url := "/vehicles/" + car + "/fillups"
	body := func(odo int, changes gin.H) gin.H {
		b := fillupBody(car, ann.ID)
		b["odoReading"] = odo
		maps.Copy(b, changes)
		return b
	}
	fillups := func() (out []db.Fillup) {
		if err := json.Unmarshal(a.want(200, ann, "GET", url, nil).Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	a.want(422, ann, "POST", url, body(1000, gin.H{"fuelQuantity": "ten"}))
	a.want(422, ann, "POST", url, body(1000, gin.H{"perUnitPrice": -1}))

	// With the same date, the odometer gives the order.
	for _, odo := range []int{1000, 1500, 1200} {
		a.want(201, ann, "POST", url, body(odo, gin.H{"comments": "note"}))
	}
	got := fillups()
	if got[0].OdoReading != 1500 || got[1].OdoReading != 1200 || got[2].OdoReading != 1000 {
		t.Errorf("order: %d, %d, %d", got[0].OdoReading, got[1].OdoReading, got[2].OdoReading)
	}

	// Free fuel, and a removed comment.
	a.want(200, ann, "PUT", url+"/"+got[0].ID, body(1500, gin.H{"perUnitPrice": 0, "totalAmount": 0, "comments": ""}))
	if f := fillups()[0]; f.PerUnitPrice != 0 || f.TotalAmount != 0 || f.Comments != "" || f.Currency != "EUR" {
		t.Errorf("after the update: %+v", f)
	}
}

func TestEntryAttachments(t *testing.T) {
	a := newTestApp(t)
	ann := a.user("ann", db.USER)
	car := idOf(t, a.want(201, ann, "POST", "/vehicles", vehicleBody("car")))
	other := idOf(t, a.want(201, ann, "POST", "/vehicles", vehicleBody("other")))
	expense := idOf(t, a.want(201, ann, "POST", "/vehicles/"+car+"/expenses", expenseBody(car, ann.ID)))
	add := func(vehicle string) int {
		return a.upload(ann, "/vehicles/"+vehicle+"/attachments", "invoice.pdf", map[string]string{"title": "t", "entryId": expense}).Code
	}
	entryIn := func(vehicle string) string {
		var files []db.Attachment
		json.Unmarshal(a.want(200, ann, "GET", "/vehicles/"+vehicle+"/attachments", nil).Body.Bytes(), &files)
		if len(files) != 1 {
			t.Fatalf("%d attachments, want 1", len(files))
		}
		return files[0].EntryID
	}

	if code := add(other); code != 404 {
		t.Errorf("attached to an expense of another vehicle: %d", code)
	}
	if code := add(car); code != 200 || entryIn(car) != expense {
		t.Errorf("not attached to the expense: %d", code)
	}
	// It follows the expense to another vehicle, and outlives it.
	a.want(200, ann, "PUT", "/vehicles/"+other+"/expenses/"+expense, expenseBody(other, ann.ID))
	if got := entryIn(other); got != expense {
		t.Errorf("after the move: %q", got)
	}
	a.want(200, ann, "DELETE", "/vehicles/"+other+"/expenses/"+expense, nil)
	if got := entryIn(other); got != "" {
		t.Errorf("after the expense was deleted: %q", got)
	}
}

func TestVehiclePhotoAndDiscount(t *testing.T) {
	a := newTestApp(t)
	ann := a.user("ann", db.USER)
	with := func(body gin.H, key string, value any) gin.H {
		body[key] = value
		return body
	}
	photo := "data:image/jpeg;base64,AAAA"
	car := idOf(t, a.want(201, ann, "POST", "/vehicles", with(vehicleBody("car"), "photo", photo)))
	saved := func() string {
		var vehicle db.Vehicle
		db.DB.First(&vehicle, "id = ?", car)
		return vehicle.Photo
	}
	a.want(200, ann, "PUT", "/vehicles/"+car, vehicleBody("car"))
	if saved() != photo {
		t.Error("the photo is lost when the request has none")
	}
	for _, bad := range []string{"https://example.test/x.jpg", "data:image/svg+xml;base64,AAAA", photo + strings.Repeat("A", 400000)} {
		a.want(422, ann, "PUT", "/vehicles/"+car, with(vehicleBody("car"), "photo", bad))
	}
	a.want(200, ann, "PUT", "/vehicles/"+car, with(vehicleBody("car"), "photo", ""))
	if saved() != "" {
		t.Error("the photo is still there")
	}

	url := "/vehicles/" + car + "/fillups"
	id := idOf(t, a.want(201, ann, "POST", url, with(fillupBody(car, ann.ID), "discount", 2.5)))
	for _, want := range []float32{2.5, 0} {
		var fillup db.Fillup
		db.DB.First(&fillup, "id = ?", id)
		if fillup.Discount != want {
			t.Errorf("discount %v, want %v", fillup.Discount, want)
		}
		a.want(200, ann, "PUT", url+"/"+id, fillupBody(car, ann.ID))
	}
	a.want(422, ann, "POST", url, with(fillupBody(car, ann.ID), "discount", -1))
}

func TestTankCapacities(t *testing.T) {
	a := newTestApp(t)
	anna := a.user("anna", db.USER)
	body := vehicleBody("panda")
	body["tankCapacities"] = map[string]float32{" GPL ": 38, "": 40, "empty": 0}
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", body))

	var got db.Vehicle
	json.Unmarshal(a.want(200, anna, "GET", "/vehicles/"+vehicle, nil).Body.Bytes(), &got)
	if len(got.TankCapacities) != 2 || got.TankCapacities["gpl"] != 38 || got.TankCapacities[""] != 40 {
		t.Fatalf("capacities = %v", got.TankCapacities)
	}
	// Clients that do not know about capacities leave them alone.
	a.want(200, anna, "PUT", "/vehicles/"+vehicle, vehicleBody("panda"))
	json.Unmarshal(a.want(200, anna, "GET", "/vehicles/"+vehicle, nil).Body.Bytes(), &got)
	if got.TankCapacities["gpl"] != 38 {
		t.Fatal("an update without capacities removed them")
	}
	body["tankCapacities"] = map[string]float32{"": -1}
	a.want(422, anna, "PUT", "/vehicles/"+vehicle, body)
}

func TestOdoReadings(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	other := idOf(t, a.want(201, bob, "POST", "/vehicles", vehicleBody("golf")))
	a.want(200, anna, "POST", "/vehicles/"+vehicle+"/reminders", map[string]any{"title": "Service", "dueOdo": 15000})

	reading := idOf(t, a.want(201, anna, "POST", "/vehicles/"+vehicle+"/odoReadings", map[string]any{"date": "2026-12-01", "odoReading": 15200}))
	a.want(422, anna, "POST", "/vehicles/"+vehicle+"/odoReadings", map[string]any{"date": "yesterday", "odoReading": 1})
	a.want(404, bob, "GET", "/vehicles/"+vehicle+"/odoReadings", nil)
	a.want(404, bob, "DELETE", "/vehicles/"+other+"/odoReadings/"+reading, nil)

	// A reading is enough to make a reminder by distance overdue.
	if w := a.want(200, anna, "GET", "/me/reminders", nil); !strings.Contains(w.Body.String(), `"status":"overdue"`) {
		t.Errorf("reminder not overdue: %s", w.Body)
	}
	a.want(200, anna, "DELETE", "/vehicles/"+vehicle+"/odoReadings/"+reading, nil)
	if count(t, &db.OdoReading{}) != 0 {
		t.Fatal("reading not deleted")
	}
}

func TestDefaultVehicle(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	settings := func(id string) map[string]any {
		return map[string]any{"currency": "EUR", "distanceUnit": 1, "dateFormat": "dd/MM/yyyy", "defaultVehicleId": id}
	}
	a.want(422, bob, "POST", "/me/settings", settings(vehicle)) // not bob's vehicle
	a.want(200, anna, "POST", "/me/settings", settings(vehicle))
	if w := a.want(200, anna, "GET", "/me", nil); !strings.Contains(w.Body.String(), `"defaultVehicleId":"`+vehicle+`"`) {
		t.Errorf("default vehicle not saved: %s", w.Body)
	}
	a.want(200, anna, "POST", "/me/settings", settings(""))
	if w := a.want(200, anna, "GET", "/me", nil); !strings.Contains(w.Body.String(), `"defaultVehicleId":""`) {
		t.Errorf("default vehicle not cleared: %s", w.Body)
	}
}

func TestExpenseCompletesReminder(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	other := idOf(t, a.want(201, bob, "POST", "/vehicles", vehicleBody("golf")))
	reminder := idOf(t, a.want(200, anna, "POST", "/vehicles/"+vehicle+"/reminders",
		map[string]any{"title": "Service", "dueDate": "2026-12-01", "repeatMonths": 12}))
	expense := func(vehicleId, userId, id string) map[string]any {
		return map[string]any{"id": id, "vehicleId": vehicleId, "userId": userId, "amount": 200,
			"expenseType": "Service", "date": "2026-12-10T00:00:00Z", "reminderId": reminder}
	}
	a.want(404, bob, "POST", "/vehicles/"+other+"/expenses", expense(other, bob.ID, "")) // reminder of another vehicle

	id := "7a1b0c3e-0000-4000-8000-000000000001"
	a.want(201, anna, "POST", "/vehicles/"+vehicle+"/expenses", expense(vehicle, anna.ID, id))
	a.want(201, anna, "POST", "/vehicles/"+vehicle+"/expenses", expense(vehicle, anna.ID, id)) // retry
	var got db.Reminder
	db.DB.First(&got, "id = ?", reminder)
	if got.DueDate != "2027-12-01" {
		t.Errorf("reminder should move once to 2027-12-01, got %q", got.DueDate)
	}
	if count(t, &db.Expense{}) != 1 {
		t.Errorf("expected one expense")
	}
}

func TestSharedAccess(t *testing.T) {
	a := newTestApp(t)
	anna, bob, carl := a.user("anna", db.USER), a.user("bob", db.USER), a.user("carl", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	v := "/vehicles/" + vehicle
	a.want(422, anna, "POST", v+"/users/"+bob.ID, map[string]any{"access": "admin"})
	a.want(200, anna, "POST", v+"/users/"+bob.ID, map[string]any{"access": "read"})
	a.want(200, anna, "POST", v+"/users/"+carl.ID, map[string]any{"access": "fillups"})
	expense := map[string]any{"vehicleId": vehicle, "amount": 10, "expenseType": "Wash", "date": "2026-12-10T00:00:00Z"}
	fillup := map[string]any{"vehicleId": vehicle, "fuelUnit": 0, "fuelQuantity": 30, "perUnitPrice": 1, "totalAmount": 30,
		"odoReading": 1000, "isTankFull": true, "date": "2026-12-10T00:00:00Z"}
	with := func(m map[string]any, userId string) map[string]any {
		out := map[string]any{"userId": userId}
		for k, val := range m {
			out[k] = val
		}
		return out
	}

	a.want(200, bob, "GET", v+"/expenses", nil)
	a.want(403, bob, "POST", v+"/expenses", with(expense, bob.ID))
	a.want(403, bob, "POST", v+"/fillups", with(fillup, bob.ID))
	a.want(403, carl, "POST", v+"/expenses", with(expense, carl.ID))
	fid := idOf(t, a.want(201, carl, "POST", v+"/fillups", with(fillup, carl.ID)))
	a.want(403, bob, "DELETE", v+"/fillups/"+fid, nil)
	a.want(403, carl, "PUT", v, vehicleBody("other"))
	a.want(200, bob, "DELETE", v+"/users/"+bob.ID, nil) // leaving is allowed

	// Back to full access.
	a.want(200, anna, "POST", v+"/users/"+carl.ID, map[string]any{})
	a.want(201, carl, "POST", v+"/expenses", with(expense, carl.ID))
}

func TestOwnershipFields(t *testing.T) {
	a := newTestApp(t)
	anna := a.user("anna", db.USER)
	body := vehicleBody("panda")
	body["purchasePrice"], body["purchaseOdo"] = 12000, 30000
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", body))
	a.want(200, anna, "PUT", "/vehicles/"+vehicle, vehicleBody("panda")) // fields missing: unchanged
	var got db.Vehicle
	db.DB.First(&got, "id = ?", vehicle)
	if got.PurchasePrice != 12000 || got.PurchaseOdo != 30000 {
		t.Errorf("ownership fields lost: %+v", got)
	}
	body["salePrice"] = -1
	a.want(422, anna, "PUT", "/vehicles/"+vehicle, body)
}

func TestEngineHours(t *testing.T) {
	a := newTestApp(t)
	anna := a.user("anna", db.USER)
	db.DB.Model(anna).Update("distance_unit", db.MILES)
	body := vehicleBody("tractor")
	body["usesHours"] = true
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", body))
	a.want(201, anna, "POST", "/vehicles/"+vehicle+"/fillups", map[string]any{"vehicleId": vehicle, "userId": anna.ID,
		"fuelUnit": 4, "fuelQuantity": 30, "totalAmount": 9, "odoReading": 120, "isTankFull": true,
		"chargeLocation": "home", "date": "2026-12-10T00:00:00Z"})
	var got db.Fillup
	db.DB.First(&got, "vehicle_id = ?", vehicle)
	if got.DistanceUnit != db.KILOMETERS || got.ChargeLocation != "home" {
		t.Errorf("hours must be stored unconverted, with the charge location: %+v", got)
	}
}

func TestVehicleListWithNewestEntries(t *testing.T) {
	a := newTestApp(t)
	anna := a.user("anna", db.USER)
	for _, name := range []string{"car", "van"} {
		body := vehicleBody(name)
		body["photo"] = "data:image/jpeg;base64,AAAA"
		vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", body))
		for _, day := range []string{"03", "01", "05", "04", "02"} {
			date := "2026-12-" + day + "T00:00:00Z"
			a.want(201, anna, "POST", "/vehicles/"+vehicle+"/fillups", map[string]any{"vehicleId": vehicle, "userId": anna.ID,
				"fuelUnit": 0, "fuelQuantity": 30, "totalAmount": 50, "odoReading": 1000, "isTankFull": true, "date": date})
			a.want(201, anna, "POST", "/vehicles/"+vehicle+"/expenses", map[string]any{"vehicleId": vehicle, "userId": anna.ID,
				"amount": 9, "expenseType": "toll", "date": date})
		}
	}
	for query, want := range map[string]int{"": 5, "?entries=0": 5, "?entries=2": 2, "?entries=50": 5} {
		var got []db.Vehicle
		w := a.want(200, anna, "GET", "/me/vehicles"+query, nil)
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got) != 2 {
			t.Fatalf("%s: %s", query, w.Body)
		}
		for _, v := range got {
			if len(v.Fillups) != want || len(v.Expenses) != want || v.Fillups[0].Date.Day() != 5 || v.Fillups[1].Date.Day() != 4 || v.Expenses[0].Date.Day() != 5 {
				t.Errorf("%s, %s: %d fillups and %d expenses, want the newest %d", query, v.Nickname, len(v.Fillups), len(v.Expenses), want)
			}
			if v.Photo == "" {
				t.Errorf("%s: no photo", v.Nickname)
			}
		}
	}
	a.want(422, anna, "GET", "/me/vehicles?entries=-1", nil)
	if w := a.want(200, anna, "GET", "/me", nil); strings.Contains(w.Body.String(), "base64") {
		t.Error("/me carries the photos of the vehicles")
	}
}

func TestEngineHoursConsumption(t *testing.T) {
	a := newTestApp(t)
	anna := a.user("anna", db.USER)
	body := vehicleBody("tractor")
	body["usesHours"] = true
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", body))
	for hours, date := range map[int]string{100: "2026-12-01T00:00:00Z", 110: "2026-12-10T00:00:00Z"} {
		a.want(201, anna, "POST", "/vehicles/"+vehicle+"/fillups", map[string]any{"vehicleId": vehicle, "userId": anna.ID,
			"fuelUnit": db.US_GALLON, "fuelQuantity": 5, "totalAmount": 20, "odoReading": hours, "isTankFull": true, "date": date})
	}
	// 5 US gallons in 10 hours.
	for option, want := range map[string]float32{"mpg": 2, "mpg_uk": 2.402, "litre_100km": 189.271, "km_litre": 0.528} {
		var got []models.MileageModel
		w := a.want(200, anna, "GET", "/vehicles/"+vehicle+"/mileage?since=2020-01-01T00:00:00Z&mileageOption="+option, nil)
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || len(got) != 1 {
			t.Fatalf("%s: %s", option, w.Body)
		}
		if diff := got[0].Mileage - want; diff < -0.001 || diff > 0.001 {
			t.Errorf("%s: got %v, want %v", option, got[0].Mileage, want)
		}
	}
}

func TestImportExpensesAndCharges(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("ev")))
	a.want(200, anna, "POST", "/vehicles/"+vehicle+"/users/"+bob.ID, map[string]any{"access": "read"})
	body := map[string]any{"vehicleId": vehicle, "timezone": "Europe/Rome",
		"data": []map[string]any{{"date": "2025-02-02T00:00:00Z", "odoReading": 520, "fuelQuantity": 20,
			"totalAmount": 5, "isTankFull": true, "fuelUnit": 4, "chargeLocation": "home"}},
		"expenses": []map[string]any{{"date": "2025-02-03T00:00:00Z", "amount": 400, "expenseType": "Tyres", "category": "tyres"}}}
	a.want(403, bob, "POST", "/import/generic", body) // read-only share
	a.want(200, anna, "POST", "/import/generic", body)
	var f db.Fillup
	var e db.Expense
	db.DB.First(&f, "vehicle_id = ?", vehicle)
	db.DB.First(&e, "vehicle_id = ?", vehicle)
	if f.FuelUnit != db.KILOWATT_HOUR || f.ChargeLocation != "home" || e.Category != "tyres" || e.Amount != 400 {
		t.Errorf("not imported as sent: %+v %+v", f, e)
	}
}

func TestChangeLog(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	v := "/vehicles/" + vehicle
	a.want(200, anna, "POST", v+"/users/"+bob.ID, nil)
	a.want(201, bob, "POST", v+"/expenses", map[string]any{"vehicleId": vehicle, "userId": bob.ID, "amount": 10,
		"expenseType": "Wash", "date": "2026-12-10T00:00:00Z"})
	a.want(422, bob, "POST", v+"/expenses", map[string]any{}) // failed: not logged
	var changes []db.ChangeLog
	_ = json.Unmarshal(a.want(200, anna, "GET", v+"/changes", nil).Body.Bytes(), &changes)
	if len(changes) != 2 || changes[0].UserName != "bob" || changes[0].Entity != "expenses" || changes[0].Action != "create" {
		t.Fatalf("got %+v", changes)
	}
	a.want(200, anna, "DELETE", v, nil)
	if count(t, &db.ChangeLog{}) != 0 {
		t.Error("log not deleted with the vehicle")
	}
}

// Deleting a vehicle must not leave its shares or attachments reachable.
func TestDeleteVehicleRemovesSharesAndAttachments(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	car := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("car")))
	v := "/vehicles/" + car
	a.want(200, anna, "POST", v+"/users/"+bob.ID, gin.H{"access": "read"})
	if w := a.upload(anna, v+"/attachments", "doc.pdf", map[string]string{"title": "doc"}); w.Code != 200 {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	var file db.Attachment
	if db.DB.First(&file).Error != nil {
		t.Fatal("no attachment row")
	}
	filePath := "/attachments/" + file.ID + "/file"
	a.want(200, bob, "GET", filePath, nil)

	a.want(200, anna, "DELETE", v, nil)

	a.want(404, bob, "GET", filePath, nil)
	if n := count(t, &db.UserVehicle{}); n != 0 {
		t.Errorf("%d user_vehicles rows left, want 0", n)
	}
	if n := count(t, &db.Attachment{}); n != 0 {
		t.Errorf("%d attachment rows left, want 0", n)
	}
	if n := count(t, &db.VehicleAttachment{}); n != 0 {
		t.Errorf("%d vehicle_attachments rows left, want 0", n)
	}
}

// A short but uniform Drivvo refuelings CSV must fail cleanly, not panic.
func TestDrivvoImportRejectsShortRows(t *testing.T) {
	a := newTestApp(t)
	anna := a.user("anna", db.USER)
	car := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("car")))
	short := "a,b,c,d,e\n1,2,3,4,5\n"
	w := a.sendFile(anna, "/import/drivvo", "short.csv", short, map[string]string{
		"vehicleID": car, "importLocation": "true",
	})
	if w.Code != 422 {
		t.Fatalf("short Drivvo CSV: %d %s, want 422", w.Code, w.Body)
	}
}

func TestDocumentExpiry(t *testing.T) {
	a := newTestApp(t)
	anna := a.user("anna", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	v := "/vehicles/" + vehicle
	if w := a.upload(anna, v+"/attachments", "policy.pdf", map[string]string{"title": "Insurance", "docType": "insurance", "expiresOn": "2027-03-31"}); w.Code != 200 {
		t.Fatalf("upload: %d %s", w.Code, w.Body)
	}
	if w := a.upload(anna, v+"/attachments", "x.pdf", map[string]string{"title": "x", "expiresOn": "soon"}); w.Code != 422 {
		t.Errorf("bad date accepted: %d", w.Code)
	}
	var r db.Reminder
	if db.DB.First(&r, "vehicle_id = ?", vehicle).Error != nil || r.DueDate != "2027-03-31" || r.Title != "Insurance" {
		t.Errorf("reminder: %+v", r)
	}
	if w := a.want(200, anna, "GET", v+"/attachments", nil); !strings.Contains(w.Body.String(), `"expiresOn":"2027-03-31"`) {
		t.Errorf("expiry not listed: %s", w.Body)
	}
}
