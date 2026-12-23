package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"hammond/db"
)

// ApiKeyPrefix starts every API key, so that it is not taken for a login token.
const ApiKeyPrefix = "hmd_"

var ErrApiKey = errors.New("invalid API key")

func hashApiKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// CreateApiKey returns the key itself only now: afterwards just its hash is known.
func CreateApiKey(userId, name string, canWrite bool) (string, *db.ApiKey, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", nil, err
	}
	key := ApiKeyPrefix + base64.RawURLEncoding.EncodeToString(secret)
	apiKey := &db.ApiKey{UserID: userId, Name: name, Hash: hashApiKey(key), Hint: key[len(key)-4:], CanWrite: canWrite}
	if err := db.CreateApiKey(apiKey); err != nil {
		return "", nil, err
	}
	return key, apiKey, nil
}

// UseApiKey finds the key and its user, who must still be enabled.
func UseApiKey(key string) (*db.ApiKey, *db.User, error) {
	if !strings.HasPrefix(key, ApiKeyPrefix) {
		return nil, nil, ErrApiKey
	}
	return useKey(db.GetApiKeyByHash(hashApiKey(key)))
}

// CalendarToken goes in the address of the calendar of a key. It only opens the
// calendar, because addresses end up in logs and in other services.
func CalendarToken(apiKey *db.ApiKey) string {
	mac := hmac.New(sha256.New, []byte(apiKey.Hash))
	mac.Write([]byte("calendar"))
	return apiKey.ID + "." + hex.EncodeToString(mac.Sum(nil))
}

// UseCalendarToken also accepts the key itself, which older addresses contain.
func UseCalendarToken(token string) (*db.ApiKey, error) {
	if strings.HasPrefix(token, ApiKeyPrefix) {
		apiKey, _, err := UseApiKey(token)
		return apiKey, err
	}
	id, _, _ := strings.Cut(token, ".")
	apiKey, err := db.GetApiKeyById(id)
	if err != nil || !hmac.Equal([]byte(token), []byte(CalendarToken(apiKey))) {
		return nil, ErrApiKey
	}
	apiKey, _, err = useKey(apiKey, nil)
	return apiKey, err
}

func useKey(apiKey *db.ApiKey, err error) (*db.ApiKey, *db.User, error) {
	if err != nil {
		return nil, nil, ErrApiKey
	}
	user, err := db.GetUserById(apiKey.UserID)
	if err != nil || user.IsDisabled {
		return nil, nil, ErrApiKey
	}
	now := time.Now()
	if apiKey.LastUsedAt == nil || now.Sub(*apiKey.LastUsedAt) > time.Minute {
		db.TouchApiKey(apiKey.ID, now)
	}
	return apiKey, user, nil
}
