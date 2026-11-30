package user

import (
	repo "manufacturing-api/internal/platform/repositories"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RouteRegister(api *echo.Group, db *gorm.DB) {
	userRepo := repo.NewRepo(db)
	userService := NewUserService(*userRepo)
	userHandler := NewUserHandler(userService)

	auth := api.Group("/auth")
	auth.POST("/login", userHandler.Login)
}
