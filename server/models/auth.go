package models

import "hammond/db"

type LoginResponse struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
	Role         string `json:"role"`
}

// UpdateUserRequest changes another user; without a password it stays the same.
type UpdateUserRequest struct {
	Name     string   `json:"name" binding:"required"`
	Email    string   `json:"email" binding:"required,email"`
	Role     *db.Role `json:"role" binding:"required,oneof=0 1"`
	Password string   `json:"password" binding:"omitempty,min=8,max=255"`
}

// UserNameModel is what users can see of each other.
type UserNameModel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type LoginRequest struct {
	Email    string `form:"email" json:"email" binding:"required,email"`
	Password string `form:"password" json:"password" binding:"required,max=255"`
	// The code of the authenticator app, or a recovery code, when two-step login is on.
	Code string `form:"code" json:"code" binding:"max=20"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email,max=255"`
}

type ResetPasswordRequest struct {
	Token    string `json:"token" binding:"required,max=100"`
	Password string `json:"password" binding:"required,min=8,max=255"`
}

type TotpCodeRequest struct {
	Code string `json:"code" binding:"required,max=20"`
}

type EnableTotpRequest struct {
	TotpCodeRequest
	Password string `json:"password" binding:"required,max=255"`
}

type RegisterRequest struct {
	Name         string           `form:"name" json:"name"`
	Email        string           `form:"email" json:"email" binding:"required,email"`
	Password     string           `form:"password" json:"password" binding:"omitempty,min=8,max=255"`
	Currency     string           `json:"currency" form:"currency" query:"currency"`
	DistanceUnit *db.DistanceUnit `json:"distanceUnit" form:"distanceUnit" query:"distanceUnit" `
	Role         *db.Role         `json:"role" form:"role" query:"role" `
}

type ChangePasswordRequest struct {
	OldPassword string `form:"oldPassword" json:"oldPassword" binding:"required,max=255"`
	NewPassword string `form:"newPassword" json:"newPassword" binding:"required,min=8,max=255"`
}
