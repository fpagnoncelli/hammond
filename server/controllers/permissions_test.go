package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hammond/common"
	"hammond/db"

	"github.com/gin-gonic/gin"
)

type testApp struct {
	t *testing.T
	r *gin.Engine
}

func newTestApp(t *testing.T) *testApp {
	t.Helper()
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	t.Setenv("CONFIG", dir)
	t.Setenv("DATA", dir)
	if _, err := db.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB.DB(); err == nil {
			sqlDB.Close()
		}
	})
	db.Migrate()

	r := gin.New()
	router := r.Group("/api", LimitBody)
	RegisterAnonController(router)
	RegisterCalendarController(router)
	router.Use(AuthMiddleware, RecordChanges)
	RegisterUserController(router)
	RegisterMastersController(router)
	RegisterAuthController(router)
	RegisterVehicleController(router)
	RegisterFilesController(router)
	RegisteImportController(router)
	RegisterReportsController(router)
	RegisterBackupController(router)
	RegisterReminderController(router)
	RegisterApiKeyController(router)
	RegisterOdoReadingController(router)
	return &testApp{t: t, r: r}
}

func (a *testApp) user(name string, role db.Role) *db.User {
	a.t.Helper()
	u := &db.User{Email: name + "@example.test", Name: name, Role: role, Currency: "EUR"}
	if err := db.DB.Create(u).Error; err != nil {
		a.t.Fatal(err)
	}
	return u
}

// do sends a JSON request as the user (nil: not logged in).
func (a *testApp) do(u *db.User, method, path string, body any) *httptest.ResponseRecorder {
	a.t.Helper()
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/api"+path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	return a.send(u, req)
}

func (a *testApp) send(u *db.User, req *http.Request) *httptest.ResponseRecorder {
	if u != nil {
		// The token of a login made now.
		current := *u
		db.DB.Model(u).Select("token_version").Take(&current)
		current.ID = u.ID
		token, _ := common.GenToken(&current)
		req.Header.Set("Authorization", token)
	}
	w := httptest.NewRecorder()
	a.r.ServeHTTP(w, req)
	return w
}

func (a *testApp) want(status int, u *db.User, method, path string, body any) *httptest.ResponseRecorder {
	a.t.Helper()
	w := a.do(u, method, path, body)
	if w.Code != status {
		name := "anonymous"
		if u != nil {
			name = u.Name
		}
		a.t.Errorf("%s: %s %s = %d, want %d: %s", name, method, path, w.Code, status, w.Body)
	}
	return w
}

