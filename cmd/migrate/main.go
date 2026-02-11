package main

import (
	"Sentinel/config"
	"Sentinel/internal/database"
	"Sentinel/internal/migration"
	"Sentinel/pkg/logger"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"go.uber.org/zap"
	gormlogger "gorm.io/gorm/logger"
)

func main() {
	var (
		action  = flag.String("action", "", "Action to perform: up, down, create")
		version = flag.String("version", "", "Migration version (for down action)")
		name    = flag.String("name", "", "Migration name (for create action)")
	)
	flag.Parse()

	if *action == "" {
		fmt.Println("Usage:")
		fmt.Println("  go run cmd/migrate/main.go -action=up")
		fmt.Println("  go run cmd/migrate/main.go -action=down -version=001_create_users")
		fmt.Println("  go run cmd/migrate/main.go -action=create -name=add_user_avatar")
		fmt.Println("  go run cmd/migrate/main.go -action=status")
		os.Exit(1)
	}

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Initialize Logger
	logger.Init(cfg.App.Environment)

	// Connect to Database
	dbConfig := database.Config{
		DSN:      cfg.GetDatabaseDSN(),
		MaxConns: cfg.Database.MaxConns,
		MinConns: cfg.Database.MinConns,
		LogLevel: gormlogger.Warn, // Less verbose for migrations
	}

	db, err := database.Connect(dbConfig)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		logger.Fatal("Failed to get DB instance", zap.Error(err))
	}
	defer sqlDB.Close()

	migrationRunner := migration.NewMigrationRunner(db, "migrations")

	switch *action {
	case "up":
		if err := migrationRunner.RunMigrations(); err != nil {
			logger.Fatal("Failed to run migrations", zap.Error(err))
		}
	case "down":
		if *version == "" {
			logger.Fatal("Version is required for down action")
		}
		if err := migrationRunner.RollbackMigration(*version); err != nil {
			logger.Fatal("Failed to rollback migration", zap.Error(err))
		}
	case "create":
		if *name == "" {
			logger.Fatal("Name is required for create action")
		}
		if err := createMigrationFiles(*name); err != nil {
			logger.Fatal("Failed to create migration files", zap.Error(err))
		}
	case "status":
		status, err := migrationRunner.GetMigrationStatus()
		if err != nil {
			logger.Fatal("Failed to get migration status", zap.Error(err))
		}
		printMigrationStatus(status)
	default:
		logger.Fatal("Unknown action", zap.String("action", *action))
	}
}

func createMigrationFiles(name string) error {
	timestamp := time.Now().Format("20060102150405")
	filename := fmt.Sprintf("%s_%s", timestamp, name)

	upFile := fmt.Sprintf("migrations/%s.up.sql", filename)
	downFile := fmt.Sprintf("migrations/%s.down.sql", filename)

	upContent := fmt.Sprintf(`-- Migration: %s (up)
-- Add your SQL statements here

`, name)

	downContent := fmt.Sprintf(`-- Migration: %s (down)
-- Add your rollback SQL statements here

`, name)

	if err := os.WriteFile(upFile, []byte(upContent), 0644); err != nil {
		return fmt.Errorf("failed to create up migration file: %w", err)
	}

	if err := os.WriteFile(downFile, []byte(downContent), 0644); err != nil {
		return fmt.Errorf("failed to create down migration file: %w", err)
	}

	fmt.Printf("Created migration files:\n")
	fmt.Printf("  %s\n", upFile)
	fmt.Printf("  %s\n", downFile)

	return nil
}

func printMigrationStatus(status map[string]interface{}) {
	fmt.Println("📊 Migration Status")
	fmt.Println("==================")

	totalFiles := status["total_migration_files"].(int)
	appliedCount := status["applied_migrations"].(int64)
	pendingCount := status["pending_migrations"].(int)
	isUpToDate := status["is_up_to_date"].(bool)

	fmt.Printf("Total migration files: %d\n", totalFiles)
	fmt.Printf("Applied migrations: %d\n", appliedCount)
	fmt.Printf("Pending migrations: %d\n", pendingCount)

	if isUpToDate {
		fmt.Println("✅ Database is up to date")
	} else {
		fmt.Println("⚠️  Database needs migration")
	}

	fmt.Println()

	// Show applied migrations
	if appliedMigrations, ok := status["applied_list"].([]migration.Migration); ok && len(appliedMigrations) > 0 {
		fmt.Println("✅ Applied Migrations:")
		for _, m := range appliedMigrations {
			fmt.Printf("  - %s (applied: %s)\n", m.Version, m.AppliedAt.Format("2006-01-02 15:04:05"))
		}
		fmt.Println()
	}

	// Show pending migrations
	if pendingMigrations, ok := status["pending_list"].([]string); ok && len(pendingMigrations) > 0 {
		fmt.Println("⏳ Pending Migrations:")
		for _, filename := range pendingMigrations {
			fmt.Printf("  - %s\n", filename)
		}
		fmt.Println()
		fmt.Println("Run 'go run cmd/migrate/main.go -action=up' to apply pending migrations")
	}
}
