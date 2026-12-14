package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"hammond/db"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"gorm.io/gorm"
)

// OIDCConfig is read from the environment once at startup.
type OIDCConfig struct {
	Issuer               string
	ClientID             string
	ClientSecret         string
	RedirectURL          string // optional; derived from the request when empty
	ProviderName         string
	Scopes               []string
	AutoRegister         bool
	RequireVerifiedEmail bool
	PasswordLogin        bool
}

func (c OIDCConfig) Enabled() bool {
	return c.Issuer != "" && c.ClientID != ""
}

func envBool(name string, def bool) bool {
	v, err := strconv.ParseBool(strings.TrimSpace(os.Getenv(name)))
	if err != nil {
		return def
	}
	return v
}

func loadOIDCConfig() OIDCConfig {
	cfg := OIDCConfig{
		Issuer:               strings.TrimSpace(os.Getenv("OIDC_ISSUER")),
		ClientID:             strings.TrimSpace(os.Getenv("OIDC_CLIENT_ID")),
		ClientSecret:         os.Getenv("OIDC_CLIENT_SECRET"),
		RedirectURL:          strings.TrimSpace(os.Getenv("OIDC_REDIRECT_URL")),
		ProviderName:         strings.TrimSpace(os.Getenv("OIDC_PROVIDER_NAME")),
		AutoRegister:         envBool("OIDC_AUTO_REGISTER", false),
		RequireVerifiedEmail: envBool("OIDC_REQUIRE_VERIFIED_EMAIL", true),
		PasswordLogin:        true,
	}
	if cfg.ProviderName == "" {
		cfg.ProviderName = "SSO"
	}
	cfg.Scopes = []string{oidc.ScopeOpenID, "profile", "email"}
	if extra := strings.Fields(os.Getenv("OIDC_SCOPES")); len(extra) > 0 {
		cfg.Scopes = append([]string{oidc.ScopeOpenID}, extra...)
	}
	// Password login can only be turned off when OIDC is actually configured,
	// otherwise nobody could log in.
	if cfg.Enabled() {
		cfg.PasswordLogin = !envBool("OIDC_DISABLE_PASSWORD_LOGIN", false)
	}
	return cfg
}

var (
	oidcConfigOnce sync.Once
	oidcConfig     OIDCConfig

	oidcProviderMu sync.Mutex
	oidcProvider   *oidc.Provider
)

func GetOIDCConfig() OIDCConfig {
	oidcConfigOnce.Do(func() {
		oidcConfig = loadOIDCConfig()
		if oidcConfig.Enabled() {
			log.Printf("OIDC login enabled (issuer %s, password login %v)", oidcConfig.Issuer, oidcConfig.PasswordLogin)
		}
	})
	return oidcConfig
}

// provider runs discovery lazily and caches the result, so Hammond still
// starts when the identity provider is down.
func provider(ctx context.Context) (*oidc.Provider, error) {
	oidcProviderMu.Lock()
	defer oidcProviderMu.Unlock()
	if oidcProvider != nil {
		return oidcProvider, nil
	}
	p, err := oidc.NewProvider(ctx, GetOIDCConfig().Issuer)
	if err != nil {
		return nil, fmt.Errorf("OIDC discovery for %s failed: %w", GetOIDCConfig().Issuer, err)
	}
	oidcProvider = p
	return p, nil
}

func OAuth2Config(ctx context.Context, redirectURL string) (*oauth2.Config, error) {
	cfg := GetOIDCConfig()
	p, err := provider(ctx)
	if err != nil {
		return nil, err
	}
	return &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURL:  redirectURL,
		Endpoint:     p.Endpoint(),
		Scopes:       cfg.Scopes,
	}, nil
}

// OIDCClaims are the ID token claims Hammond uses.
type OIDCClaims struct {
	Issuer            string `json:"iss"`
	Subject           string `json:"sub"`
	Nonce             string `json:"nonce"`
	Email             string `json:"email"`
	EmailVerified     *bool  `json:"email_verified"`
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
}

// VerifyIDToken checks signature, issuer, audience, expiry and nonce.
func VerifyIDToken(ctx context.Context, rawIDToken, nonce string) (*OIDCClaims, error) {
	p, err := provider(ctx)
	if err != nil {
		return nil, err
	}
	idToken, err := p.Verifier(&oidc.Config{ClientID: GetOIDCConfig().ClientID}).Verify(ctx, rawIDToken)
	if err != nil {
		return nil, err
	}
	var claims OIDCClaims
	if err := idToken.Claims(&claims); err != nil {
		return nil, err
	}
	if nonce == "" || claims.Nonce != nonce {
		return nil, errors.New("nonce mismatch")
	}
	return &claims, nil
}

// Errors that map to the oidcError keys the UI understands.
var (
	ErrOIDCNotRegistered    = errors.New("not_registered")
	ErrOIDCDisabled         = errors.New("disabled")
	ErrOIDCEmailNotVerified = errors.New("email_not_verified")
)

