package common

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Example values that shipped in the README, docker-compose.yml and .env.
// Anyone can read them, so they are treated as if no secret was set.
var publicJWTSecrets = map[string]bool{
	"A super strong secret that needs to be changed": true,
	"somethingverystrong":                            true,
}

const jwtSecretFile = "jwt_secret"

var (
	jwtSecretOnce sync.Once
	jwtSecret     []byte
)

// JWTSecret returns the key used to sign and verify tokens.
//
// It uses JWT_SECRET when that is set to something other than a published
// example. Otherwise it reads a random secret from $CONFIG/jwt_secret,
// creating the file on first use, so that tokens are never signed with an
// empty or well-known key.
func JWTSecret() []byte {
	jwtSecretOnce.Do(func() {
		jwtSecret = loadJWTSecret(os.Getenv("JWT_SECRET"), os.Getenv("CONFIG"))
	})
	return jwtSecret
}

func loadJWTSecret(env, configDir string) []byte {
	env = strings.TrimSpace(env)
	if env != "" && !publicJWTSecrets[env] {
		return []byte(env)
	}
	if env != "" {
		log.Println("JWT_SECRET is set to a published example value; ignoring it and using a generated secret instead")
	}

	path := filepath.Join(configDir, jwtSecretFile)
	if data, err := os.ReadFile(path); err == nil {
		if s := strings.TrimSpace(string(data)); s != "" {
			return []byte(s)
		}
	}

	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		log.Fatalf("cannot generate JWT secret: %v", err)
	}
	secret := hex.EncodeToString(buf)
	if err := os.WriteFile(path, []byte(secret+"\n"), 0600); err != nil {
		// Still safe, but sessions will not survive a restart.
		log.Printf("cannot save generated JWT secret to %s: %v", path, err)
	} else {
		log.Printf("Generated a new JWT secret in %s", path)
	}
	return []byte(secret)
}
