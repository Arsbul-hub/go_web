package validators

import (
	"app/data"

	"gorm.io/gorm"
)

func CheckLongPassword(password string) bool {
	return len(password) > data.MAX_PASSWORD_LENGHT
}
func CheckEmailExist(connection *gorm.DB, email string) bool {
	_, err := data.GetUserByEmail(connection, email)

	return err != nil
}
