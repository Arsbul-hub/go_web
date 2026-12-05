package data

import (
	"gorm.io/gorm"
)

func CreateUser(connection *gorm.DB, username string, password_hash []byte, email string) (*User, error) {
	user := User{
		Username:     username,
		PasswordHash: string(password_hash),
		Email:        email,
	}
	err := connection.Create(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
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
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func CreateBulletin(connection *gorm.DB, title string, descritpion string, price float32, count uint, userId int) (*Bulletin, error) {
	bulletin := Bulletin{
		Title:       title,
		Description: descritpion,
		Price:       price,
		Count:       count,
		UserId:      userId,
	}
	err := connection.Create(&bulletin).Error
	if err != nil {
		return nil, err
	}
	return &bulletin, nil
}

func GetBulletinById(connectron *gorm.DB, id int) (*Bulletin, error) {
	var bulletin Bulletin
	err := connectron.First(&bulletin, id).Error
	if err == nil {
		return &bulletin, nil
	}
	return nil, err

}
func GetBulletins(connectron *gorm.DB) (*[]Bulletin, error) {
	var bulletins []Bulletin
	err := connectron.Order("id desc").Find(&bulletins).Error
	if err != nil {
		return nil, err
	}
	return &bulletins, nil
}
func GetUserBulletins(connectron *gorm.DB, userId int) (*[]Bulletin, error) {
	var bullteins []Bulletin
	err := connectron.Where("user_id = ?", userId).Order("id desc").Find(&bullteins).Error
	if err != nil {
		return nil, err
	}
	return &bullteins, nil

}
