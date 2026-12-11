package service

import (
	"fmt"
	"regexp"

	"hammond/db"
)

// An empty language means "follow the browser".
var languageTag = regexp.MustCompile(`^([a-z]{2,3}(-[A-Za-z]{2,4})?)?$`)

func UpdateUserLanguage(userId, language string) error {
	if !languageTag.MatchString(language) {
		return fmt.Errorf("invalid language %q", language)
	}
	user, err := db.GetUserById(userId)
	if err != nil {
		return err
	}
	user.Language = language
	return db.UpdateUser(user)
}
