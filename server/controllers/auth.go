package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"hammond/common"
	"hammond/db"
	"hammond/models"
	"hammond/service"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gin-gonic/gin"
)

func RegisterAnonController(router *gin.RouterGroup) {
	router.POST("/login", userLogin)
	router.POST("/auth/initialize", initializeSystem)
	router.POST("/auth/forgot", forgotPassword)
	router.POST("/auth/reset", resetPassword)

}
func RegisterAuthController(router *gin.RouterGroup) {

	router.POST("/refresh", refresh)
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
func initializeSystem(c *gin.Context) {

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
	user, err := service.GetUserByEmail(strings.ToLower(loginRequest.Email))

	if err != nil {
		c.JSON(http.StatusForbidden, common.NewError("login", errors.New("wrong email or password")))
		return
	}

	if user.CheckPassword(loginRequest.Password) != nil {
		c.JSON(http.StatusForbidden, common.NewError("login", errors.New("wrong email or password")))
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
	UpdateContextUserModel(c, user.ID)
	token, refreshToken := common.GenToken(user.ID, user.Role)
	response := models.LoginResponse{
		Name:         user.Name,
		Email:        user.Email,
		Token:        token,
		RefreshToken: refreshToken,
		Role:         user.RoleDetail().Key,
	}
	c.JSON(http.StatusOK, response)
}

func refresh(c *gin.Context) {
	type tokenReqBody struct {
		RefreshToken string `json:"refreshToken"`
	}
	tokenReq := tokenReqBody{}
	c.Bind(&tokenReq)

	token, err := jwt.Parse(tokenReq.RefreshToken, func(token *jwt.Token) (interface{}, error) {
		// Don't forget to validate the alg is what you expect:
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		// hmacSampleSecret is a []byte containing your secret, e.g. []byte("my_secret_key")
		return common.JWTSecret(), nil
	})
	if err != nil || token == nil {
		c.JSON(http.StatusUnauthorized, gin.H{})
		return
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		id, _ := claims["id"].(string)
		// Get the user record from database or
		// run through your business logic to verify if the user can log in
		user, err := service.GetUserById(id)
		if err == nil && !user.IsDisabled {

			token, refreshToken := common.GenToken(user.ID, user.Role)

			response := models.LoginResponse{
				Name:         user.Name,
				Email:        user.Email,
				Token:        token,
				RefreshToken: refreshToken,
				Role:         user.RoleDetail().Key,
			}
			c.JSON(http.StatusOK, response)
		} else {

			c.JSON(http.StatusUnauthorized, gin.H{})
		}
	} else {

		c.JSON(http.StatusUnauthorized, gin.H{})
	}
}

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

	if user.CheckPassword(request.OldPassword) != nil {
		c.JSON(http.StatusForbidden, common.NewError("changePassword", errors.New("incorrect old password")))
		return
	}

	user.SetPassword(request.NewPassword)
	success, _ := service.UpdatePassword(user.ID, request.NewPassword)
	c.JSON(http.StatusOK, success)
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

func enableTotp(c *gin.Context) {
	var request models.TotpCodeRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	user, ok := totpUser(c)
	if !ok {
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
