package domain

import (
	"app/data"
	"app/domain/validators"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func GetUser(id int) *data.User {
	user, err := data.GetUserById(connection, id)
	if err == nil {
		return user
	}
	return nil
}
func GetUserByName(name string) *data.User {
	user, err := data.GetUserByName(connection, name)

	if err == nil {
		return user
	}
	return nil
}

func CreateUser(username string, email string, password string) (*data.User, error) {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(email)

	if validators.CheckEmptyFields(username, email, password) {
		return nil, FieldsAreEmpty
	}
	if validators.CheckInvalidEmail(email) {
		return nil, EmailIsInvalid
	}
	if validators.CheckEmailExist(connection, email) {
		return nil, UserWithEmailExist
	}
	if validators.CheckUsernameExist(connection, username) {
		return nil, UserWithNameExist
	}
	if validators.CheckLongPassword(password) {
		return nil, PasswordIsLong
	}
	password_hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return data.CreateUser(connection, username, password_hash, email)
}

func IsAdmin(id int) bool {
	user := GetUser(id)
	return user != nil && user.Admin
}

func CheckPassword(password []byte, passwword_hash []byte) bool {
	err := bcrypt.CompareHashAndPassword(passwword_hash, password)

	return err == nil
}
