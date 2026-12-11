package service

import (
	"errors"
	"testing"

	"hammond/db"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupDB(t *testing.T) {
	t.Helper()
	d, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.AutoMigrate(&db.User{}, &db.Setting{}); err != nil {
		t.Fatal(err)
	}
	db.DB = d
}

func withConfig(t *testing.T, cfg OIDCConfig) {
	t.Helper()
	GetOIDCConfig() // make sure the Once has fired
	old := oidcConfig
	oidcConfig = cfg
	t.Cleanup(func() { oidcConfig = old })
}

func addUser(t *testing.T, email string) *db.User {
	u := &db.User{Email: email, Name: email, Role: db.USER}
	u.SetPassword("x")
	if err := db.CreateUser(u); err != nil {
		t.Fatal(err)
	}
	return u
}

var yes, no = true, false

func TestOIDCLinksExistingUserByVerifiedEmail(t *testing.T) {
	setupDB(t)
	withConfig(t, OIDCConfig{Issuer: "https://idp", ClientID: "c", RequireVerifiedEmail: true})
	u := addUser(t, "anna@example.test")

	got, err := FindOrCreateOIDCUser(&OIDCClaims{Issuer: "https://idp", Subject: "sub-1", Email: "Anna@Example.test", EmailVerified: &yes})
	if err != nil || got.ID != u.ID {
		t.Fatalf("got %v, %v", got, err)
	}
	// Later logins match on the subject even if the email changes.
	got, err = FindOrCreateOIDCUser(&OIDCClaims{Issuer: "https://idp", Subject: "sub-1", Email: "new@example.test", EmailVerified: &yes})
	if err != nil || got.ID != u.ID {
		t.Fatalf("by subject: got %v, %v", got, err)
	}
}

func TestOIDCDoesNotTakeOverLinkedAccount(t *testing.T) {
	setupDB(t)
	withConfig(t, OIDCConfig{Issuer: "https://idp", ClientID: "c", RequireVerifiedEmail: true, AutoRegister: true})
	addUser(t, "anna@example.test")
	if _, err := FindOrCreateOIDCUser(&OIDCClaims{Issuer: "https://idp", Subject: "sub-1", Email: "anna@example.test", EmailVerified: &yes}); err != nil {
		t.Fatal(err)
	}
	_, err := FindOrCreateOIDCUser(&OIDCClaims{Issuer: "https://idp", Subject: "sub-2", Email: "anna@example.test", EmailVerified: &yes})
	if !errors.Is(err, ErrOIDCNotRegistered) {
		t.Fatalf("expected not_registered, got %v", err)
	}
}

func TestOIDCRequiresVerifiedEmail(t *testing.T) {
	setupDB(t)
	withConfig(t, OIDCConfig{Issuer: "https://idp", ClientID: "c", RequireVerifiedEmail: true})
	addUser(t, "anna@example.test")
	for _, v := range []*bool{nil, &no} {
		_, err := FindOrCreateOIDCUser(&OIDCClaims{Issuer: "https://idp", Subject: "sub-1", Email: "anna@example.test", EmailVerified: v})
		if !errors.Is(err, ErrOIDCEmailNotVerified) {
			t.Errorf("verified=%v: expected email_not_verified, got %v", v, err)
		}
	}
}

func TestOIDCAutoRegisterAndDisabled(t *testing.T) {
	setupDB(t)
	withConfig(t, OIDCConfig{Issuer: "https://idp", ClientID: "c", RequireVerifiedEmail: true})
	c := &OIDCClaims{Issuer: "https://idp", Subject: "sub-9", Email: "new@example.test", EmailVerified: &yes, Name: "New"}
	if _, err := FindOrCreateOIDCUser(c); !errors.Is(err, ErrOIDCNotRegistered) {
		t.Fatalf("without auto-register: %v", err)
	}
	withConfig(t, OIDCConfig{Issuer: "https://idp", ClientID: "c", RequireVerifiedEmail: true, AutoRegister: true})
	u, err := FindOrCreateOIDCUser(c)
	if err != nil || u.Role != db.USER || u.Name != "New" {
		t.Fatalf("auto-register: %+v, %v", u, err)
	}
	db.DB.Model(u).Update("is_disabled", true)
	if _, err := FindOrCreateOIDCUser(c); !errors.Is(err, ErrOIDCDisabled) {
		t.Fatalf("disabled: %v", err)
	}
}

func TestLoginCodeSingleUse(t *testing.T) {
	code := NewLoginCode("u1")
	if id, ok := RedeemLoginCode(code); !ok || id != "u1" {
		t.Fatal("first redeem failed")
	}
	if _, ok := RedeemLoginCode(code); ok {
		t.Fatal("code reused")
	}
	if _, ok := RedeemLoginCode("nope"); ok {
		t.Fatal("unknown code accepted")
	}
}
