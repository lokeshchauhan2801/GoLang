package model

import "gorm.io/gorm"

type Note struct {
	gorm.Model
	UserID   uint   `gorm:"not null;index"`
	Title    string `gorm:"size:200;not null"`
	Content  string `gorm:"type:text"`
	Priority string `gorm:"size:10;not null;default:medium"`
}
