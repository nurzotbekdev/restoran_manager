package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	UserID     uint    `gorm:"not null"`
	User       User    `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	TableID    uint    `gorm:"not null"`
	Table      Table   `gorm:"foreignKey:TableID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Status     string  `gorm:"size:20;default:'pending'"`
	TotalPrice float64 `gorm:"type:decimal(10,2);default:0"`
}
