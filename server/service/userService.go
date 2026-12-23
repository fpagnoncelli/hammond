package service

import (
	"errors"
	"strings"
	"time"

	"hammond/db"
	"hammond/models"

	"gorm.io/gorm"
)

func CreateUser(userModel *models.RegisterRequest, role db.Role) error {
	setting := db.GetOrCreateSetting()
	toCreate := db.User{
		Email:        strings.ToLower(userModel.Email),
		Name:         userModel.Name,
		Role:         role,
		Currency:     setting.Currency,
		DistanceUnit: setting.DistanceUnit,
	}

	if _, err := db.FindOneUser(&db.User{Email: toCreate.Email}); err == nil {
		return ErrEmailTaken
	}
	password := userModel.Password
	if password == "" {
		if !GetOIDCConfig().Enabled() {
			return ErrPasswordRequired
		}
		password = RandomToken(32) // the user will log in through the provider
	}
	if err := toCreate.SetPassword(password); err != nil {
		return err
	}

	return db.CreateUser(&toCreate)

}

func GetUserById(id string) (*db.User, error) {
	var myUserModel db.User
	// Without the photos of the vehicles, which are large.
	noPhoto := func(tx *gorm.DB) *gorm.DB { return tx.Omit("photo") }
	tx := db.DB.Preload("Vehicles", noPhoto).First(&myUserModel, map[string]string{
		"ID": id,
	})
	setManaged(&myUserModel)
	return &myUserModel, tx.Error
}

func GetUserByEmail(email string) (*db.User, error) {
	user, err := db.FindOneUser(&db.User{Email: email})
	setManaged(&user)
	return &user, err
}

func GetAllUsers() (*[]db.User, error) {
	users, err := db.GetAllUsers()
	for i := range *users {
		setManaged(&(*users)[i])
	}
	return users, err
}

// After 10 wrong passwords in a row, an address is refused for 5 minutes.
var passwordAttempts = newAttempts(10, 5*time.Minute)

var ErrWrongPassword = errors.New("wrong email or password")

// CheckPassword returns the user with this email and password.
func CheckPassword(email, password string) (*db.User, error) {
	email = strings.ToLower(email)
	if !passwordAttempts.allow(email) {
		return nil, ErrTooManyAttempts
	}
	user, err := GetUserByEmail(email)
	if err != nil || user.CheckPassword(password) != nil {
		return nil, ErrWrongPassword
	}
	passwordAttempts.succeeded(email)
	return user, nil
}

// UpdatePassword also closes every session of the user and drops the pending reset links.
func UpdatePassword(user *db.User, password string) error {
	if err := user.SetPassword(password); err != nil {
		return err
	}
	user.TokenVersion++
	return db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(user).Select("password", "token_version").Updates(user).Error; err != nil {
			return err
		}
		return dropResetLinks(tx, user.ID)
	})
}

func dropResetLinks(tx *gorm.DB, userId string) error {
	return tx.Where("user_id = ?", userId).Delete(&db.PasswordReset{}).Error
}

var (
	ErrEmailTaken       = errors.New("another user already has this email")
	ErrPasswordRequired = errors.New("a password is required")
	ErrManagedUser      = errors.New("this user is managed by the identity provider")
	ErrOwnsVehicles     = errors.New("this user still owns vehicles: transfer or delete them first")
	ErrDisableAdmin     = errors.New("admins cannot be disabled")
)

func UpdateUser(id string, model models.UpdateUserRequest) error {
	user, err := db.GetUserById(id)
	if err != nil {
		return err
	}
	email := strings.ToLower(model.Email)
	setManaged(user)
	if user.ManagedRole && *model.Role != user.Role {
		return ErrManagedUser
	}
	if user.ManagedBy != "" && (model.Name != user.Name || email != user.Email || model.Password != "") {
		return ErrManagedUser
	}
	if other, err := db.FindOneUser(&db.User{Email: email}); err == nil && other.ID != id {
		return ErrEmailTaken
	}
	if email != user.Email {
		// They were sent to the old address.
		if err := dropResetLinks(db.DB, id); err != nil {
			return err
		}
	}
	user.Name, user.Email, user.Role = model.Name, email, *model.Role
	if err := db.UpdateUser(user); err != nil || model.Password == "" {
		return err
	}
	return UpdatePassword(user, model.Password)
}

// DeleteUser refuses users who own vehicles, which would be left without owner.
func DeleteUser(id string) error {
	if _, err := db.GetUserById(id); err != nil {
		return err
	}
	owned, err := db.CountOwnedVehicles(id)
	if err != nil {
		return err
	}
	if owned > 0 {
		return ErrOwnsVehicles
	}
	files, err := db.DeleteUser(id)
	if err != nil {
		return err
	}
	for _, file := range files {
		removeFile(file)
	}
	return nil
}

func SetDisabledStatusForUser(userId string, isDisabled bool) error {
	user, err := db.GetUserById(userId)
	if err != nil {
		return err
	}
	if isDisabled && user.Role == db.ADMIN {
		return ErrDisableAdmin
	}
	return db.SetDisabledStatusForUser(userId, isDisabled)
}
