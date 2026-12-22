package controllers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"hammond/db"
	"hammond/service"

	"github.com/gin-gonic/gin"
)

func TestManageUsers(t *testing.T) {
	a := newTestApp(t)
	admin, bob, eve := a.user("admin", db.ADMIN), a.user("bob", db.USER), a.user("eve", db.USER)
	login := func(email, password string) int {
		return a.do(nil, "POST", "/login", gin.H{"email": email, "password": password}).Code
	}
	model := func(changes ...any) gin.H {
		m := gin.H{"name": "Bob", "email": "Robert@example.test", "role": db.USER}
		for i := 0; i < len(changes); i += 2 {
			m[changes[i].(string)] = changes[i+1]
		}
		return m
	}

	a.want(403, bob, "PUT", "/users/"+eve.ID, model())
	a.want(403, bob, "DELETE", "/users/"+eve.ID, nil)
	a.want(200, admin, "PUT", "/users/"+bob.ID, model("password", "password1"))
	a.want(200, admin, "PUT", "/users/"+bob.ID, model()) // keeps the password
	if code := login("robert@example.test", "password1"); code != 200 {
		t.Errorf("login after the change: %d", code)
	}
	a.want(422, admin, "PUT", "/users/"+bob.ID, model("password", "short"))
	a.want(422, admin, "PUT", "/users/"+bob.ID, model("email", "EVE@example.test"))
	a.want(422, admin, "PUT", "/users/"+bob.ID, model("role", 7))
	register := gin.H{"name": "x", "email": "Eve@example.test", "password": "password1", "currency": "EUR", "distanceUnit": 1, "role": db.USER}
	if body := a.want(422, admin, "POST", "/register", register).Body.String(); !strings.Contains(body, "already has this email") {
		t.Errorf("registering a taken email: %s", body)
	}
	a.want(422, admin, "PUT", "/users/"+admin.ID, model())
	a.want(404, admin, "PUT", "/users/nobody", model())

	car := idOf(t, a.want(201, bob, "POST", "/vehicles", vehicleBody("car")))
	a.want(200, bob, "POST", "/vehicles/"+car+"/users/"+eve.ID, gin.H{})
	a.want(201, eve, "POST", "/vehicles/"+car+"/fillups", fillupBody(car, eve.ID))
	a.upload(eve, "/quickEntries", "photo.png", nil)
	var photo db.Attachment
	db.DB.First(&photo)

	a.want(422, admin, "DELETE", "/users/"+bob.ID, nil) // owns a vehicle
	a.want(422, admin, "DELETE", "/users/"+admin.ID, nil)
	a.want(200, admin, "DELETE", "/users/"+eve.ID, nil)
	a.want(404, admin, "DELETE", "/users/"+eve.ID, nil)
	a.want(401, eve, "GET", "/me", nil)
	if n := count(t, &db.Fillup{}) + count(t, &db.QuickEntry{}) + count(t, &db.Attachment{}); n != 1 {
		t.Errorf("only the fillup should be left, got %d records", n)
	}
	if _, err := os.Stat(photo.Path); !os.IsNotExist(err) {
		t.Error("the photo is still on the disk")
	}
	a.want(200, bob, "DELETE", "/vehicles/"+car, nil)
	a.want(200, admin, "DELETE", "/users/"+bob.ID, nil)
}

func TestDeleteAttachment(t *testing.T) {
	a := newTestApp(t)
	owner, guest, stranger := a.user("owner", db.USER), a.user("guest", db.USER), a.user("stranger", db.USER)
	car := idOf(t, a.want(201, owner, "POST", "/vehicles", vehicleBody("car")))
	url := "/vehicles/" + car + "/attachments"
	a.want(200, owner, "POST", "/vehicles/"+car+"/users/"+guest.ID, gin.H{})
	add := func(u *db.User) db.Attachment {
		a.upload(u, url, "doc.pdf", map[string]string{"title": "t"})
		var file db.Attachment
		db.DB.Order("created_at desc").First(&file)
		return file
	}

	ofOwner, ofGuest, other := add(owner), add(guest), add(guest)
	a.want(404, stranger, "DELETE", url+"/"+ofOwner.ID, nil)
	a.want(403, guest, "DELETE", url+"/"+ofOwner.ID, nil)
	a.want(200, guest, "DELETE", url+"/"+ofGuest.ID, nil)
	a.want(200, owner, "DELETE", url+"/"+other.ID, nil)
	a.want(404, owner, "DELETE", url+"/"+other.ID, nil)
	if _, err := os.Stat(other.Path); !os.IsNotExist(err) {
		t.Error("the file is still on the disk")
	}
	if body := a.want(200, owner, "GET", url, nil).Body.String(); !strings.Contains(body, ofOwner.ID) || strings.Contains(body, other.ID) {
		t.Errorf("attachments left: %s", body)
	}

	// A quick entry photo is not an attachment of the vehicle.
	a.upload(owner, "/quickEntries", "photo.png", nil)
	var entry db.QuickEntry
	db.DB.First(&entry)
	a.want(404, owner, "DELETE", url+"/"+entry.AttachmentID, nil)
}

