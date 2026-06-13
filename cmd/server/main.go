package main

import (
	"fmt"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/yourusername/age-calculator/internal/db"
	"github.com/yourusername/age-calculator/internal/handler"
	"github.com/yourusername/age-calculator/internal/logger"
	"github.com/yourusername/age-calculator/internal/middleware"
	"github.com/yourusername/age-calculator/internal/repository"
	"github.com/yourusername/age-calculator/internal/routes"
	"github.com/yourusername/age-calculator/internal/service"
	"go.uber.org/zap"
)

func main() {
	// Initialize logger
	if err := logger.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("starting age calculator server")

	// Get database DSN from environment or use default
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://user:password@localhost:5432/age_calculator?sslmode=disable"
		logger.Warn("DATABASE_URL not set, using default", zap.String("dsn", dsn))
	}

	// Connect to database
	database, err := db.NewConnection(dsn)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close(database)

	logger.Info("database connected successfully")

	// Initialize repositories
	userRepo := repository.NewPostgresUserRepository(database)

	// Initialize services
	userService := service.NewDefaultUserService(userRepo)

	// Initialize validator
	validate := validator.New()

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService, validate)

	// Create Fiber app
	app := fiber.New(fiber.Config{
		AppName: "Age Calculator API",
	})

	// Register middleware
	app.Use(middleware.RequestIDMiddleware)
	app.Use(middleware.LoggingMiddleware)
	app.Use(middleware.RecoveryMiddleware)
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Accept,Content-Type,X-Request-ID",
	}))

	// Register routes
	routes.RegisterRoutes(app, userHandler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	logger.Info("server listening", zap.String("port", port))

	if err := app.Listen(":" + port); err != nil {
		logger.Fatal("failed to start server", zap.Error(err))
	}
}
