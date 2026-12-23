// Common tools and helper functions
package common

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"hammond/db"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

// A helper function to generate random string
func RandString(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

const (
	AccessToken  = "access"
	RefreshToken = "refresh"
)

type tokenClaims struct {
	UserID  string `json:"id"`
	Type    string `json:"typ"`
	Version int    `json:"ver"`
	jwt.RegisteredClaims
}

// GenToken returns the token sent with every request and the one that renews it.
func GenToken(user *db.User) (token, refreshToken string) {
	sign := func(tokenType string, validity time.Duration) string {
		signed, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, tokenClaims{
			UserID:           user.ID,
			Type:             tokenType,
			Version:          user.TokenVersion,
			RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(time.Now().Add(validity))},
		}).SignedString(JWTSecret())
		return signed
	}
	return sign(AccessToken, 3*24*time.Hour), sign(RefreshToken, 20*24*time.Hour)
}

var errToken = errors.New("invalid token")

// TokenUser returns the user of a valid token of the given type. A token outlives
// the account it was issued for: deleted and disabled users lose their access at
// once, and so do the sessions opened before the password was changed.
func TokenUser(token, tokenType string) (*db.User, error) {
	var claims tokenClaims
	_, err := jwt.ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return JWTSecret(), nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		return nil, err
	}
	var user db.User
	if claims.UserID == "" || claims.Type != tokenType {
		return nil, errToken
	}
	if err := db.DB.First(&user, "id = ?", claims.UserID).Error; err != nil {
		return nil, err
	}
	if user.IsDisabled || user.TokenVersion != claims.Version {
		return nil, errToken
	}
	return &user, nil
}

// My own Error type that will help return my customized Error info
//  {"database": {"hello":"no such table", error: "not_exists"}}
type CommonError struct {
	Errors map[string]interface{} `json:"errors"`
}

// To handle the error returned by c.Bind in gin framework
// https://github.com/go-playground/validator/blob/v9/_examples/translations/main.go
func NewValidatorError(err error) CommonError {
	res := CommonError{}
	res.Errors = make(map[string]interface{})
	var errs validator.ValidationErrors
	if !errors.As(err, &errs) {
		// The request could not even be read, e.g. text where a number goes.
		res.Errors["request"] = err.Error()
		return res
	}
	for _, v := range errs {
		// can translate each error one at a time.
		if v.Param() != "" {
			res.Errors[v.Field()] = fmt.Sprintf("{%v: %v}", v.Tag(), v.Param())
		} else {
			res.Errors[v.Field()] = fmt.Sprintf("{key: %v}", v.Tag())
		}

	}
	return res
}

// Warp the error info in a object
func NewError(key string, err error) CommonError {
	res := CommonError{}
	res.Errors = make(map[string]interface{})
	res.Errors[key] = err.Error()
	return res
}

// Changed the c.MustBindWith() ->  c.ShouldBindWith().
// I don't want to auto return 400 when error happened.
// origin function is here: https://github.com/gin-gonic/gin/blob/master/context.go
func Bind(c *gin.Context, obj interface{}) error {
	b := binding.Default(c.Request.Method, c.ContentType())
	return c.ShouldBindWith(obj, b)
}
