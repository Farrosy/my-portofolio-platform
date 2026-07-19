package domain

import "time"

type Profile struct {
	ID           uint   `gorm:"primaryKey"`
	UserID       uint   `gorm:"unique;not null"`
	FullName     string `gorm:"size:100;not null"`
	Headline     string `gorm:"size:150"`
	Bio          string `gorm:"type:text"`
	PhotoURL     string `gorm:"size:255"`
	EmailContact string `gorm:"size:100"`
	LinkedInURL  string `gorm:"size:255"`
	GithubURL    string `gorm:"size:255"`
	UpdatedAt    time.Time
}
