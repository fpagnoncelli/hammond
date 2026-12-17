package service

import (
	"testing"
	"time"
)

func TestTotpCode(t *testing.T) {
	// RFC 6238, SHA-1 test vector, last 6 digits.
	secret := b32.EncodeToString([]byte("12345678901234567890"))
	if got := TotpCode(secret, time.Unix(59, 0)); got != "287082" {
		t.Errorf("got %s", got)
	}
	now := time.Unix(1_700_000_000, 0)
	if totpStep(secret, TotpCode(secret, now.Add(-30*time.Second)), now) == 0 {
		t.Error("previous code refused")
	}
	if totpStep(secret, TotpCode(secret, now.Add(-90*time.Second)), now) != 0 {
		t.Error("old code accepted")
	}
}
