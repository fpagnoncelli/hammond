package controllers

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"hammond/db"
	"hammond/models"

	"github.com/gin-gonic/gin"
)

// send a file with the given content; upload always sends "content".
func (a *testApp) sendFile(u *db.User, path, name, content string, fields map[string]string) *httptest.ResponseRecorder {
	a.t.Helper()
	var buf bytes.Buffer
	form := multipart.NewWriter(&buf)
	for k, v := range fields {
		form.WriteField(k, v)
	}
	part, _ := form.CreateFormFile("file", name)
	io.WriteString(part, content)
	form.Close()
	req := httptest.NewRequest("POST", "/api"+path, &buf)
	req.Header.Set("Content-Type", form.FormDataContentType())
	return a.send(u, req)
}

func TestAttachmentTypeIsNotGuessed(t *testing.T) {
	a := newTestApp(t)
	bob := a.user("bob", db.USER)
	car := idOf(t, a.want(201, bob, "POST", "/vehicles", vehicleBody("car")))
	for ext := range inlineTypes {
		if w := a.sendFile(bob, "/vehicles/"+car+"/attachments", "x"+ext, "<script>alert(1)</script>", map[string]string{"title": "t"}); w.Code != 200 {
			t.Fatalf("upload %s: %d %s", ext, w.Code, w.Body)
		}
		var file db.Attachment
		db.DB.First(&file, "original_name = ?", "x"+ext)
		w := a.want(200, bob, "GET", "/attachments/"+file.ID+"/file", nil)
		if got := w.Header().Get("Content-Type"); got != inlineTypes[ext] {
			t.Errorf("%s is sent as %q", ext, got)
		}
	}
}

func TestSharedAccessCoversTheVehicleInTheBody(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	hers := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("hers")))
	his := idOf(t, a.want(201, bob, "POST", "/vehicles", vehicleBody("his")))
	fillup := idOf(t, a.want(201, bob, "POST", "/vehicles/"+his+"/fillups", fillupBody(his, bob.ID)))
	expense := idOf(t, a.want(201, bob, "POST", "/vehicles/"+his+"/expenses", expenseBody(his, bob.ID)))

	try := func(access string, fillups, expenses [2]int) {
		t.Helper()
		a.want(200, anna, "POST", "/vehicles/"+hers+"/users/"+bob.ID, gin.H{"access": access})
		a.want(fillups[0], bob, "POST", "/vehicles/"+his+"/fillups", fillupBody(hers, bob.ID))
		a.want(fillups[1], bob, "PUT", "/vehicles/"+his+"/fillups/"+fillup, fillupBody(hers, bob.ID))
		a.want(expenses[0], bob, "POST", "/vehicles/"+his+"/expenses", expenseBody(hers, bob.ID))
		a.want(expenses[1], bob, "PUT", "/vehicles/"+his+"/expenses/"+expense, expenseBody(hers, bob.ID))
	}
	try("read", [2]int{403, 403}, [2]int{403, 403})
	try("fillups", [2]int{201, 200}, [2]int{403, 403})

	var moved int64
	db.DB.Model(&db.ChangeLog{}).Where("vehicle_id IN ? AND entity = ? AND action = ?", []string{hers, his}, "fillups", "update").Count(&moved)
	if moved != 2 {
		t.Errorf("a moved fillup is in the log of %d vehicles, want 2", moved)
	}
}

func TestFuellyImportNeedsWriteAccess(t *testing.T) {
	a := newTestApp(t)
	anna, bob := a.user("anna", db.USER), a.user("bob", db.USER)
	hers := idOf(t, a.want(201, anna, "POST", "/vehicles", vehicleBody("panda")))
	header := "Type,MPG,Date,Time,Vehicle,Odometer,Filled Up,Cost/Gallon,Gallons,Total Cost,Octane,Gas Brand,Location,Tags,Payment Type,Tire Pressure,Notes,Services\n"
	gas := header + "Gas,0,2026-01-01,10:00,panda,100,Full,1,1,1,,,,,,,,\n"
	service := header + "Service,0,2026-01-01,10:00,panda,100,,,,1,,,,,,,,Oil\n"
	try := func(want int, content string) {
		t.Helper()
		if w := a.sendFile(bob, "/import/fuelly", "f.csv", content, nil); w.Code != want {
			t.Errorf("import = %d, want %d: %s", w.Code, want, w.Body)
		}
	}
	share := func(access string) {
		a.want(200, anna, "POST", "/vehicles/"+hers+"/users/"+bob.ID, gin.H{"access": access})
	}
	share("read")
	try(422, gas)
	share("fillups")
	try(200, gas)
	try(422, service)
	share("")
	try(200, service)
	try(422, "a,b\n1,2\n")

	var logged int64
	db.DB.Model(&db.ChangeLog{}).Where("vehicle_id = ? AND entity = ?", hers, "import").Count(&logged)
	if logged != 2 {
		t.Errorf("%d imports in the log, want 2", logged)
	}
	a.want(201, bob, "POST", "/vehicles", vehicleBody("panda"))
	try(422, gas) // two vehicles with this name
}

func TestRequestsAreLimited(t *testing.T) {
	a := newTestApp(t)
	bob := a.user("bob", db.USER)
	car := idOf(t, a.want(201, bob, "POST", "/vehicles", vehicleBody("car")))

	// Anonymous: neither the JSON nor the file is read to the end.
	for path, contentType := range map[string]string{"/login": "application/json", "/upload": "multipart/form-data; boundary=x"} {
		body := &countingReader{Reader: io.MultiReader(strings.NewReader("--x\r\nContent-Disposition: form-data; name=\"file\"; filename=\"f\"\r\n\r\n"), io.LimitReader(zeros{}, 200<<20))}
		if contentType == "application/json" {
			body = &countingReader{Reader: io.MultiReader(strings.NewReader(`{"email":"`), io.LimitReader(zeros{}, 200<<20))}
		}
		req := httptest.NewRequest("POST", "/api"+path, body)
		req.Header.Set("Content-Type", contentType)
		if w := a.send(nil, req); w.Code < 400 {
			t.Errorf("%s = %d", path, w.Code)
		}
		if body.read > 2*maxBody {
			t.Errorf("%s: %d bytes were read", path, body.read)
		}
	}

	rows := func(n int) string {
		return `{"vehicleId":"` + car + `","timezone":"UTC","data":[` + strings.TrimSuffix(strings.Repeat(`{},`, n), ",") + `]}`
	}
	req := httptest.NewRequest("POST", "/api/import/generic", strings.NewReader(rows(models.MaxImportRows+1)))
	req.Header.Set("Content-Type", "application/json")
	if w := a.send(bob, req); w.Code != 400 || !strings.Contains(w.Body.String(), models.ErrTooManyRows.Error()) {
		t.Errorf("too many rows: %d %.200s", w.Code, w.Body)
	}
	// A photo of a few MB is fine.
	if w := a.sendFile(bob, "/vehicles/"+car+"/attachments", "a.jpg", strings.Repeat("x", 8<<20), map[string]string{"title": "t"}); w.Code != 200 {
		t.Errorf("attachment of 8 MB: %d %s", w.Code, w.Body)
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = '0'
	}
	return len(p), nil
}

type countingReader struct {
	io.Reader
	read int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	r.read += int64(n)
	return n, err
}
