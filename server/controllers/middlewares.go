package controllers

import (
	"fmt"
	"net/http"
	"strings"

	"hammond/common"
	"hammond/db"
	"hammond/service"

	"github.com/golang-jwt/jwt/v5"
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

// A helper to write user_id and user_model to the context
func UpdateContextUserModel(c *gin.Context, my_user_id string) {
	var myUserModel db.User
	if my_user_id != "" {

		db.DB.First(&myUserModel, map[string]string{
			"ID": my_user_id,
		})
	}
	c.Set("userId", my_user_id)
	c.Set("userModel", myUserModel)
}

// You can custom middlewares yourself as the doc: https://github.com/gin-gonic/gin#custom-middleware
//  r.Use(AuthMiddleware(true))
func AuthMiddleware(auto401 bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		UpdateContextUserModel(c, "")
		raw := requestToken(c)
		if key, _ := stripBearerPrefixFromTokenString(c.GetHeader("Authorization")); strings.HasPrefix(key, service.ApiKeyPrefix) {
			authenticateApiKey(c, key)
			return
		}
		token, err := jwt.Parse(raw, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return common.JWTSecret(), nil
		})
		if err != nil {
			if auto401 {
				c.AbortWithStatus(http.StatusUnauthorized)
			}
			return
		}
		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			my_user_id, _ := claims["id"].(string)
			UpdateContextUserModel(c, my_user_id)
			// A token outlives the account it was issued for: deleted and
			// disabled users must not keep their access until it expires.
			user := c.MustGet("userModel").(db.User)
			if auto401 && (user.ID == "" || user.IsDisabled) {
				c.AbortWithStatus(http.StatusUnauthorized)
			}
		}
	}
}
