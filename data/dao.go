package data

import (
	// "fmt"

	"gorm.io/gorm"
)

func CreateUser(connection *gorm.DB, username string, password_hash []byte, email string) *User {
	user := User{
		Username:     username,
		PasswordHash: string(password_hash),
		Email:        email,
	}
	connection.Create(&user)
	return &user
}

func GetUserById(connectron *gorm.DB, id int) (*User, error) {
	var user User
	err := connectron.First(&user, id).Error
	if err == nil {
		return &user, nil
	}
	return nil, err

}
func GetUserByName(connectron *gorm.DB, name string) (*User, error) {
	var user User
	err := connectron.Where("username = ?", name).First(&user).Error

	if err == nil {

		return &user, nil
	}
	return nil, err

}

func GetUserByEmail(connectron *gorm.DB, email string) (*User, error) {
	var user User
	err := connectron.Where("email = ?", email).First(&user).Error
	if err == nil {
		return nil, err
	}
	return &user, nil
}
