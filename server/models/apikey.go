package models

type CreateApiKeyRequest struct {
	Name     string `json:"name" binding:"required,max=100"`
	CanWrite bool   `json:"canWrite"`
}
