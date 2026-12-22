package service

import (
	"errors"
	"strings"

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

func UpdatePassword(id, password string) (bool, error) {
	user, err := GetUserById(id)
	if err != nil {
		return false, err
	}
	user.SetPassword(password)
	err = db.UpdateUser(user)
	if err != nil {
		return false, err
	}
	return true, nil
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
	user.Name, user.Email, user.Role = model.Name, email, *model.Role
	if model.Password != "" {
		if err := user.SetPassword(model.Password); err != nil {
			return err
		}
	}
	return db.UpdateUser(user)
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
