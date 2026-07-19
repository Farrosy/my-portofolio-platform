package mysql

import (
	"gorm.io/gorm"

	"github.com/Farrosy/portfolio-platform/api/internal/domain"
)

type UserRepositoryMySQL struct {
	db *gorm.DB
}

func NewUserRepositoryMySQL(db *gorm.DB) *UserRepositoryMySQL {
	return &UserRepositoryMySQL{db: db}
}

func (r *UserRepositoryMySQL) FindByEmail(email string) (*domain.User, error) {
	var user domain.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepositoryMySQL) Create(user *domain.User) error {
	return r.db.Create(user).Error
}
