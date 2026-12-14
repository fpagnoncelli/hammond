package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hammond/db"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
)

type claims map[string]any

// startProvider runs a provider with these claims; without info it has no
// userinfo endpoint. It returns the claims Hammond reads after a login.
func startProvider(t *testing.T, issuerPath string, cfg OIDCConfig, idToken, info claims) (*OIDCClaims, error) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	issuer := server.URL + issuerPath
	answer := func(path string, body any) {
		mux.HandleFunc(path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(body)
		})
	}
	discovery := claims{"issuer": issuer, "authorization_endpoint": issuer, "token_endpoint": issuer, "jwks_uri": server.URL + "/keys"}
	if info != nil {
		discovery["userinfo_endpoint"] = server.URL + "/userinfo"
		if info["broken"] == nil {
			info["sub"] = "s"
			answer("/userinfo", info)
		}
	}
	base := issuerPath
	if base == "/" {
		base = ""
	}
	answer(base+"/.well-known/openid-configuration", discovery)
	answer("/keys", claims{"keys": []any{claims{
		"kty": "RSA", "alg": "RS256", "use": "sig",
		"n": base64.RawURLEncoding.EncodeToString(key.N.Bytes()), "e": "AQAB",
	}}})

	cfg.Issuer, cfg.ClientID = issuer, "hammond"
	withConfig(t, cfg)
	oidcProvider = nil
	t.Cleanup(func() { oidcProvider = nil })

	all := jwt.MapClaims{"iss": issuer, "aud": "hammond", "sub": "s", "nonce": "n", "exp": time.Now().Add(time.Minute).Unix()}
	for name, value := range idToken {
		all[name] = value
	}
	raw, err := jwt.NewWithClaims(jwt.SigningMethodRS256, all).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	got, err := VerifyIDToken(context.Background(), raw, "n")
	if err != nil {
		t.Fatal(err)
	}
	return got, got.AddUserInfo(context.Background(), &oauth2.Token{AccessToken: "a"})
}

func TestOIDCProviders(t *testing.T) {
	strict := OIDCConfig{RequireVerifiedEmail: true, RoleClaim: "groups", AdminRole: "admins"}
	email, groups := "anna@example.test", []string{"users", "admins"}
	for name, c := range map[string]struct {
		issuer        string
		cfg           OIDCConfig
		idToken, info claims
		trusted       bool
		role          db.Role
	}{
		"everything in the ID token":       {"", strict, claims{"email": email, "email_verified": true, "groups": groups}, nil, true, db.ADMIN},
		"only the subject in the ID token": {"", strict, claims{}, claims{"email": email, "email_verified": true, "groups": groups}, true, db.ADMIN},
		"verified only in userinfo":        {"", strict, claims{"email": email, "groups": groups}, claims{"email": email, "email_verified": true}, true, db.ADMIN},
		"verified as a string":             {"", strict, claims{"email": email, "email_verified": "true", "groups": groups}, nil, true, db.ADMIN},
		"not verified, as a string":        {"", strict, claims{"email": email, "email_verified": "false", "groups": groups}, nil, false, db.ADMIN},
		"another email in userinfo":        {"", strict, claims{"email": email, "groups": groups}, claims{"email": "x@example.test", "email_verified": true}, false, db.ADMIN},
		"never says if it is verified":     {"", OIDCConfig{}, claims{"email": email}, nil, true, db.USER},
		"issuer with a final slash":        {"/", strict, claims{"email": email, "email_verified": true}, nil, true, db.USER},
		"issuer with a path":               {"/application/o/hammond", strict, claims{"email": email, "email_verified": true}, nil, true, db.USER},
		"broken userinfo, not needed":      {"", OIDCConfig{RequireVerifiedEmail: true}, claims{"email": email}, claims{"broken": true}, false, db.USER},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := startProvider(t, c.issuer, c.cfg, c.idToken, c.info)
			if err != nil {
				t.Fatal(err)
			}
			if got.Email != email || got.emailTrusted() != c.trusted {
				t.Errorf("email %q, trusted %v", got.Email, got.emailTrusted())
			}
			if c.cfg.AdminRole != "" && got.role() != c.role {
				t.Errorf("role %v from %v", got.role(), got.Roles)
			}
		})
	}

	if _, err := startProvider(t, "", strict, claims{"email": email, "email_verified": true}, claims{"broken": true}); err == nil {
		t.Error("the role is unknown: the login should fail")
	}
}
