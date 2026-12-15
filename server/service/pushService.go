package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"syscall"
	"time"

	"hammond/db"
	"hammond/models"

	"github.com/SherClockHolmes/webpush-go"
)

const (
	pushContact = "https://github.com/fpagnoncelli/hammond" // push services want one
	pushTTL     = 3 * 24 * time.Hour                        // for devices that are off
	maxPushText = 2000                                      // messages are limited to 4 KB
)

var (
	pushKeysMu sync.Mutex

	// The endpoint comes from the browser of the user: it must not let them
	// reach the internal network.
	pushClient webpush.HTTPClient = &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{DialContext: (&net.Dialer{
			Timeout: 10 * time.Second,
			Control: func(_, address string, _ syscall.RawConn) error { return checkPublic(address) },
		}).DialContext},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	errNotPublic = errors.New("not a public address")
	carrierNAT   = netip.MustParsePrefix("100.64.0.0/10")
)

func checkPublic(address string) error {
	target, err := netip.ParseAddrPort(address)
	if err != nil {
		return err
	}
	ip := target.Addr().Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || carrierNAT.Contains(ip) || target.Port() != 443 {
		return errNotPublic
	}
	return nil
}

// pushKeys creates the keys of this server the first time.
func pushKeys() (public, private string, err error) {
	pushKeysMu.Lock()
	defer pushKeysMu.Unlock()
	setting := db.GetOrCreateSetting()
	if setting.PushPrivateKey == "" {
		private, public, err = webpush.GenerateVAPIDKeys()
		if err != nil {
			return "", "", err
		}
		setting.PushPublicKey, setting.PushPrivateKey = public, private
		if err := db.UpdateSettings(setting); err != nil {
			return "", "", err
		}
	}
	return setting.PushPublicKey, setting.PushPrivateKey, nil
}

func AddPushDevice(userId string, model models.PushDeviceRequest) error {
	if err := db.DB.Model(&db.User{}).Where("id = ?", userId).Update("notify_language", model.Language).Error; err != nil {
		return err
	}
	return db.SavePushDevice(db.PushDevice{UserID: userId, Endpoint: model.Endpoint, P256dh: model.Keys.P256dh, Auth: model.Keys.Auth})
}

func pushChannels(userId string) (channels []channel, err error) {
	devices, err := db.GetPushDevices(userId)
	for _, device := range devices {
		channels = append(channels, channel{"push " + device.ID, func(title, message string) error {
			return sendPush(device, title, message)
		}})
	}
	return channels, err
}

func sendPush(device db.PushDevice, title, text string) error {
	public, private, err := pushKeys()
	if err != nil {
		return err
	}
	if len(text) > maxPushText {
		text = strings.ToValidUTF8(text[:maxPushText], "") + "…"
	}
	message, err := json.Marshal(map[string]string{"title": title, "body": text})
	if err != nil {
		return err
	}
	response, err := webpush.SendNotification(message,
		&webpush.Subscription{Endpoint: device.Endpoint, Keys: webpush.Keys{P256dh: device.P256dh, Auth: device.Auth}},
		&webpush.Options{HTTPClient: pushClient, Subscriber: pushContact, TTL: int(pushTTL.Seconds()), VAPIDPublicKey: public, VAPIDPrivateKey: private})
	if err != nil {
		return err
	}
	defer response.Body.Close()
	switch {
	case response.StatusCode == http.StatusNotFound, response.StatusCode == http.StatusGone:
		// Turned off in the browser, or the app was removed.
		return errors.Join(fmt.Errorf("the device no longer accepts notifications"), db.DeletePushDevice(device.UserID, device.Endpoint))
	case response.StatusCode >= 300:
		return fmt.Errorf("the push service answered %s", response.Status)
	}
	return nil
}
