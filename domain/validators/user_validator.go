package validators

import (
	"app/data"
	"net/mail"
	"strings"

	"gorm.io/gorm"
)

func CheckLongPassword(password string) bool {
	return len(password) > data.MAX_PASSWORD_LENGHT
}
func CheckEmailExist(connection *gorm.DB, email string) bool {
	_, err := data.GetUserByEmail(connection, email)
	return err == nil
}

func CheckUsernameExist(connection *gorm.DB, username string) bool {
	_, err := data.GetUserByName(connection, username)
	return err == nil
}

func CheckUserExist(connection *gorm.DB, id int) bool {
	_, err := data.GetUserById(connection, id)

	return err == nil
}

func CheckEmptyFields(fields ...string) bool {
	for _, field := range fields {
		if strings.TrimSpace(field) == "" {
			return true
		}
	}
	return false
}

func CheckInvalidEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err != nil || address.Address != email
}
