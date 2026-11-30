package user

import (
	"errors"

	"manufacturing-api/internal/libs"
	repo "manufacturing-api/internal/platform/repositories"

	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

func NewUserService(repo repo.UserRepo) *UserService {
	return &UserService{
		repo: &repo,
	}
}

func (s *UserService) Login(req LoginRequest) (*LoginResponse, error) {
	user, err := s.repo.GetUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	comparedPassword, err := libs.ComparePassword(req.Password, user.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !comparedPassword {
		return nil, ErrInvalidCredentials
	}

	token, err := libs.GenerateJWT(user.ID)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{Token: token}, nil
}