// managedBy returns the provider name for users linked to the configured
// provider. They become local users again when OIDC is turned off.
func managedBy(user *db.User) string {
	cfg := GetOIDCConfig()
	if !cfg.Enabled() || user.OidcSubject == "" || user.OidcIssuer != cfg.Issuer {
		return ""
	}
	return cfg.ProviderName
}

func (c *OIDCClaims) emailTrusted() bool {
	return !GetOIDCConfig().RequireVerifiedEmail || (c.EmailVerified != nil && *c.EmailVerified)
}

// syncOIDCUser copies name and email from the provider.
func syncOIDCUser(user *db.User, claims *OIDCClaims) error {
	if claims.Name != "" {
		user.Name = claims.Name
	}
	if email := strings.ToLower(strings.TrimSpace(claims.Email)); email != "" && email != user.Email && claims.emailTrusted() {
		if _, err := db.FindOneUser(&db.User{Email: email}); err == nil {
			log.Printf("OIDC: user %s keeps the old email, the new one belongs to another user", user.ID)
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		} else {
			user.Email = email
		}
	}
	return db.DB.Model(user).Select("name", "email", "oidc_issuer", "oidc_subject").Updates(user).Error
}

// UnlinkOIDCUser makes the user local; the next login links it again by email.
func UnlinkOIDCUser(id string) error {
	if _, err := db.GetUserById(id); err != nil {
		return err
	}
	return db.DB.Model(&db.User{}).Where("id = ?", id).Updates(map[string]interface{}{"oidc_issuer": "", "oidc_subject": ""}).Error
}

// FindOrCreateOIDCUser maps verified claims to a Hammond user.
//
// A user already linked to this issuer+subject is returned. Otherwise the
// user with the same (verified) email is linked, unless it is already
// linked to a different identity of this issuer. Name and email follow the
// provider at each login. If nobody matches, a USER is created
// when OIDC_AUTO_REGISTER is on.
func FindOrCreateOIDCUser(claims *OIDCClaims) (*db.User, error) {
	cfg := GetOIDCConfig()
	if claims.Subject == "" {
		return nil, errors.New("ID token has no subject")
	}

	var user db.User
	err := db.DB.Where("oidc_issuer = ? AND oidc_subject = ?", claims.Issuer, claims.Subject).First(&user).Error
	if err == nil {
		if user.IsDisabled {
			return nil, ErrOIDCDisabled
		}
		return &user, syncOIDCUser(&user, claims)
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	email := strings.ToLower(strings.TrimSpace(claims.Email))
	if email == "" {
		return nil, ErrOIDCNotRegistered
	}
	if !claims.emailTrusted() {
		return nil, ErrOIDCEmailNotVerified
	}

	err = db.DB.Where("email = ?", email).First(&user).Error
	switch {
	case err == nil:
		if user.OidcSubject != "" && user.OidcIssuer == claims.Issuer {
			// Same email, different identity: do not take over the account.
			return nil, ErrOIDCNotRegistered
		}
		if user.IsDisabled {
			return nil, ErrOIDCDisabled
		}
		user.OidcIssuer, user.OidcSubject = claims.Issuer, claims.Subject
		return &user, syncOIDCUser(&user, claims)
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, err
	case !cfg.AutoRegister:
		return nil, ErrOIDCNotRegistered
	}

	setting := db.GetOrCreateSetting()
	name := claims.Name
	if name == "" {
		name = claims.PreferredUsername
	}
	if name == "" {
		name = email
	}
	user = db.User{
		Email:        email,
		Name:         name,
		Role:         db.USER,
		Currency:     setting.Currency,
		DistanceUnit: setting.DistanceUnit,
		DateFormat:   "MM/dd/yyyy",
		OidcIssuer:   claims.Issuer,
		OidcSubject:  claims.Subject,
	}
	// The account still needs a password hash; nobody knows this one.
	if err := user.SetPassword(RandomToken(32)); err != nil {
		return nil, err
	}
	if err := db.CreateUser(&user); err != nil {
		return nil, err
	}
	log.Printf("OIDC: created user %s", user.ID)
	return &user, nil
}

// RandomToken returns n random bytes, hex encoded.
func RandomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// One-time codes hand the login over from the callback to the SPA without
// putting Hammond tokens in a URL.
type loginCode struct {
	userID  string
	expires time.Time
}

var (
	loginCodesMu sync.Mutex
	loginCodes   = map[string]loginCode{}
)

const loginCodeTTL = time.Minute

func NewLoginCode(userID string) string {
	code := RandomToken(32)
	now := time.Now()
	loginCodesMu.Lock()
	defer loginCodesMu.Unlock()
	for k, v := range loginCodes {
		if now.After(v.expires) {
			delete(loginCodes, k)
		}
	}
	loginCodes[code] = loginCode{userID: userID, expires: now.Add(loginCodeTTL)}
	return code
}

// RedeemLoginCode returns the user ID for a code and invalidates it.
func RedeemLoginCode(code string) (string, bool) {
	loginCodesMu.Lock()
	defer loginCodesMu.Unlock()
	lc, ok := loginCodes[code]
	if !ok {
		return "", false
	}
	delete(loginCodes, code)
	if time.Now().After(lc.expires) {
		return "", false
	}
	return lc.userID, true
}
