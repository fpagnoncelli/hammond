package models

type NotificationSettings struct {
	Email     bool   `json:"email"`
	NtfyTopic string `json:"ntfyTopic"`
	Language  string `json:"language"`

	// What the server is configured for.
	EmailAvailable bool   `json:"emailAvailable"`
	NtfyURL        string `json:"ntfyUrl"`
	PushKey        string `json:"pushKey"`
}

// PushDeviceRequest is the PushSubscription of a browser.
type PushDeviceRequest struct {
	Endpoint string `json:"endpoint" binding:"required,max=2000,url,startswith=https://"`
	Keys     struct {
		P256dh string `json:"p256dh" binding:"required,max=200"`
		Auth   string `json:"auth" binding:"required,max=100"`
	} `json:"keys"`
	Language string `json:"language"`
}

type DeletePushDeviceRequest struct {
	Endpoint string `json:"endpoint" binding:"required"`
}
