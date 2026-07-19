package domain

import (
	"time"

	"gorm.io/gorm"
)

type Certificate struct {
	ID            uint   `gorm:"primaryKey"`
	UserID        uint   `gorm:"not null"`
	Title         string `gorm:"size:150;not null"`
	Issuer        string `gorm:"size:150;not null"`
	IssuedDate    *time.Time
	CredentialURL string `gorm:"size:255"`
	ImageURL      string `gorm:"size:255"`
	CreatedAt     time.Time
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}
