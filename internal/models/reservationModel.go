package models

import (
	"time"

	"gorm.io/gorm"
)

type Reservation struct {
	gorm.Model
	UserID      uint      `gorm:"not null"`
	User        User      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	TableID     uint      `gorm:"not null"`
	Table       Table     `gorm:"foreignKey:TableID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	GuestsCount int       `gorm:"not null"`
	ReservedAt  time.Time `gorm:"type:timestamp;not null"`
	Status      string    `gorm:"size:20;default:'pending'"`
}
