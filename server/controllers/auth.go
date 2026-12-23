package controllers

import (
	"errors"
	"net/http"
	"strings"
	"sync"

	"hammond/common"
	"hammond/db"
	"hammond/models"
	"hammond/service"

	"github.com/gin-gonic/gin"
)

func RegisterAnonController(router *gin.RouterGroup) {
	router.POST("/login", userLogin)
	router.POST("/refresh", refresh)
	router.POST("/auth/initialize", initializeSystem)
	router.POST("/auth/forgot", forgotPassword)
	router.POST("/auth/reset", resetPassword)

}
func RegisterAuthController(router *gin.RouterGroup) {

	router.GET("/me", me)
	router.POST("/register", ShouldBeAdmin(), userRegister)
	router.POST("/changePassword", changePassword)
	router.POST("/me/totp/setup", startTotp)
	router.POST("/me/totp/enable", enableTotp)
	router.POST("/me/totp/disable", disableTotp)

}

func me(c *gin.Context) {
	user, err := service.GetUserById(c.MustGet("userId").(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{})
		return
	}
	c.JSON(http.StatusOK, user)
}

func userRegister(c *gin.Context) {
	var registerRequest models.RegisterRequest
	if err := c.ShouldBind(&registerRequest); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}

	if err := service.CreateUser(&registerRequest, *registerRequest.Role); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("database", err))
		return
	}

	c.JSON(http.StatusCreated, gin.H{"success": true})
}
// Only one caller may become the initial admin: a mutex keeps the
// check-then-create below atomic even when two requests race an empty
// database, which a bare read-then-write could not prevent.
var initializeMu sync.Mutex

func initializeSystem(c *gin.Context) {
	initializeMu.Lock()
	defer initializeMu.Unlock()

	canInitialize, err := service.CanInitializeSystem()
	if !canInitialize {
		c.JSON(http.StatusForbidden, common.NewError("initializeSystem", err))
		return
	}

	var registerRequest models.RegisterRequest
	if err := c.ShouldBind(&registerRequest); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	service.UpdateSettings(registerRequest.Currency, *registerRequest.DistanceUnit)

	if err := service.CreateUser(&registerRequest, db.ADMIN); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("initializeSystem", err))
		return
	}

	service.UpdateSettings(registerRequest.Currency, *registerRequest.DistanceUnit)

	c.JSON(http.StatusCreated, gin.H{"success": true})
}

func userLogin(c *gin.Context) {
	var loginRequest models.LoginRequest
	if err := c.ShouldBind(&loginRequest); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	if !service.GetOIDCConfig().PasswordLogin {
		c.JSON(http.StatusForbidden, common.NewError("login", errors.New("password login is disabled")))
		return
	}
	user, err := service.CheckPassword(loginRequest.Email, loginRequest.Password)
	if err != nil {
		wrongPassword(c, err)
		return
	}

	if user.IsDisabled {
		c.JSON(http.StatusForbidden, common.NewError("login", errors.New("this user is disabled")))
		return
	}
	if user.ManagedBy != "" {
		c.JSON(http.StatusForbidden, common.NewError("login", errors.New("this user logs in with single sign-on")))
		return
	}
	if user.TotpEnabled {
		if loginRequest.Code == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"totpRequired": true})
			return
		}
		if err := service.CheckTotp(user, loginRequest.Code); err != nil {
			c.JSON(http.StatusForbidden, common.NewError("login", err))
			return
		}
	}
	c.JSON(http.StatusOK, loginResponse(user))
}

func wrongPassword(c *gin.Context, err error) {
	status := http.StatusForbidden
	if errors.Is(err, service.ErrTooManyAttempts) {
		status = http.StatusTooManyRequests
	}
	c.JSON(status, common.NewError("login", err))
}

// confirmPassword checks the password of a user who is already logged in.
func confirmPassword(c *gin.Context, user *db.User, password string) bool {
	_, err := service.CheckPassword(user.Email, password)
	if errors.Is(err, service.ErrWrongPassword) {
		err = errors.New("incorrect old password")
	}
	if err != nil {
		wrongPassword(c, err)
	}
	return err == nil
}

// refresh renews a session with the refresh token alone: the other one may have
// expired in the meantime.
func refresh(c *gin.Context) {
	var request struct {
		RefreshToken string `json:"refreshToken"`
	}
	_ = c.ShouldBindJSON(&request)
	user, err := common.TokenUser(request.RefreshToken, common.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}
	c.JSON(http.StatusOK, loginResponse(user))
}

// changePassword closes the other sessions of the user, and returns new tokens for this one.
func changePassword(c *gin.Context) {
	var request models.ChangePasswordRequest
	if err := c.ShouldBind(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	user, err := service.GetUserById(c.GetString("userId"))

	if err != nil {
		c.JSON(http.StatusForbidden, common.NewError("changePassword", errors.New("wrong email or password")))
		return
	}

	if user.ManagedBy != "" {
		c.JSON(http.StatusForbidden, common.NewError("changePassword", service.ErrManagedUser))
		return
	}

	if !confirmPassword(c, user, request.OldPassword) {
		return
	}

	if err := service.UpdatePassword(user, request.NewPassword); err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("changePassword", err))
		return
	}
	c.JSON(http.StatusOK, loginResponse(user))
}

func totpUser(c *gin.Context) (*db.User, bool) {
	user, err := service.GetUserById(currentUserID(c))
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("totp", err))
		return nil, false
	}
	if user.ManagedBy != "" {
		c.JSON(http.StatusForbidden, common.NewError("totp", errors.New("two-step login is managed by single sign-on")))
		return nil, false
	}
	return user, true
}

func startTotp(c *gin.Context) {
	user, ok := totpUser(c)
	if !ok {
		return
	}
	secret, uri, err := service.StartTotp(user)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("totp", err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"secret": secret, "uri": uri})
}

// enableTotp needs the password, so whoever finds an open session cannot lock the user out.
func enableTotp(c *gin.Context) {
	var request models.EnableTotpRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	user, ok := totpUser(c)
	if !ok {
		return
	}
	if !confirmPassword(c, user, request.Password) {
		return
	}
	codes, err := service.EnableTotp(user, strings.TrimSpace(request.Code))
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewError("totp", err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"recoveryCodes": codes})
}

// disableTotp needs a valid code, so a stolen session cannot turn it off.
func disableTotp(c *gin.Context) {
	var request models.TotpCodeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	user, ok := totpUser(c)
	if !ok {
		return
	}
	if !user.TotpEnabled {
		c.JSON(http.StatusOK, gin.H{})
		return
	}
	if err := service.CheckTotp(user, request.Code); err != nil {
		c.JSON(http.StatusForbidden, common.NewError("totp", err))
		return
	}
	if err := service.DisableTotp(user.ID); err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("totp", err))
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}
