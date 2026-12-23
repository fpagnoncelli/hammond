package service

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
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
	RoleClaim            string // a path such as "realm_access.roles"
	AdminRole            string // empty: roles are managed in Hammond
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
		RoleClaim:            strings.TrimSpace(os.Getenv("OIDC_ROLE_CLAIM")),
		AdminRole:            strings.TrimSpace(os.Getenv("OIDC_ADMIN_ROLE")),
	}
	if cfg.RoleClaim == "" {
		cfg.RoleClaim = "groups"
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
	EmailVerified     *bool  `json:"-"` // some providers send "true" as a string
	Name              string `json:"name"`
	PreferredUsername string `json:"preferred_username"`
	Roles             any    `json:"-"` // value of OIDC_ROLE_CLAIM
}

// parseClaims reads the claims of an ID token or of the userinfo endpoint.
func parseClaims(source interface{ Claims(v any) error }) (*OIDCClaims, error) {
	var claims OIDCClaims
	var all map[string]any
	if err := errors.Join(source.Claims(&claims), source.Claims(&all)); err != nil {
		return nil, err
	}
	if verified, err := strconv.ParseBool(fmt.Sprint(all["email_verified"])); err == nil {
		claims.EmailVerified = &verified
	}
	claims.Roles = claimAt(all, GetOIDCConfig().RoleClaim)
	return &claims, nil
}

// claimAt follows a dotted path; names may contain dots themselves.
func claimAt(claims map[string]any, path string) any {
	if value, ok := claims[path]; ok {
		return value
	}
	for i, char := range path {
		if inner, ok := claims[path[:i]].(map[string]any); ok && char == '.' {
			if value := claimAt(inner, path[i+1:]); value != nil {
				return value
			}
		}
	}
	return nil
}

func (c *OIDCClaims) role() db.Role {
	roles, ok := c.Roles.([]any)
	if !ok {
		roles = []any{c.Roles}
	}
	if slices.Contains(roles, any(GetOIDCConfig().AdminRole)) {
		return db.ADMIN
	}
	return db.USER
}

// AddUserInfo completes the claims of providers that keep the ID token small.
func (c *OIDCClaims) AddUserInfo(ctx context.Context, token *oauth2.Token) error {
	p, err := provider(ctx)
	if err != nil {
		return err
	}
	cfg := GetOIDCConfig()
	needRoles := cfg.AdminRole != "" && c.Roles == nil
	needEmail := c.Email == "" || (cfg.RequireVerifiedEmail && c.EmailVerified == nil)
	if p.UserInfoEndpoint() == "" || (!needRoles && !needEmail) {
		return nil
	}
	info, err := p.UserInfo(ctx, oauth2.StaticTokenSource(token))
	if err != nil {
		if needRoles {
			return err // do not take the admin role away because of a failed request
		}
		log.Printf("OIDC: userinfo not available: %v", err)
		return nil
	}
	if info.Subject != c.Subject {
		return errors.New("userinfo belongs to another subject")
	}
	extra, err := parseClaims(info)
	if err != nil {
		return err
	}
	if c.Email == "" || (c.EmailVerified == nil && strings.EqualFold(c.Email, extra.Email)) {
		c.Email, c.EmailVerified = extra.Email, extra.EmailVerified
	}
	if c.Name == "" {
		c.Name = extra.Name
	}
	if c.PreferredUsername == "" {
		c.PreferredUsername = extra.PreferredUsername
	}
	if c.Roles == nil {
		c.Roles = extra.Roles
	}
	return nil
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
	claims, err := parseClaims(idToken)
	if err != nil {
		return nil, err
	}
	if nonce == "" || claims.Nonce != nonce {
		return nil, errors.New("nonce mismatch")
	}
	return claims, nil
}

// Errors that map to the oidcError keys the UI understands.
var (
	ErrOIDCNotRegistered    = errors.New("not_registered")
	ErrOIDCDisabled         = errors.New("disabled")
	ErrOIDCEmailNotVerified = errors.New("email_not_verified")
)

// setManaged marks users linked to the configured provider. They become
// local users again when OIDC is turned off.
func setManaged(user *db.User) {
	cfg := GetOIDCConfig()
	if cfg.Enabled() && user.OidcSubject != "" && user.OidcIssuer == cfg.Issuer {
		user.ManagedBy = cfg.ProviderName
		user.ManagedRole = cfg.AdminRole != ""
	}
}

func (c *OIDCClaims) emailTrusted() bool {
	return !GetOIDCConfig().RequireVerifiedEmail || (c.EmailVerified != nil && *c.EmailVerified)
}

// syncOIDCUser copies name, email and, with OIDC_ADMIN_ROLE, role from the provider.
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
	if GetOIDCConfig().AdminRole != "" && user.Role != claims.role() {
		admins, err := db.CountOtherAdmins(user.ID)
		if err != nil {
			return err
		}
		if user.Role == db.ADMIN && admins == 0 {
			log.Printf("OIDC: user %s has no admin role at the provider, but stays admin: there is no other", user.ID)
		} else {
			user.Role = claims.role()
		}
	}
	return db.DB.Model(user).Select("name", "email", "role", "oidc_issuer", "oidc_subject").Updates(user).Error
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
// linked to a different identity of this issuer. Name, email and role follow the
// provider at each login. If nobody matches, a user is created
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
		OidcIssuer:   claims.Issuer,
		OidcSubject:  claims.Subject,
	}
	if cfg.AdminRole != "" {
		user.Role = claims.role()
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
	browser string // the secret in the cookie of the browser that logged in
	expires time.Time
}

var (
	loginCodesMu sync.Mutex
	loginCodes   = map[string]loginCode{}
)

const LoginCodeTTL = time.Minute

func NewLoginCode(userID string) (code, browser string) {
	code, browser = RandomToken(32), RandomToken(16)
	now := time.Now()
	loginCodesMu.Lock()
	defer loginCodesMu.Unlock()
	for k, v := range loginCodes {
		if now.After(v.expires) {
			delete(loginCodes, k)
		}
	}
	loginCodes[code] = loginCode{userID: userID, browser: browser, expires: now.Add(LoginCodeTTL)}
	return code, browser
}

// RedeemLoginCode returns the user ID for a code and invalidates it.
func RedeemLoginCode(code, browser string) (string, bool) {
	loginCodesMu.Lock()
	defer loginCodesMu.Unlock()
	lc, ok := loginCodes[code]
	if !ok {
		return "", false
	}
	delete(loginCodes, code)
	if time.Now().After(lc.expires) || subtle.ConstantTimeCompare([]byte(lc.browser), []byte(browser)) != 1 {
		return "", false
	}
	return lc.userID, true
}
