package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"

	"hammond/db"
)

// Password reset by email: a link with a single-use token, valid for one hour.
// Needs the email settings and APP_URL, the address users open Hammond at:
// the link is never built from the request, whose Host header anyone can set.

var ErrResetToken = errors.New("this link is not valid any more")

const resetValidity = time.Hour

func appURL() string { return strings.TrimRight(strings.TrimSpace(os.Getenv("APP_URL")), "/") }

func PasswordResetAvailable() bool {
	return getNotificationConfig().emailEnabled() && appURL() != "" && GetOIDCConfig().PasswordLogin
}

func hashResetToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// At most one email every 5 minutes for each user.
var resetSent = struct {
	sync.Mutex
	at map[string]time.Time
}{at: map[string]time.Time{}}

// RequestPasswordReset sends the link if the address belongs to a user who
// logs in with a password. It never tells whether it does.
func RequestPasswordReset(email string) {
	if !PasswordResetAvailable() {
		return
	}
	user, err := GetUserByEmail(strings.ToLower(strings.TrimSpace(email)))
	if err != nil || user.ID == "" || user.IsDisabled || user.ManagedBy != "" {
		return
	}
	resetSent.Lock()
	if time.Since(resetSent.at[user.ID]) < 5*time.Minute {
		resetSent.Unlock()
		return
	}
	resetSent.at[user.ID] = time.Now()
	resetSent.Unlock()

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	reset := db.PasswordReset{UserID: user.ID, Hash: hashResetToken(token), ExpiresAt: time.Now().Add(resetValidity)}
	if err := db.DB.Create(&reset).Error; err != nil {
		log.Printf("password reset: %v", err)
		return
	}
	link := fmt.Sprintf("%s/reset-password?token=%s", appURL(), token)
	text := fmt.Sprintf("Someone asked to reset the Hammond password of %s.\n\n"+
		"To choose a new password, open this link within one hour:\n%s\n\n"+
		"If it was not you, ignore this email: the password stays the same.\n", user.Email, link)
	if err := sendEmail(getNotificationConfig(), user.Email, "Hammond: reset your password", text); err != nil {
		log.Printf("password reset email: %v", err)
	}
}

// ResetPassword sets the new password and makes every link of the user unusable.
func ResetPassword(token, password string) error {
	var reset db.PasswordReset
	if err := db.DB.Where("hash = ? AND expires_at > ?", hashResetToken(token), time.Now()).First(&reset).Error; err != nil {
		return ErrResetToken
	}
	// Only one request can use the link.
	tx := db.DB.Where("id = ?", reset.ID).Delete(&db.PasswordReset{})
	if tx.Error != nil || tx.RowsAffected != 1 {
		return ErrResetToken
	}
	user, err := GetUserById(reset.UserID)
	if err != nil || user.IsDisabled || user.ManagedBy != "" {
		return ErrResetToken
	}
	if err := user.SetPassword(password); err != nil {
		return err
	}
	if err := db.DB.Model(user).Update("password", user.Password).Error; err != nil {
		return err
	}
	return db.DB.Where("user_id = ?", user.ID).Delete(&db.PasswordReset{}).Error
}
