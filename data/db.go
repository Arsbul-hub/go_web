package data

import (
	"gorm.io/gorm"
	"log"
    "github.com/glebarez/sqlite"
)
func Migrate(db *gorm.DB) {
	db.AutoMigrate(&User{})
	db.AutoMigrate(&Bulletin{})
}
func Init() (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open("app.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	} else {
		Migrate(db)
	}
	
	return db, err
}