func TestTwoStepLogin(t *testing.T) {
	a := newTestApp(t)
	admin, bob := a.user("admin", db.ADMIN), a.user("bob", db.USER)
	a.want(200, admin, "PUT", "/users/"+bob.ID, gin.H{"name": "bob", "email": bob.Email, "role": db.USER, "password": "password1"})
	login := func(code string) int {
		return a.do(nil, "POST", "/login", gin.H{"email": bob.Email, "password": "password1", "code": code}).Code
	}

	var setup struct{ Secret string }
	_ = json.Unmarshal(a.want(200, bob, "POST", "/me/totp/setup", nil).Body.Bytes(), &setup)
	a.want(422, bob, "POST", "/me/totp/enable", gin.H{"code": "000000", "password": "password1"})
	code := service.TotpCode(setup.Secret, time.Now())
	a.want(422, bob, "POST", "/me/totp/enable", gin.H{"code": code})
	a.want(403, bob, "POST", "/me/totp/enable", gin.H{"code": code, "password": "wrong"})
	var enabled struct{ RecoveryCodes []string }
	_ = json.Unmarshal(a.want(200, bob, "POST", "/me/totp/enable", gin.H{"code": code, "password": "password1"}).Body.Bytes(), &enabled)
	if len(enabled.RecoveryCodes) != 10 {
		t.Fatalf("recovery codes: %v", enabled.RecoveryCodes)
	}

	if got := login(""); got != 401 {
		t.Errorf("no code: %d", got)
	}
	if got := login(code); got != 403 {
		t.Errorf("a code used for enabling must not work again: %d", got)
	}
	if got := login(enabled.RecoveryCodes[0]); got != 200 {
		t.Errorf("recovery code: %d", got)
	}
	if got := login(enabled.RecoveryCodes[0]); got != 403 {
		t.Errorf("recovery code used twice: %d", got)
	}
	a.want(403, bob, "POST", "/users/"+bob.ID+"/totp/reset", nil)
	a.want(200, admin, "POST", "/users/"+bob.ID+"/totp/reset", nil)
	if got := login(""); got != 200 {
		t.Errorf("after reset: %d", got)
	}
}

func TestPasswordReset(t *testing.T) {
	a := newTestApp(t)
	bob := a.user("bob", db.USER)
	sum := sha256.Sum256([]byte("token-1"))
	db.DB.Create(&db.PasswordReset{UserID: bob.ID, Hash: hex.EncodeToString(sum[:]), ExpiresAt: time.Now().Add(time.Hour)})
	old := sha256.Sum256([]byte("token-old"))
	db.DB.Create(&db.PasswordReset{UserID: bob.ID, Hash: hex.EncodeToString(old[:]), ExpiresAt: time.Now().Add(-time.Minute)})

	a.want(200, nil, "POST", "/auth/forgot", gin.H{"email": "nobody@example.test"}) // same answer for unknown addresses
	a.want(422, nil, "POST", "/auth/reset", gin.H{"token": "token-old", "password": "password2"})
	a.want(422, nil, "POST", "/auth/reset", gin.H{"token": "token-1", "password": "short"})
	a.want(200, nil, "POST", "/auth/reset", gin.H{"token": "token-1", "password": "password2"})
	a.want(422, nil, "POST", "/auth/reset", gin.H{"token": "token-1", "password": "password3"}) // used
	if code := a.do(nil, "POST", "/login", gin.H{"email": bob.Email, "password": "password2"}).Code; code != 200 {
		t.Errorf("login with the new password: %d", code)
	}
}
