package data

import (
	"gorm.io/gorm"
)

func CreateUser(connectron *gorm.DB, username string, password_hash []byte, email string) {
	connectron.Create(&User{
		Username:     username,
		PasswordHash: string(password_hash),
		Email:        email,
	})
}

func GetUserById(connectron *gorm.DB, id int) *User {
	var user User
	connectron.First(&user)
	return &user
}

func GetUserByEmail(connectron *gorm.DB, email string) (*User, error) {
	var user User
	err := connectron.Where("email = ?", email).First(&user).Error
	if err != nil {
		return &user, nil
	}
	return nil, err
}
