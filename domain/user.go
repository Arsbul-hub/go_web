package domain

import (
	"app/data"
	"app/domain/validators"
	_ "errors"
	_ "fmt"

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

	if validators.CheckEmailExist(connection, email) {
		return nil, UserWithEmailExist
	}
	if validators.CheckLongPassword(password) {
		return nil, PasswordIsLong
	}
	password_hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost) // желательно реаизовать обработку этой ошибки
	user := data.CreateUser(connection, username, password_hash, email)
	return user, nil
}

func CheckPassword(password []byte, passwword_hash []byte) bool {
	err := bcrypt.CompareHashAndPassword(passwword_hash, password)

	return err == nil
}
