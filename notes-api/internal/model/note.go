package model

import "gorm.io/gorm"

type Note struct {
	gorm.Model
	Title   string `gorm:"size:200;not null"`
	Content string `gorm:"type:text"`
}
