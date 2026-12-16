package service

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"hammond/db"
)

// Two-step login with time-based codes (RFC 6238: SHA-1, 6 digits, 30 seconds),
// as every authenticator app reads them.

var (
	ErrTotpCode   = errors.New("wrong code")
	ErrTotpLocked = errors.New("too many wrong codes, try again later")
)

const totpRecoveryCodes = 10

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func totpCode(secret []byte, step int64) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], uint64(step))
	mac := hmac.New(sha1.New, secret)
	mac.Write(msg[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff
	return fmt.Sprintf("%06d", value%1000000)
}

// totpStep returns the time step the code belongs to, one step of clock skew
// allowed either way, or 0 when it matches none.
func totpStep(secret, code string, now time.Time) int64 {
	key, err := b32.DecodeString(secret)
	if err != nil || len(code) != 6 {
		return 0
	}
	current := now.Unix() / 30
	for _, step := range []int64{current, current - 1, current + 1} {
		if subtle.ConstantTimeCompare([]byte(totpCode(key, step)), []byte(code)) == 1 {
			return step
		}
	}
	return 0
}

func hashRecovery(code string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.ReplaceAll(code, "-", ""))))
	return hex.EncodeToString(sum[:])
}

// Wrong codes per user: after 5 in a row, codes are refused for 15 minutes.
var totpFailures = struct {
	sync.Mutex
	byUser map[string]struct {
		count int
		until time.Time
	}
}{byUser: map[string]struct {
	count int
	until time.Time
}{}}

func totpLocked(userId string) bool {
	totpFailures.Lock()
	defer totpFailures.Unlock()
	return time.Now().Before(totpFailures.byUser[userId].until)
}

func totpFailed(userId string, ok bool) {
	totpFailures.Lock()
	defer totpFailures.Unlock()
	if ok {
		delete(totpFailures.byUser, userId)
		return
	}
	f := totpFailures.byUser[userId]
	f.count++
	if f.count >= 5 {
		f.count, f.until = 0, time.Now().Add(15*time.Minute)
	}
	totpFailures.byUser[userId] = f
}

// StartTotp creates a new secret, not yet enabled, and returns it with the
// otpauth:// address that authenticator apps read from a QR code.
func StartTotp(user *db.User) (secret, uri string, err error) {
	if user.TotpEnabled {
		return "", "", errors.New("two-step login is already on")
	}
	key := make([]byte, 20)
	if _, err := rand.Read(key); err != nil {
		return "", "", err
	}
	secret = b32.EncodeToString(key)
	if err := db.DB.Model(user).Update("totp_secret", secret).Error; err != nil {
		return "", "", err
	}
	label := url.PathEscape("Hammond:" + user.Email)
	uri = fmt.Sprintf("otpauth://totp/%s?secret=%s&issuer=Hammond", label, secret)
	return secret, uri, nil
}

// EnableTotp turns two-step login on once the app shows a right code, and
// returns the recovery codes, shown only this time.
func EnableTotp(user *db.User, code string) ([]string, error) {
	if user.TotpEnabled || user.TotpSecret == "" {
		return nil, errors.New("start the setup first")
	}
	step := totpStep(user.TotpSecret, code, time.Now())
	if step == 0 {
		return nil, ErrTotpCode
	}
	codes := make([]string, totpRecoveryCodes)
	hashes := make([]string, totpRecoveryCodes)
	for i := range codes {
		raw := make([]byte, 5)
		if _, err := rand.Read(raw); err != nil {
			return nil, err
		}
		c := strings.ToLower(b32.EncodeToString(raw))
		codes[i] = c[:4] + "-" + c[4:]
		hashes[i] = hashRecovery(codes[i])
	}
	err := db.DB.Model(user).Updates(map[string]any{
		"totp_enabled": true, "totp_last_step": step, "totp_recovery": strings.Join(hashes, ","),
	}).Error
	return codes, err
}

// CheckTotp accepts a code from the app (each only once) or a recovery code
// (removed once used).
func CheckTotp(user *db.User, code string) error {
	if totpLocked(user.ID) {
		return ErrTotpLocked
	}
	code = strings.TrimSpace(code)
	if step := totpStep(user.TotpSecret, code, time.Now()); step > user.TotpLastStep {
		// Only if no other login used this step in the meantime.
		tx := db.DB.Model(&db.User{}).Where("id = ? AND totp_last_step < ?", user.ID, step).Update("totp_last_step", step)
		if tx.Error == nil && tx.RowsAffected == 1 {
			totpFailed(user.ID, true)
			return nil
		}
	}
	hash := hashRecovery(code)
	left := []string{}
	found := false
	for _, h := range strings.Split(user.TotpRecovery, ",") {
		if h != "" && !found && subtle.ConstantTimeCompare([]byte(h), []byte(hash)) == 1 {
			found = true
			continue
		}
		if h != "" {
			left = append(left, h)
		}
	}
	if found {
		tx := db.DB.Model(&db.User{}).Where("id = ? AND totp_recovery = ?", user.ID, user.TotpRecovery).
			Update("totp_recovery", strings.Join(left, ","))
		if tx.Error == nil && tx.RowsAffected == 1 {
			totpFailed(user.ID, true)
			return nil
		}
	}
	totpFailed(user.ID, false)
	return ErrTotpCode
}

// DisableTotp turns two-step login off, for the user or by an admin.
func DisableTotp(userId string) error {
	return db.DB.Model(&db.User{}).Where("id = ?", userId).Updates(map[string]any{
		"totp_enabled": false, "totp_secret": "", "totp_recovery": "", "totp_last_step": 0,
	}).Error
}

// TotpCode is the code an authenticator app shows at the given time.
func TotpCode(secret string, at time.Time) string {
	key, err := b32.DecodeString(secret)
	if err != nil {
		return ""
	}
	return totpCode(key, at.Unix()/30)
}
