package seeder

import (
	"errors"
	"fmt"
	"strings"

	"manufacturing-api/internal/libs"
	repo "manufacturing-api/internal/platform/repositories"

	"gorm.io/gorm"
)

var ErrInvalidAdminSeedConfig = errors.New("ADMIN_EMAIL and ADMIN_PASSWORD are required to seed the admin user")

func SeedAdmin(repository *repo.UserRepo, email, password string) (bool, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return false, ErrInvalidAdminSeedConfig
	}

	_, err := repository.GetUserByEmail(email)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, fmt.Errorf("check admin user: %w", err)
	}
	if password == "" {
		return false, ErrInvalidAdminSeedConfig
	}
	if len(password) < 8 {
		return false, errors.New("ADMIN_PASSWORD must be at least 8 characters")
	}

	passwordHash, err := libs.HashPassword(password)
	if err != nil {
		return false, fmt.Errorf("hash admin password: %w", err)
	}

	created, err := repository.CreateUserIfNotExists(email, passwordHash)
	if err != nil {
		return false, fmt.Errorf("create admin user: %w", err)
	}
	return created, nil
}
