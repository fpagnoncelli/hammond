package controllers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"hammond/common"
	"hammond/db"
	"hammond/models"
	"hammond/service"

	"github.com/gin-contrib/location"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

const (
	oidcCookieName = "hammond_oidc"
	oidcCookiePath = "/api/auth/oidc"
	oidcCookieAge  = 600 // seconds to complete the login at the provider
	// Ties the one-time code of a login to the browser that made it.
	oidcCodeCookieName = "hammond_oidc_code"
)

func RegisterOIDCController(router *gin.RouterGroup) {
	router.GET("/auth/oidc/config", oidcConfig)
	router.GET("/auth/oidc/login", oidcLogin)
	router.GET("/auth/oidc/callback", oidcCallback)
	router.POST("/auth/oidc/exchange", oidcExchange)
}

func oidcConfig(c *gin.Context) {
	cfg := service.GetOIDCConfig()
	c.JSON(http.StatusOK, gin.H{
		"enabled":       cfg.Enabled(),
		"providerName":  cfg.ProviderName,
		"passwordLogin": cfg.PasswordLogin,
		"passwordReset": service.PasswordResetAvailable(),
	})
}

func oidcRedirectURL(c *gin.Context) string {
	if u := service.GetOIDCConfig().RedirectURL; u != "" {
		return u
	}
	// gin-contrib/location honours X-Forwarded-Proto / X-Forwarded-Host.
	base := location.Get(c)
	return base.Scheme + "://" + base.Host + oidcCookiePath + "/callback"
}

// The login state (state, nonce, PKCE verifier, redirect URL) travels in a
// short-lived HttpOnly cookie, signed so it cannot be forged.
type oidcState struct {
	State, Nonce, Verifier, RedirectURL string
}

func signOIDCState(s oidcState) string {
	parts := []string{s.State, s.Nonce, s.Verifier, base64.RawURLEncoding.EncodeToString([]byte(s.RedirectURL))}
	payload := strings.Join(parts, ".")
	mac := hmac.New(sha256.New, common.JWTSecret())
	mac.Write([]byte("oidc-state:" + payload))
	return payload + "." + hex.EncodeToString(mac.Sum(nil))
}

func parseOIDCState(v string) (oidcState, error) {
	parts := strings.Split(v, ".")
	if len(parts) != 5 {
		return oidcState{}, errors.New("malformed state cookie")
	}
	payload := strings.Join(parts[:4], ".")
	mac := hmac.New(sha256.New, common.JWTSecret())
	mac.Write([]byte("oidc-state:" + payload))
	sig, err := hex.DecodeString(parts[4])
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		return oidcState{}, errors.New("bad state cookie signature")
	}
	redirect, err := base64.RawURLEncoding.DecodeString(parts[3])
	if err != nil {
		return oidcState{}, err
	}
	return oidcState{State: parts[0], Nonce: parts[1], Verifier: parts[2], RedirectURL: string(redirect)}, nil
}

func setOIDCCookie(c *gin.Context, name, value string, maxAge int) {
	secure := location.Get(c).Scheme == "https"
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     oidcCookiePath,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		// Lax: the cookie must come back on the top-level redirect from the provider.
		SameSite: http.SameSiteLaxMode,
	})
}

func oidcFail(c *gin.Context, key string, err error) {
	if err != nil {
		log.Printf("OIDC login failed (%s): %v", key, err)
	}
	c.Redirect(http.StatusFound, "/login?oidcError="+url.QueryEscape(key))
}

func oidcLogin(c *gin.Context) {
	if !service.GetOIDCConfig().Enabled() {
		c.JSON(http.StatusNotFound, gin.H{})
		return
	}
	redirectURL := oidcRedirectURL(c)
	conf, err := service.OAuth2Config(c.Request.Context(), redirectURL)
	if err != nil {
		oidcFail(c, "failed", err)
		return
	}
	st := oidcState{
		State:       service.RandomToken(16),
		Nonce:       service.RandomToken(16),
		Verifier:    oauth2.GenerateVerifier(),
		RedirectURL: redirectURL,
	}
	setOIDCCookie(c, oidcCookieName, signOIDCState(st), oidcCookieAge)
	authURL := conf.AuthCodeURL(st.State,
		oauth2.S256ChallengeOption(st.Verifier),
		oauth2.SetAuthURLParam("nonce", st.Nonce),
	)
	c.Redirect(http.StatusFound, authURL)
}

