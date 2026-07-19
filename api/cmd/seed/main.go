package main

import (
	"log"

	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"

	"github.com/Farrosy/portfolio-platform/api/internal/config"
	"github.com/Farrosy/portfolio-platform/api/internal/domain"
	"github.com/Farrosy/portfolio-platform/api/pkg/hash"
)

func main() {
	cfg := config.Load()

	db, err := gorm.Open(gormmysql.Open(cfg.MySQLDSN()), &gorm.Config{})
	if err != nil {
		log.Fatalf("gagal konek ke database: %v", err)
	}

	username := "admin"
	email := "admin@myportfolio.com"
	plainPassword := "AdminPassword123!" // ganti ini sesuai keinginanmu

	hashedPassword, err := hash.HashPassword(plainPassword)
	if err != nil {
		log.Fatalf("gagal hash password: %v", err)
	}

	user := domain.User{
		Username:     username,
		Email:        email,
		PasswordHash: hashedPassword,
	}

	if err := db.Create(&user).Error; err != nil {
		log.Fatalf("gagal insert user: %v", err)
	}

	log.Printf("User admin berhasil dibuat! Email: %s | Password: %s\n", email, plainPassword)
}
