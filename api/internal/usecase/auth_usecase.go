package usecase

import (
	"errors"

	"github.com/Farrosy/portfolio-platform/api/internal/domain"
	"github.com/Farrosy/portfolio-platform/api/internal/dto"
	"github.com/Farrosy/portfolio-platform/api/pkg/hash"
	"github.com/Farrosy/portfolio-platform/api/pkg/jwt"
)

var ErrInvalidCredentials = errors.New("email atau password salah")

type AuthUsecase struct {
	repo      domain.UserRepository
	jwtSecret string
}

func NewAuthUsecase(repo domain.UserRepository, jwtSecret string) *AuthUsecase {
	return &AuthUsecase{repo: repo, jwtSecret: jwtSecret}
}

func (u *AuthUsecase) Login(req dto.LoginRequest) (*dto.LoginResponse, error) {
	user, err := u.repo.FindByEmail(req.Email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if !hash.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, ErrInvalidCredentials
	}

	token, err := jwt.GenerateToken(user.ID, user.Email, u.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponse{
		Token: token,
		User: dto.UserResponse{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
		},
	}, nil
}
