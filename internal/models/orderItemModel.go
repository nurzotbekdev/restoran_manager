package models

import "gorm.io/gorm"

type OrderItem struct {
	gorm.Model
	OrderID  uint    `gorm:"not null"`
	Order    Order   `gorm:"foreignKey:OrderID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	FoodID   uint    `gorm:"not null"`
	Food     Food    `gorm:"foreignKey:FoodID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	Quantity int     `gorm:"not null"`
	Price    float64 `gorm:"type:decimal(10,2);not null"`
}
