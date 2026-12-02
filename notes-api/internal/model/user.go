package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Email        string `gorm:"size:255;not null;uniqueIndex" json:"email"`
	PasswordHash string `gorm:"not null" json:"-"`
	Role         string `gorm:"size:20;not null;default:user" json:"role"`
}
