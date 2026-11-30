package user

import repo "manufacturing-api/internal/platform/repositories"

type LoginRequest struct {
	Email    string `json:"email"  validate:"required,email,max=100"`
	Password string `json:"password"  validate:"required,min=8"`
}

type LoginResponse struct {
	Token string `json:"token"`
}

type UserService struct {
	repo *repo.UserRepo
}
