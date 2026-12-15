package controllers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hammond/db"
	"hammond/service"
)

func TestAttachmentPathStaysInData(t *testing.T) {
	a := newTestApp(t)
	anna := a.user("anna", db.USER)
	var uploaded []db.Attachment
	json.Unmarshal(a.upload(anna, "/upload", "receipt.jpg", nil).Body.Bytes(), &uploaded)
	if len(uploaded) != 1 {
		t.Fatal("upload failed")
	}
	id := uploaded[0].ID

	// A restored database could point an attachment anywhere.
	outside := filepath.Join(t.TempDir(), "secret.jpg")
	os.WriteFile(outside, []byte("secret"), 0o600)
	db.DB.Model(&db.Attachment{}).Where("id = ?", id).Update("path", outside)

	a.want(404, anna, "GET", "/attachments/"+id+"/file", nil)
	attachment, _ := db.GetAttachmentById(id)
	if err := service.DeleteAttachment(attachment); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatal("the file outside DATA was touched:", err)
	}
}

func TestSharedUsersSeeOnlyNames(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	vehicle := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	a.want(200, anna, "POST", "/vehicles/"+vehicle+"/users/"+bob.ID, nil)
	a.want(201, anna, "POST", "/vehicles/"+vehicle+"/fillups", fillupBody(vehicle, anna.ID))
	a.want(201, anna, "POST", "/vehicles/"+vehicle+"/expenses", expenseBody(vehicle, anna.ID))

	for _, path := range []string{"", "/fillups", "/expenses"} {
		body := a.want(200, bob, "GET", "/vehicles/"+vehicle+path, nil).Body.String()
		if strings.Contains(body, anna.Email) {
			t.Errorf("GET /vehicles/:id%s shows another user's email", path)
		}
		if !strings.Contains(body, `"name":"anna"`) {
			t.Errorf("GET /vehicles/:id%s lost the user's name: %s", path, body)
		}
	}
}

func TestAdminsCannotBeDisabled(t *testing.T) {
	a := newTestApp(t)
	root, other := a.user("root", db.ADMIN), a.user("other", db.ADMIN)
	a.want(422, root, "POST", "/users/"+other.ID+"/disable", nil)
	a.want(200, root, "POST", "/users/"+other.ID+"/enable", nil)
	a.want(404, root, "POST", "/users/missing/disable", nil)
}

func TestPushDevicesBelongToTheirUser(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	device := db.PushDevice{UserID: anna.ID, Endpoint: "https://push.example.test/anna", P256dh: "k", Auth: "a"}
	db.DB.Create(&device)

	a.want(200, bob, "DELETE", "/me/notifications/devices", map[string]string{"endpoint": device.Endpoint})
	if count(t, &db.PushDevice{}) != 1 {
		t.Fatal("another user deleted the device")
	}
	a.want(200, anna, "DELETE", "/me/notifications/devices", map[string]string{"endpoint": device.Endpoint})
	if count(t, &db.PushDevice{}) != 0 {
		t.Fatal("the owner could not delete the device")
	}
}
