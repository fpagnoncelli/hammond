package controllers

import (
	"testing"

	"hammond/db"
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
