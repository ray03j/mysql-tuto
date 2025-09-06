package models

import "gorm.io/gorm"

type User struct {
	ID    uint   `gorm:"primaryKey" json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// マイグレーション
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{})
}
