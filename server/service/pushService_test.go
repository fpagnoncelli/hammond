package service

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"io"
	"net/http"
	"strings"
	"testing"

	"hammond/db"
	"hammond/models"
)

func TestPushOnlyToPublicAddresses(t *testing.T) {
	for address, ok := range map[string]bool{
		"142.250.180.10:443":        true,
		"[2a00:1450:4002::5f]:443":  true,
		"142.250.180.10:80":         false,
		"192.168.1.10:443":          false,
		"10.0.0.1:443":              false,
		"127.0.0.1:443":             false,
		"169.254.169.254:443":       false,
		"100.64.0.1:443":            false,
		"0.0.0.0:443":               false,
		"[::1]:443":                 false,
		"[::ffff:192.168.1.10]:443": false,
		"[fd00::1]:443":             false,
		"[fe80::1]:443":             false,
	} {
		if err := checkPublic(address); (err == nil) != ok {
			t.Errorf("%s: %v", address, err)
		}
	}
	if _, err := pushClient.Do(mustRequest(t, "https://localhost/")); err == nil || !strings.Contains(err.Error(), errNotPublic.Error()) {
		t.Errorf("localhost: %v", err)
	}
}

func mustRequest(t *testing.T, url string) *http.Request {
	request, err := http.NewRequest("POST", url, nil)
	if err != nil {
		t.Fatal(err)
	}
	return request
}

type fakePushService struct {
	status int
	got    []*http.Request
}

func (f *fakePushService) Do(r *http.Request) (*http.Response, error) {
	f.got = append(f.got, r)
	return &http.Response{StatusCode: f.status, Status: http.StatusText(f.status), Body: io.NopCloser(&bytes.Buffer{})}, nil
}

func TestPush(t *testing.T) {
	setupDB(t)
	if err := db.DB.AutoMigrate(&db.PushDevice{}); err != nil {
		t.Fatal(err)
	}
	service, old := &fakePushService{status: 201}, pushClient
	pushClient = service
	t.Cleanup(func() { pushClient = old })
	ann, bob := addUser(t, "ann@example.test"), addUser(t, "bob@example.test")

	key, _ := ecdh.P256().GenerateKey(rand.Reader)
	device := models.PushDeviceRequest{Endpoint: "https://push.example.test/1", Language: "it"}
	device.Keys.P256dh = base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	device.Keys.Auth = base64.RawURLEncoding.EncodeToString(make([]byte, 16))
	send := func(user *db.User, text string) int {
		t.Helper()
		channels, err := pushChannels(user.ID)
		if err != nil {
			t.Fatal(err)
		}
		for _, channel := range channels {
			channel.send("title", text)
		}
		return len(channels)
	}

	for _, user := range []*db.User{ann, ann, bob} { // Bob logged in on the same browser
		if err := AddPushDevice(user.ID, device); err != nil {
			t.Fatal(err)
		}
	}
	if a, b := send(ann, "x"), send(bob, strings.Repeat("è", 5000)); a != 0 || b != 1 || len(service.got) != 1 {
		t.Fatalf("%d devices for Ann, %d for Bob, %d messages", a, b, len(service.got))
	}
	if auth := service.got[0].Header.Get("Authorization"); !strings.HasPrefix(auth, "vapid t=") {
		t.Errorf("authorization %q", auth)
	}
	first, _, _ := pushKeys()
	UpdateSettings("EUR", db.KILOMETERS)
	if again, _, _ := pushKeys(); again != first {
		t.Error("the keys changed")
	}

	service.status = 500
	send(bob, "x")
	service.status = 410
	if send(bob, "x") != 1 || send(bob, "x") != 0 {
		t.Error("the device should go away only when it is gone")
	}
}
