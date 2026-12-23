package controllers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"hammond/db"
	"hammond/models"

	"github.com/gin-gonic/gin"
)

func (a *testApp) login(email, password string) (session models.LoginResponse) {
	a.t.Helper()
	w := a.want(200, nil, "POST", "/login", gin.H{"email": email, "password": password})
	_ = json.Unmarshal(w.Body.Bytes(), &session)
	return session
}

func (a *testApp) meWith(token string) int {
	req := httptest.NewRequest("GET", "/api/me", nil)
	req.Header.Set("Authorization", token)
	return a.send(nil, req).Code
}

func (a *testApp) refreshWith(token string) int {
	return a.do(nil, "POST", "/refresh", gin.H{"refreshToken": token}).Code
}

func TestTokensHaveOneUse(t *testing.T) {
	a := newTestApp(t)
	admin, bob := a.user("admin", db.ADMIN), a.user("bob", db.USER)
	a.want(200, admin, "PUT", "/users/"+bob.ID, gin.H{"name": "bob", "email": bob.Email, "role": db.USER, "password": "password1"})
	session := a.login(bob.Email, "password1")
	for name, got := range map[string][2]int{
		"access token":             {a.meWith(session.Token), 200},
		"refresh token":            {a.refreshWith(session.RefreshToken), 200},
		"refresh token for access": {a.meWith(session.RefreshToken), 401},
		"access token to refresh":  {a.refreshWith(session.Token), 401},
		"no token":                 {a.refreshWith(""), 401},
	} {
		if got[0] != got[1] {
			t.Errorf("%s = %d, want %d", name, got[0], got[1])
		}
	}
}

func TestNewPasswordClosesSessions(t *testing.T) {
	a := newTestApp(t)
	admin, bob := a.user("admin", db.ADMIN), a.user("bob", db.USER)
	resetLink := func() {
		sum := sha256.Sum256([]byte("link"))
		db.DB.Create(&db.PasswordReset{UserID: bob.ID, Hash: hex.EncodeToString(sum[:]), ExpiresAt: time.Now().Add(time.Hour)})
	}
	byAdmin := func(email, password string) {
		t.Helper()
		a.want(200, admin, "PUT", "/users/"+bob.ID, gin.H{"name": "bob", "email": email, "role": db.USER, "password": password})
	}
	closed := func(session models.LoginResponse) {
		t.Helper()
		if me, refresh := a.meWith(session.Token), a.refreshWith(session.RefreshToken); me != 401 || refresh != 401 {
			t.Errorf("old session: %d, refresh %d", me, refresh)
		}
	}
	byAdmin(bob.Email, "password1")

	old := a.login(bob.Email, "password1")
	resetLink()
	var renewed models.LoginResponse
	w := a.want(200, bob, "POST", "/changePassword", gin.H{"oldPassword": "password1", "newPassword": "password2"})
	_ = json.Unmarshal(w.Body.Bytes(), &renewed)
	closed(old)
	if a.meWith(renewed.Token) != 200 || a.refreshWith(renewed.RefreshToken) != 200 {
		t.Error("the session that changed the password is closed")
	}
	a.want(422, nil, "POST", "/auth/reset", gin.H{"token": "link", "password": "password3"})

	resetLink()
	a.want(200, nil, "POST", "/auth/reset", gin.H{"token": "link", "password": "password3"})
	closed(renewed)

	old = a.login(bob.Email, "password3")
	byAdmin(bob.Email, "") // the name only
	if a.meWith(old.Token) != 200 {
		t.Error("a change without password closed the session")
	}
	resetLink()
	byAdmin("bob2@example.test", "")
	a.want(422, nil, "POST", "/auth/reset", gin.H{"token": "link", "password": "password4"})
	byAdmin("bob2@example.test", "password5")
	closed(old)
}

func TestWrongPasswordsAreLimited(t *testing.T) {
	a := newTestApp(t)
	admin, eve := a.user("admin", db.ADMIN), a.user("eve", db.USER)
	a.want(200, admin, "PUT", "/users/"+eve.ID, gin.H{"name": "eve", "email": eve.Email, "role": db.USER, "password": "password1"})
	for range 9 {
		a.want(403, nil, "POST", "/login", gin.H{"email": eve.Email, "password": "wrong"})
	}
	a.login(eve.Email, "password1") // starts again from zero
	for range 5 {
		a.want(403, nil, "POST", "/login", gin.H{"email": "EVE@example.test", "password": "wrong"})
		a.want(403, eve, "POST", "/changePassword", gin.H{"oldPassword": "wrong", "newPassword": "password2"})
	}
	a.want(429, nil, "POST", "/login", gin.H{"email": eve.Email, "password": "password1"})
	a.want(429, eve, "POST", "/changePassword", gin.H{"oldPassword": "password1", "newPassword": "password2"})
}