func (a *testApp) upload(u *db.User, path, fileName string, fields map[string]string) *httptest.ResponseRecorder {
	a.t.Helper()
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	for k, v := range fields {
		form.WriteField(k, v)
	}
	part, _ := form.CreateFormFile("file", fileName)
	part.Write([]byte("content"))
	form.Close()
	req := httptest.NewRequest("POST", "/api"+path, &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return a.send(u, req)
}

func count(t *testing.T, model any) (n int64) {
	t.Helper()
	if err := db.DB.Model(model).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func vehicleBody(name string) gin.H {
	return gin.H{"nickname": name, "registration": "AA000AA", "make": "M", "model": "X", "fuelUnit": 0, "fuelType": 0}
}

func fillupBody(vehicleId, userId string) gin.H {
	return gin.H{"vehicleId": vehicleId, "userId": userId, "fuelUnit": 0, "fuelQuantity": 10, "perUnitPrice": 2,
		"totalAmount": 20, "odoReading": 1000, "isTankFull": true, "date": "2026-01-01T00:00:00Z"}
}

func expenseBody(vehicleId, userId string) gin.H {
	return gin.H{"vehicleId": vehicleId, "userId": userId, "amount": 5, "date": "2026-01-01T00:00:00Z"}
}

func idOf(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	var out struct{ ID string }
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.ID == "" {
		t.Fatalf("no id in %d %s", w.Code, w.Body)
	}
	return out.ID
}

func TestVehiclePermissions(t *testing.T) {
	a := newTestApp(t)
	admin, owner := a.user("admin", db.ADMIN), a.user("owner", db.USER)
	guest, stranger := a.user("guest", db.USER), a.user("stranger", db.USER)

	car := idOf(t, a.want(201, owner, "POST", "/vehicles", vehicleBody("car")))
	other := idOf(t, a.want(201, stranger, "POST", "/vehicles", vehicleBody("other")))
	v := "/vehicles/" + car
	a.want(200, owner, "POST", v+"/users/"+guest.ID, gin.H{})
	fillup := idOf(t, a.want(201, owner, "POST", v+"/fillups", fillupBody(car, owner.ID)))
	expense := idOf(t, a.want(201, guest, "POST", v+"/expenses", expenseBody(car, guest.ID)))

	reads := []string{v, v + "/stats", v + "/users", v + "/fillups", v + "/fuelSubTypes", v + "/fillups/" + fillup,
		v + "/expenses", v + "/expenses/" + expense, v + "/attachments", v + "/mileage?since=2020-01-01T00:00:00Z"}
	for _, path := range reads {
		a.want(401, nil, "GET", path, nil)
		a.want(200, owner, "GET", path, nil)
		a.want(200, guest, "GET", path, nil)
		// Being an admin does not open other people's vehicles.
		a.want(404, stranger, "GET", path, nil)
		a.want(404, admin, "GET", path, nil)
	}

	generic := func(id string) gin.H { return gin.H{"vehicleId": id, "timezone": "Europe/Rome", "data": []gin.H{{}}} }
	for _, req := range []struct {
		method, path string
		body         any
	}{
		{"PUT", v, vehicleBody("stolen")},
		{"DELETE", v, nil},
		{"POST", v + "/users/" + stranger.ID, gin.H{}},
		{"DELETE", v + "/users/" + guest.ID, nil},
		{"POST", v + "/users/" + stranger.ID + "/transfer", gin.H{}},
		{"POST", v + "/fillups", fillupBody(car, stranger.ID)},
		{"PUT", v + "/fillups/" + fillup, fillupBody(car, stranger.ID)},
		{"DELETE", v + "/fillups/" + fillup, nil},
		{"POST", v + "/expenses", expenseBody(car, stranger.ID)},
		{"PUT", v + "/expenses/" + expense, expenseBody(car, stranger.ID)},
		{"DELETE", v + "/expenses/" + expense, nil},
		// Through a vehicle the caller does own.
		{"GET", "/vehicles/" + other + "/fillups/" + fillup, nil},
		{"PUT", "/vehicles/" + other + "/fillups/" + fillup, fillupBody(other, stranger.ID)},
		{"DELETE", "/vehicles/" + other + "/fillups/" + fillup, nil},
		{"GET", "/vehicles/" + other + "/expenses/" + expense, nil},
		{"PUT", "/vehicles/" + other + "/expenses/" + expense, expenseBody(other, stranger.ID)},
		{"DELETE", "/vehicles/" + other + "/expenses/" + expense, nil},
		{"POST", "/vehicles/" + other + "/fillups", fillupBody(car, stranger.ID)},
		{"POST", "/vehicles/" + other + "/expenses", expenseBody(car, stranger.ID)},
		// On behalf of someone who does not use the vehicle.
		{"POST", "/vehicles/" + other + "/fillups", fillupBody(other, owner.ID)},
		{"POST", "/import/generic", generic(car)},
	} {
		a.want(404, stranger, req.method, req.path, req.body)
	}
	if w := a.upload(stranger, v+"/attachments", "a.png", map[string]string{"title": "x"}); w.Code != 404 {
		t.Errorf("stranger attached a file: %d", w.Code)
	}
	if w := a.upload(stranger, "/import/drivvo", "a.csv", map[string]string{"vehicleID": car, "importLocation": "true"}); w.Code != 404 {
		t.Errorf("stranger imported: %d", w.Code)
	}
	if f, e, u := count(t, &db.Fillup{}), count(t, &db.Expense{}), count(t, &db.UserVehicle{}); f != 1 || e != 1 || u != 3 {
		t.Errorf("data changed: %d fillups, %d expenses, %d links", f, e, u)
	}

	// Sharing gives everything except control of the vehicle itself.
	a.want(403, guest, "PUT", v, vehicleBody("x"))
	a.want(403, guest, "DELETE", v, nil)
	a.want(403, guest, "POST", v+"/users/"+stranger.ID, gin.H{})
	a.want(403, guest, "DELETE", v+"/users/"+owner.ID, nil)
	a.want(403, guest, "POST", v+"/users/"+guest.ID+"/transfer", gin.H{})
	a.want(200, guest, "PUT", v+"/fillups/"+fillup, fillupBody(car, owner.ID))
	a.want(200, owner, "PUT", v+"/expenses/"+expense, expenseBody(car, guest.ID))
	a.want(200, owner, "PUT", v, vehicleBody("renamed"))

	// No transfer to someone without the vehicle: it would lose its owner.
	a.want(422, owner, "POST", v+"/users/"+stranger.ID+"/transfer", gin.H{})
	a.want(422, owner, "POST", v+"/users/nobody", gin.H{})

	// Moving an entry between two own vehicles, as the edit page does.
	second := idOf(t, a.want(201, owner, "POST", "/vehicles", vehicleBody("second")))
	a.want(200, owner, "PUT", "/vehicles/"+second+"/fillups/"+fillup, fillupBody(second, owner.ID))
	a.want(404, guest, "GET", v+"/fillups/"+fillup, nil)

	// Who left keeps their name on past entries, but cannot get new ones.
	a.want(200, guest, "DELETE", v+"/users/"+guest.ID, nil)
	a.want(404, guest, "GET", v, nil)
	a.want(200, owner, "PUT", v+"/expenses/"+expense, expenseBody(car, guest.ID))
	a.want(404, owner, "POST", v+"/expenses", expenseBody(car, guest.ID))

	a.want(200, owner, "POST", v+"/users/"+guest.ID, gin.H{})
	a.want(200, owner, "POST", v+"/users/"+guest.ID+"/transfer", gin.H{})
	a.want(403, owner, "DELETE", v, nil)
	a.want(200, guest, "DELETE", v, nil)
}

func TestAdminOnlyRoutes(t *testing.T) {
	a := newTestApp(t)
	admin, bob := a.user("admin", db.ADMIN), a.user("bob", db.USER)
	register := gin.H{"name": "eve", "email": "eve@example.test", "password": "password1", "currency": "EUR", "distanceUnit": 1, "role": 0}
	settings := gin.H{"currency": "EUR", "distanceUnit": 1, "dateFormat": "dd/MM/yyyy"}

	a.want(403, bob, "POST", "/register", register)
	a.want(403, bob, "POST", "/users/"+bob.ID+"/disable", gin.H{})
	a.want(403, bob, "POST", "/settings", settings)
	a.want(403, bob, "GET", "/vehicles", nil)
	a.want(403, bob, "GET", "/quickEntries", nil)
	// Anybody could create an admin on a system already in use.
	a.want(403, nil, "POST", "/auth/initialize", register)
	if n := count(t, &db.User{}); n != 2 {
		t.Fatalf("%d users, want 2", n)
	}

	a.want(200, bob, "POST", "/me/settings", settings)
	a.want(200, admin, "POST", "/settings", settings)
	a.want(200, admin, "GET", "/vehicles", nil)
	a.want(201, admin, "POST", "/register", register)

	if body := a.want(200, bob, "GET", "/users", nil).Body.String(); strings.Contains(body, "@example.test") || !strings.Contains(body, admin.ID) {
		t.Errorf("users seen by a user: %s", body)
	}
	if body := a.want(200, admin, "GET", "/users", nil).Body.String(); !strings.Contains(body, "bob@example.test") {
		t.Errorf("users seen by the admin: %s", body)
	}
}

func TestInitializeEmptySystem(t *testing.T) {
	a := newTestApp(t)
	first := gin.H{"name": "a", "email": "a@example.test", "password": "password1", "currency": "EUR", "distanceUnit": 1}
	a.want(201, nil, "POST", "/auth/initialize", first)
	a.want(403, nil, "POST", "/auth/initialize", first)
}

// Two requests racing an empty database must not both become admin.
func TestInitializeIsNotRacy(t *testing.T) {
	a := newTestApp(t)
	one := gin.H{"name": "one", "email": "one@example.test", "password": "password1", "currency": "EUR", "distanceUnit": 1}
	two := gin.H{"name": "two", "email": "two@example.test", "password": "password1", "currency": "EUR", "distanceUnit": 1}

	codes := make(chan int, 2)
	start := make(chan struct{})
	for _, body := range []gin.H{one, two} {
		go func(body gin.H) {
			<-start
			codes <- a.do(nil, "POST", "/auth/initialize", body).Code
		}(body)
	}
	close(start)
	first, second := <-codes, <-codes

	successes := 0
	for _, code := range []int{first, second} {
		if code == 201 {
			successes++
		} else if code != 403 {
			t.Errorf("unexpected status %d", code)
		}
	}
	if successes != 1 {
		t.Errorf("%d requests succeeded, want exactly 1", successes)
	}
	if n := count(t, &db.User{}); n != 1 {
		t.Errorf("%d users were created, want 1", n)
	}
}

func TestDisabledAndDeletedUsersLoseAccess(t *testing.T) {
	a := newTestApp(t)
	admin, bob, gone := a.user("admin", db.ADMIN), a.user("bob", db.USER), a.user("gone", db.USER)
	_, refreshToken := common.GenToken(bob)
	a.want(200, bob, "GET", "/me", nil)
	a.want(200, nil, "POST", "/refresh", gin.H{"refreshToken": refreshToken})

	a.want(200, admin, "POST", "/users/"+bob.ID+"/disable", gin.H{})
	db.DB.Delete(&db.User{}, "id = ?", gone.ID)
	a.want(401, bob, "GET", "/me", nil)
	a.want(401, gone, "GET", "/me/vehicles", nil)
	a.want(401, nil, "POST", "/refresh", gin.H{"refreshToken": refreshToken})
}

func TestFilePermissions(t *testing.T) {
	a := newTestApp(t)
	owner, guest, stranger := a.user("owner", db.USER), a.user("guest", db.USER), a.user("stranger", db.USER)

	entry := idOf(t, a.upload(owner, "/quickEntries", "receipt.png", map[string]string{"comments": "c"}))
	a.want(404, stranger, "GET", "/quickEntries/"+entry, nil)
	a.want(404, stranger, "POST", "/quickEntries/"+entry+"/process", gin.H{})
	a.want(404, stranger, "DELETE", "/quickEntries/"+entry, nil)
	a.want(200, owner, "POST", "/quickEntries/"+entry+"/process", gin.H{})

	var receipt db.Attachment
	db.DB.First(&receipt)
	a.want(200, owner, "GET", "/attachments/"+receipt.ID+"/file", nil)
	a.want(404, stranger, "GET", "/attachments/"+receipt.ID+"/file", nil)
	a.want(404, owner, "GET", "/attachments/none/file", nil)

	car := idOf(t, a.want(201, owner, "POST", "/vehicles", vehicleBody("car")))
	a.want(200, owner, "POST", "/vehicles/"+car+"/users/"+guest.ID, gin.H{})
	for name, inline := range map[string]bool{"doc.PDF": true, "page.html": false, "image.svg": false} {
		if w := a.upload(owner, "/vehicles/"+car+"/attachments", name, map[string]string{"title": "t"}); w.Code != 200 {
			t.Fatalf("upload %s: %d %s", name, w.Code, w.Body)
		}
		var file db.Attachment
		db.DB.First(&file, "original_name = ?", name)
		path := fmt.Sprintf("/attachments/%s/file", file.ID)
		w := a.want(200, guest, "GET", path, nil)
		if got := !strings.HasPrefix(w.Header().Get("Content-Disposition"), "attachment"); got != inline {
			t.Errorf("%s opens in the browser: %v, want %v", name, got, inline)
		}
		a.want(404, stranger, "GET", path, nil)
		os.Remove(filepath.FromSlash(file.Path))
		a.want(404, guest, "GET", path, nil)
	}
	a.want(204, owner, "DELETE", "/quickEntries/"+entry, nil)
}
