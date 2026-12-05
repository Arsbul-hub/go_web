package data

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Id           int
	Username     string     `gorm:"not null;uniqueIndex"`
	PasswordHash string     `gorm:"not null"`
	Admin        bool       `gorm:"not null;default:false"`
	Buletins     []Bulletin `gorm:"foreignKey:UserId"`
	Email        string     `gorm:"not null;uniqueIndex"`
}
type Bulletin struct {
	gorm.Model
	Id          int
	Title       string  `gorm:"type:varchar(50);not null"`
	Description string  `gorm:"type:varchar(500);not null"`
	Price       float32 `gorm:"type:numeric(19,4);not null"`
	Count       uint    `gorm:"not null"`
	UserId      int     `gorm:"not null"`
}
