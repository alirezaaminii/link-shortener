package models

import "gorm.io/gorm"

type Link struct {
	gorm.Model

	OriginalURL string `gorm:"not null"`
	ShortCode   string `gorm:"uniqueIndex;not null"`
	Visits      uint64 `gorm:"not null;default:0"`

	UserID uint
	User   User `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}
