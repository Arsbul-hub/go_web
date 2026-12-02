package data

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Id            int
	Username      string `gorm:"uniqueIndex"`
	PasswordHash string
	Admin         bool       `gorm: "default:false"`
	Buletins      []Bulletin `gorm: "foreignKey:UserId"`
	Email         string     `gorm: "unique_index"`
}
type Bulletin struct {
	gorm.Model
	Id            int
	Title         string
	Description   string
	Price         float32
	Count         uint
	UserId        int
}
