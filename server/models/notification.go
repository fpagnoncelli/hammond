package models

type NotificationSettings struct {
	Email     bool   `json:"email"`
	NtfyTopic string `json:"ntfyTopic"`
	Language  string `json:"language"`

	// What the server is configured for.
	EmailAvailable bool   `json:"emailAvailable"`
	NtfyURL        string `json:"ntfyUrl"`
}
