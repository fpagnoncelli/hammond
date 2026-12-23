package controllers

import (
	_ "embed"
	"errors"
	"net/http"
	"strings"

	"hammond/common"
	"hammond/db"
	"hammond/models"
	"hammond/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// What an API key may call. Users, backups, settings, deleting vehicles and
// the account itself stay with the login.
var apiKeyReads = map[string]bool{
	"/api/me":                           true,
	"/api/me/vehicles":                  true,
	"/api/me/stats":                     true,
	"/api/me/reminders":                 true,
	"/api/me/quickEntries":              true,
	"/api/vehicles/:id":                 true,
	"/api/vehicles/:id/stats":           true,
	"/api/vehicles/:id/mileage":         true,
	"/api/vehicles/:id/fuelSubTypes":    true,
	"/api/vehicles/:id/fillups":         true,
	"/api/vehicles/:id/fillups/:subId":  true,
	"/api/vehicles/:id/expenses":        true,
	"/api/vehicles/:id/expenses/:subId": true,
	"/api/vehicles/:id/reminders":       true,
	"/api/vehicles/:id/odoReadings":     true,
	"/api/vehicles/:id/attachments":     true,
	"/api/attachments/:id/file":         true,
	"/api/quickEntries/:id":             true,
}

var apiKeyWrites = map[string]bool{
	"POST /api/vehicles/:id/fillups":               true,
	"PUT /api/vehicles/:id/fillups/:subId":         true,
	"DELETE /api/vehicles/:id/fillups/:subId":      true,
	"POST /api/vehicles/:id/expenses":              true,
	"PUT /api/vehicles/:id/expenses/:subId":        true,
	"DELETE /api/vehicles/:id/expenses/:subId":     true,
	"POST /api/vehicles/:id/reminders":             true,
	"PUT /api/vehicles/:id/reminders/:subId":       true,
	"POST /api/vehicles/:id/reminders/:subId/done": true,
	"DELETE /api/vehicles/:id/reminders/:subId":    true,
	"POST /api/quickEntries":                       true,
	"POST /api/vehicles/:id/odoReadings":           true,
	"DELETE /api/vehicles/:id/odoReadings/:subId":  true,
}

func apiKeyAllows(method, route string, canWrite bool) bool {
	if method == http.MethodGet || method == http.MethodHead {
		return apiKeyReads[route]
	}
	return canWrite && apiKeyWrites[method+" "+route]
}

// authenticateApiKey handles a request made with an API key instead of a login.
func authenticateApiKey(c *gin.Context, key string) {
	apiKey, user, err := service.UseApiKey(key)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	if !apiKeyAllows(c.Request.Method, c.FullPath(), apiKey.CanWrite) {
		c.AbortWithStatusJSON(http.StatusForbidden, common.NewError("apiKey", errors.New("not allowed with this API key")))
		return
	}
	c.Set("userId", user.ID)
	c.Set("userModel", *user)
}

//go:embed openapi.yaml
var openAPI []byte

func RegisterCalendarController(router *gin.RouterGroup) {
	router.GET("/calendar/:key", getCalendar)
	router.GET("/openapi.yaml", func(c *gin.Context) { c.Data(http.StatusOK, "application/yaml", openAPI) })
}

func RegisterApiKeyController(router *gin.RouterGroup) {
	router.GET("/me/apikeys", getApiKeys)
	router.POST("/me/apikeys", createApiKey)
	router.DELETE("/me/apikeys/:id", deleteApiKey)
}

// getCalendar takes a token in the address: calendar apps cannot send headers.
func getCalendar(c *gin.Context) {
	apiKey, err := service.UseCalendarToken(strings.TrimSuffix(c.Param("key"), ".ics"))
	if err != nil {
		abortNotFound(c, "calendar")
		return
	}
	calendar, err := service.Calendar(apiKey.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("calendar", err))
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/calendar; charset=utf-8", []byte(calendar))
}

func getApiKeys(c *gin.Context) {
	keys, err := db.GetApiKeys(currentUserID(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("apiKeys", err))
		return
	}
	c.JSON(http.StatusOK, keys)
}

func createApiKey(c *gin.Context) {
	var request models.CreateApiKeyRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusUnprocessableEntity, common.NewValidatorError(err))
		return
	}
	key, apiKey, err := service.CreateApiKey(currentUserID(c), strings.TrimSpace(request.Name), request.CanWrite)
	if err != nil {
		c.JSON(http.StatusInternalServerError, common.NewError("apiKeys", err))
		return
	}
	c.JSON(http.StatusCreated, gin.H{"key": key, "apiKey": apiKey, "calendar": service.CalendarToken(apiKey)})
}

func deleteApiKey(c *gin.Context) {
	err := db.DeleteApiKey(currentUserID(c), c.Param("id"))
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		abortNotFound(c, "apiKey")
	case err != nil:
		c.JSON(http.StatusInternalServerError, common.NewError("apiKeys", err))
	default:
		c.JSON(http.StatusOK, gin.H{})
	}
}
