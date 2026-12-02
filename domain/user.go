package domain

import (
	"app/data"
	"app/domain/validators"
	"golang.org/x/crypto/bcrypt"
)

func GetUser(id int) data.User {
	var user data.User
	connection.First(&user)
	return user
}

func CreateUser(username string, email string, password string) error {

	if validators.CheckEmailExist(connection, email) {
		return UserWithEmailExist
	}
	if validators.CheckLongPassword(password) {
		return PasswordIsLong
	}
	password_hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost) // желательно реаизовать обработку этой ошибки
	data.CreateUser(connection, username, password_hash, email)
	return nil
}

// todo сделать далее
