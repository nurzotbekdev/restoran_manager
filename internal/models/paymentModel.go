package models

import (
	"gorm.io/gorm"
)

type Payment struct {
	gorm.Model
	OrderID uint    `gorm:"not null"`
	Order   Order   `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Amount  float64 `gorm:"type:decimal(10,2);not null"`
	Method  string  `gorm:"size:20;not null"`
	Status  string  `gorm:"size:20;default:'pending'"`
}
