package controllers

import (
	"encoding/json"
	"maps"
	"testing"

	"hammond/db"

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
