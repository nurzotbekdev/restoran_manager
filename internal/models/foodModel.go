package models

import "gorm.io/gorm"

type Food struct {
	gorm.Model
	CategoryID  uint     `gorm:"not null"`
	Category    Category `gorm:"foreignKey:CategoryID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Name        string   `gorm:"size:255;not null"`
	Description string   `gorm:"type:text"`
	Price       float64  `gorm:"type:decimal(10,2);not null"`
	ImageURL    string   `gorm:"type:text"`
	IsAvailable bool     `gorm:"default:true"`
}
