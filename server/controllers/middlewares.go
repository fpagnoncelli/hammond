package controllers

import (
	"net/http"
	"strings"

	"hammond/common"
	"hammond/service"

	"github.com/gin-gonic/gin"
)

// Strips 'BEARER ' prefix from token string
func stripBearerPrefixFromTokenString(tok string) (string, error) {
	// Should be a bearer token
	if len(tok) > 7 && strings.ToUpper(tok[0:7]) == "BEARER " {
		return tok[7:], nil
	}
	return tok, nil
}

// requestToken looks in the Authorization header, then in the access_token query
// parameter. Never in the body, which would be read before knowing who sends it.
func requestToken(c *gin.Context) string {
	if token, _ := stripBearerPrefixFromTokenString(c.GetHeader("Authorization")); token != "" {
		return token
	}
	return c.Query("access_token")
}

const (
	maxBody   = 2 << 20 // photos of vehicles are data URLs of up to 400 KB
	maxImport = 5 << 20
	maxUpload = 100 << 20
)

// LimitBody refuses requests larger than their route needs. Only admins can
// upload a backup, which can be of any size.
func LimitBody(c *gin.Context) {
	limit := int64(maxBody)
	switch path := c.FullPath(); {
	case path == "/api/backups/upload":
		return
	case path == "/api/upload", path == "/api/quickEntries", path == "/api/vehicles/:id/attachments":
		limit = maxUpload
	case strings.HasPrefix(path, "/api/import/"):
		limit = maxImport
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
}

// AuthMiddleware lets through the requests of a logged in user or of an API key.
func AuthMiddleware(c *gin.Context) {
	token := requestToken(c)
	if key, _ := stripBearerPrefixFromTokenString(c.GetHeader("Authorization")); strings.HasPrefix(key, service.ApiKeyPrefix) {
		authenticateApiKey(c, key)
		return
	}
	user, err := common.TokenUser(token, common.AccessToken)
	if err != nil {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	c.Set("userId", user.ID)
	c.Set("userModel", *user)
}
