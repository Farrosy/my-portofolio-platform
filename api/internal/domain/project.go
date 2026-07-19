package domain

import (
	"time"

	"gorm.io/gorm"
)

type Project struct {
	ID           uint   `gorm:"primaryKey"`
	UserID       uint   `gorm:"not null"`
	Title        string `gorm:"size:150;not null"`
	Description  string `gorm:"type:text"`
	TechStack    string `gorm:"size:255"`
	ThumbnailURL string `gorm:"size:255"`
	DemoURL      string `gorm:"size:255"`
	RepoURL      string `gorm:"size:255"`
	IsFeatured   bool   `gorm:"default:false"`
	DisplayOrder int    `gorm:"default:0"`
	CreatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
