package main

import (
	"Sentinel/config"
	"Sentinel/internal/core/domain"
	"Sentinel/internal/database"
	"Sentinel/pkg/logger"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	gormlogger "gorm.io/gorm/logger"
)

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

	// 4. Setup Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	// Block until signal is received
	<-quit
	logger.Info("Shutting down server...")

	// Close database connection
	if err := sqlDB.Close(); err != nil {
		logger.Error("Error closing database connection", zap.Error(err))
	}

	logger.Info("Server exited successfully")
}
