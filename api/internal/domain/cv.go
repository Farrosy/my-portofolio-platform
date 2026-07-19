package domain

import "time"

type CV struct {
	ID               uint   `gorm:"primaryKey"`
	UserID           uint   `gorm:"unique;not null"`
	FileURL          string `gorm:"size:255;not null"`
	OriginalFilename string `gorm:"size:255"`
	UploadedAt       time.Time
}
