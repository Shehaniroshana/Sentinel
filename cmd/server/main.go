package main

import (
	"Sentinel/config"
	_ "Sentinel/docs" // Import generated docs
	httpHandler "Sentinel/internal/adapters/handler/http"
	"Sentinel/internal/adapters/repository"
	"Sentinel/internal/adapters/service"
	"Sentinel/internal/core/domain"
	"Sentinel/internal/database"
	"Sentinel/pkg/logger"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	gormlogger "gorm.io/gorm/logger"
)

// @title Sentinel Auth API
// @version 1.0
// @description Enterprise Authentication Service
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// 1. Load Configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Initialize Logger
	logger.Init(cfg.App.Environment)
	logger.Info("Starting Sentinel Auth Service", zap.String("env", cfg.App.Environment))

	// 3. Connect to Database
	dbConfig := database.Config{
		DSN:      cfg.GetDatabaseDSN(),
		MaxConns: cfg.Database.MaxConns,
		MinConns: cfg.Database.MinConns,
		LogLevel: gormlogger.Info, // You might want to map string to gormlogger.LogLevel
	}

	db, err := database.Connect(dbConfig)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Verify connection
	sqlDB, err := db.DB()
	if err != nil {
		logger.Fatal("Failed to get DB instance", zap.Error(err))
	}
	if err := sqlDB.Ping(); err != nil {
		logger.Fatal("Database ping failed", zap.Error(err))
	}
	logger.Info("Database connected successfully")

	// 3.5 Auto-Migrate (For now, use proper migrations in prod)
	err = db.AutoMigrate(&domain.User{}, &domain.RefreshToken{})
	if err != nil {
		logger.Fatal("Database migration failed", zap.Error(err))
	}
	logger.Info("Database migration completed")

	// 4. Initialize Core Components (Clean Arch Wiring)
	// Repositories
	userRepo := repository.NewUserRepository(db)
	tokenRepo := repository.NewTokenRepository(db)

	// Services
	passwordSvc := service.NewPasswordService()
	tokenSvc := service.NewTokenService(cfg)
	authSvc := service.NewAuthService(userRepo, tokenRepo, passwordSvc, tokenSvc)

	// Handlers
	authHandler := httpHandler.NewAuthHandler(authSvc)

	// Router
	router := httpHandler.NewRouter(authHandler, tokenSvc)

	// 5. Start Server
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	go func() {
		logger.Info("Starting HTTP Server", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("HTTP server failed", zap.Error(err))
		}
	}()

	// 6. Setup Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Block until signal is received
	<-quit
	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	// Close database connection
	if err := sqlDB.Close(); err != nil {
		logger.Error("Error closing database connection", zap.Error(err))
	}

	logger.Info("Server exited successfully")
}
