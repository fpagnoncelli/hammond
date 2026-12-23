package service

import (
	"encoding/json"
	"errors"
	"testing"

	"hammond/db"
	"hammond/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupDB(t *testing.T) {
	t.Helper()
	d, err := gorm.Open(sqlite.Open("file::memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := d.AutoMigrate(&db.User{}, &db.Setting{}, &db.PasswordReset{}); err != nil {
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
	code, browser := NewLoginCode("u1")
	if id, ok := RedeemLoginCode(code, browser); !ok || id != "u1" {
		t.Fatal("first redeem failed")
	}
	if _, ok := RedeemLoginCode(code, browser); ok {
		t.Fatal("code reused")
	}
	if _, ok := RedeemLoginCode("nope", browser); ok {
		t.Fatal("unknown code accepted")
	}
}

func TestOIDCManagedUser(t *testing.T) {
	setupDB(t)
	cfg := OIDCConfig{Issuer: "https://idp", ClientID: "c", ProviderName: "Keycloak", RequireVerifiedEmail: true}
	withConfig(t, cfg)
	u := addUser(t, "anna@example.test")
	addUser(t, "taken@example.test")
	login := func(email, name string, verified *bool) *db.User {
		t.Helper()
		if _, err := FindOrCreateOIDCUser(&OIDCClaims{Issuer: "https://idp", Subject: "sub-1", Email: email, Name: name, EmailVerified: verified}); err != nil {
			t.Fatal(err)
		}
		got, err := GetUserById(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	for _, c := range []struct {
		email, name         string
		verified            *bool
		wantEmail, wantName string
	}{
		{"anna@example.test", "Anna", &yes, "anna@example.test", "Anna"},
		{"New@example.test", "Anna B", &yes, "new@example.test", "Anna B"},
		{"unverified@example.test", "", &no, "new@example.test", "Anna B"},
		{"taken@example.test", "Anna C", &yes, "new@example.test", "Anna C"},
	} {
		got := login(c.email, c.name, c.verified)
		if got.Email != c.wantEmail || got.Name != c.wantName || got.ManagedBy != "Keycloak" {
			t.Errorf("%+v: got %s, %s, %q", c, got.Email, got.Name, got.ManagedBy)
		}
	}

	admin := db.ADMIN
	request := models.UpdateUserRequest{Name: "Anna C", Email: "new@example.test", Role: &admin}
	if err := UpdateUser(u.ID, request); err != nil {
		t.Errorf("role: %v", err)
	}
	for _, change := range []func(*models.UpdateUserRequest){
		func(r *models.UpdateUserRequest) { r.Name = "x" },
		func(r *models.UpdateUserRequest) { r.Email = "x@example.test" },
		func(r *models.UpdateUserRequest) { r.Password = "password1" },
	} {
		changed := request
		change(&changed)
		if err := UpdateUser(u.ID, changed); !errors.Is(err, ErrManagedUser) {
			t.Errorf("%+v: %v", changed, err)
		}
	}

	if err := UnlinkOIDCUser(u.ID); err != nil {
		t.Fatal(err)
	}
	request.Password = "password1"
	if err := UpdateUser(u.ID, request); err != nil {
		t.Errorf("after unlinking: %v", err)
	}

	// With OIDC off, linked users are local again.
	if login("new@example.test", "", &yes).ManagedBy == "" {
		t.Error("not linked again")
	}
	withConfig(t, OIDCConfig{})
	if got, _ := GetUserById(u.ID); got.ManagedBy != "" {
		t.Error("still managed without OIDC")
	}
}

func TestOIDCLinksAgainAfterIssuerChange(t *testing.T) {
	setupDB(t)
	u := addUser(t, "anna@example.test")
	for _, issuer := range []string{"https://old", "https://new"} {
		withConfig(t, OIDCConfig{Issuer: issuer, ClientID: "c", RequireVerifiedEmail: true})
		got, err := FindOrCreateOIDCUser(&OIDCClaims{Issuer: issuer, Subject: "sub " + issuer, Email: u.Email, EmailVerified: &yes})
		if err != nil || got.ID != u.ID {
			t.Errorf("%s: %v, %v", issuer, got, err)
		}
	}
}

func TestCreateUserWithoutPassword(t *testing.T) {
	setupDB(t)
	request := &models.RegisterRequest{Email: "anna@example.test"}
	withConfig(t, OIDCConfig{})
	if err := CreateUser(request, db.USER); !errors.Is(err, ErrPasswordRequired) {
		t.Errorf("without OIDC: %v", err)
	}
	withConfig(t, OIDCConfig{Issuer: "https://idp", ClientID: "c"})
	if err := CreateUser(request, db.USER); err != nil {
		t.Errorf("with OIDC: %v", err)
	}
}

func TestOIDCClaimAt(t *testing.T) {
	var claims map[string]any
	json.Unmarshal([]byte(`{
		"groups": ["a"], "role": "a", "https://example.test/roles": ["a"],
		"resource_access": {"my.app": {"roles": ["a"]}}
	}`), &claims)
	withConfig(t, OIDCConfig{AdminRole: "a"})
	for path, want := range map[string]db.Role{
		"groups":                       db.ADMIN,
		"role":                         db.ADMIN,
		"https://example.test/roles":   db.ADMIN,
		"resource_access.my.app.roles": db.ADMIN,
		"resource_access.other.roles":  db.USER,
		"groups.a":                     db.USER,
		"missing":                      db.USER,
	} {
		c := OIDCClaims{Roles: claimAt(claims, path)}
		if c.role() != want {
			t.Errorf("%s: %v", path, c.Roles)
		}
	}
}

func TestOIDCRole(t *testing.T) {
	setupDB(t)
	withConfig(t, OIDCConfig{Issuer: "https://idp", ClientID: "c", AutoRegister: true, AdminRole: "boss"})
	login := func(subject string, roles ...any) *db.User {
		t.Helper()
		u, err := FindOrCreateOIDCUser(&OIDCClaims{Issuer: "https://idp", Subject: subject, Email: subject + "@example.test", Roles: roles})
		if err != nil {
			t.Fatal(err)
		}
		u, err = GetUserById(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	for _, step := range []struct {
		subject string
		role    any
		want    db.Role
	}{
		{"anna", "boss", db.ADMIN},
		{"bob", "staff", db.USER},
		{"anna", "staff", db.ADMIN}, // the only admin
		{"bob", "boss", db.ADMIN},
		{"anna", "staff", db.USER},
	} {
		if u := login(step.subject, step.role); u.Role != step.want || !u.ManagedRole {
			t.Errorf("%+v: role %v, managed %v", step, u.Role, u.ManagedRole)
		}
	}

	anna, admin := login("anna"), db.ADMIN
	if err := UpdateUser(anna.ID, models.UpdateUserRequest{Name: anna.Name, Email: anna.Email, Role: &admin}); !errors.Is(err, ErrManagedUser) {
		t.Errorf("role changed in Hammond: %v", err)
	}

	// Without OIDC_ADMIN_ROLE the role is left alone.
	withConfig(t, OIDCConfig{Issuer: "https://idp", ClientID: "c"})
	if u := login("bob"); u.Role != db.ADMIN || u.ManagedRole {
		t.Errorf("role %v, managed %v", u.Role, u.ManagedRole)
	}
}

func TestLoginCodeNeedsItsBrowser(t *testing.T) {
	for _, browser := range []string{"", "other"} {
		code, own := NewLoginCode("u1")
		if _, ok := RedeemLoginCode(code, browser); ok {
			t.Errorf("accepted from the browser %q", browser)
		}
		if _, ok := RedeemLoginCode(code, own); ok {
			t.Error("still valid after a wrong attempt")
		}
	}
}
