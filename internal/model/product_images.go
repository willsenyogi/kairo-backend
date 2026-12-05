package model

import (
	"time"
)

type ProductImage struct {
	ID        uint    `gorm:"primaryKey"`
	ProductID uint    `gorm:"not null;index"`
	Product   Product `gorm:"foreignKey:ProductID;references:ID;constraint:OnDelete:CASCADE;"`
	URL       string  `gorm:"type:text;not null"`
	AltText   string  `gorm:"type:varchar(255)"`
	Position  int     `gorm:"not null;default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
