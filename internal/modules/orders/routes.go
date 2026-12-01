package order

import (
	"manufacturing-api/internal/platform/middleware"
	repo "manufacturing-api/internal/platform/repositories"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RouteRegister(api *echo.Group, db *gorm.DB) {
	orderRepo := repo.NewOrderRepo(db)
	orderService := NewOrderService(orderRepo)
	orderHandler := NewOrderHandler(orderService)

	orders := api.Group("/orders", middleware.JWTAuth())
	orders.POST("", orderHandler.Create)
	orders.GET("", orderHandler.List)
	orders.GET("/:id", orderHandler.Get)
}
