package service

import (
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
	apiKey, err := db.GetApiKeyByHash(hashApiKey(key))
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