func oidcCallback(c *gin.Context) {
	if !service.GetOIDCConfig().Enabled() {
		c.JSON(http.StatusNotFound, gin.H{})
		return
	}
	cookie, err := c.Cookie(oidcCookieName)
	setOIDCCookie(c, oidcCookieName, "", -1) // single use
	if err != nil {
		oidcFail(c, "invalid_state", err)
		return
	}
	st, err := parseOIDCState(cookie)
	if err != nil || st.State == "" || !hmac.Equal([]byte(st.State), []byte(c.Query("state"))) {
		oidcFail(c, "invalid_state", err)
		return
	}
	if e := c.Query("error"); e != "" {
		oidcFail(c, "failed", errors.New(e+": "+c.Query("error_description")))
		return
	}
	code := c.Query("code")
	if code == "" {
		oidcFail(c, "failed", errors.New("no code in callback"))
		return
	}

	ctx := c.Request.Context()
	conf, err := service.OAuth2Config(ctx, st.RedirectURL)
	if err != nil {
		oidcFail(c, "failed", err)
		return
	}
	tok, err := conf.Exchange(ctx, code, oauth2.VerifierOption(st.Verifier))
	if err != nil {
		oidcFail(c, "failed", err)
		return
	}
	rawIDToken, ok := tok.Extra("id_token").(string)
	if !ok {
		oidcFail(c, "failed", errors.New("no id_token in token response"))
		return
	}
	claims, err := service.VerifyIDToken(ctx, rawIDToken, st.Nonce)
	if err != nil {
		oidcFail(c, "failed", err)
		return
	}

	if err := claims.AddUserInfo(ctx, tok); err != nil {
		oidcFail(c, "failed", err)
		return
	}

	user, err := service.FindOrCreateOIDCUser(claims)
	switch {
	case errors.Is(err, service.ErrOIDCNotRegistered):
		oidcFail(c, "not_registered", errors.New("no user for "+claims.Email))
		return
	case errors.Is(err, service.ErrOIDCDisabled):
		oidcFail(c, "disabled", nil)
		return
	case errors.Is(err, service.ErrOIDCEmailNotVerified):
		oidcFail(c, "email_not_verified", nil)
		return
	case err != nil:
		oidcFail(c, "failed", err)
		return
	}

	loginCode, browser := service.NewLoginCode(user.ID)
	setOIDCCookie(c, oidcCodeCookieName, browser, int(service.LoginCodeTTL.Seconds()))
	c.Redirect(http.StatusFound, "/login/oidc?code="+url.QueryEscape(loginCode))
}

func oidcExchange(c *gin.Context) {
	var req struct {
		Code string `json:"code" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	browser, _ := c.Cookie(oidcCodeCookieName)
	setOIDCCookie(c, oidcCodeCookieName, "", -1)
	userID, ok := service.RedeemLoginCode(req.Code, browser)
	if !ok {
		c.JSON(http.StatusUnauthorized, common.NewError("oidc", errors.New("invalid or expired login code")))
		return
	}
	user, err := service.GetUserById(userID)
	if err != nil || user.IsDisabled {
		c.JSON(http.StatusUnauthorized, common.NewError("oidc", errors.New("user not available")))
		return
	}
	c.JSON(http.StatusOK, loginResponse(user))
}

func loginResponse(user *db.User) models.LoginResponse {
	token, refreshToken := common.GenToken(user)
	return models.LoginResponse{
		Name:         user.Name,
		Email:        user.Email,
		Token:        token,
		RefreshToken: refreshToken,
		Role:         user.RoleDetail().Key,
	}
}

// forgotPassword always answers the same, so it cannot tell which addresses exist.
func forgotPassword(c *gin.Context) {
	var request models.ForgotPasswordRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	go service.RequestPasswordReset(request.Email)
	c.JSON(http.StatusOK, gin.H{})
}

func resetPassword(c *gin.Context) {
	var request models.ResetPasswordRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	if err := service.ResetPassword(request.Token, request.Password); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("reset", err))
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}
