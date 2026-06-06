package models

import "gorm.io/gorm"

type Table struct {
	gorm.Model
	Number   int64  `gorm:"unique;not null"`
	Capacity int64  `gorm:"not null"`
	Status   string `gorm:"size:20;default:'available'"`
}
