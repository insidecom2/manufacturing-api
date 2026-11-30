package products

import (
	"manufacturing-api/internal/platform/middleware"
	repo "manufacturing-api/internal/platform/repositories"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RouteRegister(api *echo.Group, db *gorm.DB) {
	productRepo := repo.NewProductRepo(db)
	productService := NewProductService(productRepo)
	productHandler := NewProductHandler(productService)

	products := api.Group("/products", middleware.JWTAuth())
	products.POST("", productHandler.Create)
	products.GET("", productHandler.List)
	products.GET("/:id", productHandler.Get)
	products.PATCH("/:id", productHandler.Update)
	products.DELETE("/:id", productHandler.Delete)
}
