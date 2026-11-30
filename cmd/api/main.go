package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"time"

	"manufacturing-api/config"
	order "manufacturing-api/internal/modules/orders"
	"manufacturing-api/internal/modules/products"
	"manufacturing-api/internal/modules/user"
	"manufacturing-api/internal/modules/workers"
	repo "manufacturing-api/internal/platform/repositories"
	"manufacturing-api/internal/platform/validator"
	"manufacturing-api/internal/utils"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/lmittmann/tint"
)

func main() {
	setupLogger()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := godotenv.Load(); err != nil {
		slog.Warn("No .env file found; using system environment")
	}

	cfg := setupConfig()
	db, err := connectDB(cfg)
	if err != nil {
		slog.Error("Cannot connect Database.", "error", err)
		os.Exit(1)
	}
	slog.Info("Connected Database !!!")

	e := setupServer(db)
	workerPool := workers.NewWorkerPool(
		repo.NewWorkerRepo(db),
		cfg.Workers.Worker,
		time.Duration(cfg.Workers.WorkTimeout*float64(time.Second)),
		slog.Default(),
	)
	workerPool.Start(ctx)

	if err := startServer(ctx, e); err != nil {
		slog.Error("API server stopped with an error", "error", err)
	}
	stop()
	workerPool.Wait()
}

func setupServer(db *gorm.DB) *echo.Echo {
	e := echo.New()
	e.Validator = validator.New()

	e.Logger = slog.New(tint.NewTextHandler(os.Stderr, &tint.Options{
		Level: slog.LevelInfo,
	}))

	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	api := e.Group("/api/v1")
	api.GET("/health", func(c *echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "OK"})
	})

	user.RouteRegister(api, db)
	products.RouteRegister(api, db)
	order.RouteRegister(api, db)

	return e
}

func startServer(ctx context.Context, e *echo.Echo) error {
	port := getEnv("PORT", "8080")
	server := &http.Server{
		Addr:    ":" + port,
		Handler: e,
	}
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown API server: %w", err)
		}
		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}

func connectDB(cfg *config.Configs) (*gorm.DB, error) {

	db, err := gorm.Open(postgres.Open(cfg.DatabaseUrl), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql connection: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.ApiTimeout)*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)

	return db, nil
}
func setupLogger() {
	logger := slog.New(tint.NewTextHandler(os.Stderr, &tint.Options{
		Level:      slog.LevelInfo,
		AddSource:  true,
		TimeFormat: time.DateTime,
	}))
	slog.SetDefault(logger)
}

func setupConfig() *config.Configs {
	dbUrl := getEnv("DATABASE_URL", "")
	if dbUrl == "" {
		slog.Error("Config database url notfound")
	}

	worker, err := utils.StrToInt(getEnv("WORKER", "3"))
	if err != nil {
		slog.Error("Config WORKER notfound")
	}

	workerTimeout, err := utils.StrtoFloat(getEnv("WORKER_TIMEOUT", "5"))
	if err != nil {
		slog.Error("Config WORKER_TIMEOUT notfound")
	}

	apiTimeout, err := utils.StrToInt(getEnv("API_TIMEOUT", "10"))
	if err != nil {
		slog.Error("Config API_TIMEOUT notfound")
	}

	return &config.Configs{
		DatabaseUrl: dbUrl,
		Workers: config.Workers{
			Worker:      worker,
			WorkTimeout: workerTimeout,
		},
		ApiTimeout: apiTimeout,
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
