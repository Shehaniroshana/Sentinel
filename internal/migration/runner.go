package migration

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Migration struct {
	ID        uint      `gorm:"primaryKey"`
	Version   string    `gorm:"uniqueIndex;size:255;not null"`
	AppliedAt time.Time `gorm:"not null"`
}

type MigrationRunner struct {
	db  *gorm.DB
	dir string
}

func NewMigrationRunner(db *gorm.DB, migrationDir string) *MigrationRunner {
	return &MigrationRunner{
		db:  db,
		dir: migrationDir,
	}
}

func (mr *MigrationRunner) createMigrationsTable() error {
	return mr.db.AutoMigrate(&Migration{})
}

func (mr *MigrationRunner) getAppliedMigrations() (map[string]bool, error) {
	var migrations []Migration
	if err := mr.db.Find(&migrations).Error; err != nil {
		return nil, fmt.Errorf("failed to get applied migrations: %w", err)
	}

	applied := make(map[string]bool)
	for _, m := range migrations {
		applied[m.Version] = true
	}
	return applied, nil
}

func (mr *MigrationRunner) getAppliedMigrationsCount() (int64, error) {
	var count int64
	if err := mr.db.Model(&Migration{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count applied migrations: %w", err)
	}
	return count, nil
}

func (mr *MigrationRunner) getPendingMigrations() ([]string, error) {
	// Get applied migrations
	applied, err := mr.getAppliedMigrations()
	if err != nil {
		return nil, err
	}

	// Get all migration files
	migrationFiles, err := mr.getMigrationFiles()
	if err != nil {
		return nil, err
	}

	var pending []string
	for _, filename := range migrationFiles {
		version := strings.TrimSuffix(filename, ".up.sql")
		if !applied[version] {
			pending = append(pending, filename)
		}
	}

	return pending, nil
}

func (mr *MigrationRunner) HasPendingMigrations() (bool, int, error) {
	pending, err := mr.getPendingMigrations()
	if err != nil {
		return false, 0, err
	}
	return len(pending) > 0, len(pending), nil
}

func (mr *MigrationRunner) getMigrationFiles() ([]string, error) {
	files, err := os.ReadDir(mr.dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read migration directory: %w", err)
	}

	var upFiles []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".up.sql") {
			upFiles = append(upFiles, file.Name())
		}
	}

	sort.Strings(upFiles)
	return upFiles, nil
}

func (mr *MigrationRunner) executeMigration(filename string) error {
	filePath := filepath.Join(mr.dir, filename)
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read migration file %s: %w", filename, err)
	}

	// Execute the migration
	if err := mr.db.Exec(string(content)).Error; err != nil {
		return fmt.Errorf("failed to execute migration %s: %w", filename, err)
	}

	// Record the migration as applied
	version := strings.TrimSuffix(filename, ".up.sql")
	migration := Migration{
		Version:   version,
		AppliedAt: time.Now(),
	}

	if err := mr.db.Create(&migration).Error; err != nil {
		return fmt.Errorf("failed to record migration %s: %w", version, err)
	}

	return nil
}

func (mr *MigrationRunner) RunMigrations() error {
	// Create migrations table if it doesn't exist
	if err := mr.createMigrationsTable(); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Check for pending migrations
	hasPending, pendingCount, err := mr.HasPendingMigrations()
	if err != nil {
		return fmt.Errorf("failed to check pending migrations: %w", err)
	}

	if !hasPending {
		zap.L().Info("Database is up to date - no new migrations to run")
		return nil
	}

	// Get applied migrations count for logging
	appliedCount, err := mr.getAppliedMigrationsCount()
	if err != nil {
		return fmt.Errorf("failed to get applied migrations count: %w", err)
	}

	zap.L().Info("Starting database migration",
		zap.Int64("applied_migrations", appliedCount),
		zap.Int("pending_migrations", pendingCount))

	// Get pending migrations
	pendingMigrations, err := mr.getPendingMigrations()
	if err != nil {
		return err
	}

	var executed int
	for _, filename := range pendingMigrations {
		zap.L().Info("Executing migration", zap.String("file", filename))
		if err := mr.executeMigration(filename); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
		executed++
	}

	// Final status
	finalCount, _ := mr.getAppliedMigrationsCount()
	zap.L().Info("Database migration completed",
		zap.Int("executed", executed),
		zap.Int64("total_applied", finalCount))

	return nil
}

func (mr *MigrationRunner) AutoMigrate() error {
	zap.L().Info("Checking for database migrations...")
	return mr.RunMigrations()
}

func (mr *MigrationRunner) GetMigrationStatus() (map[string]interface{}, error) {
	// Create migrations table if it doesn't exist
	if err := mr.createMigrationsTable(); err != nil {
		return nil, fmt.Errorf("failed to create migrations table: %w", err)
	}

	// Get applied migrations count
	appliedCount, err := mr.getAppliedMigrationsCount()
	if err != nil {
		return nil, err
	}

	// Get migration files count
	migrationFiles, err := mr.getMigrationFiles()
	if err != nil {
		return nil, err
	}
	totalFiles := len(migrationFiles)

	// Get pending migrations
	pending, err := mr.getPendingMigrations()
	if err != nil {
		return nil, err
	}

	// Get applied migrations list
	var appliedMigrations []Migration
	if err := mr.db.Order("applied_at ASC").Find(&appliedMigrations).Error; err != nil {
		return nil, fmt.Errorf("failed to get applied migrations list: %w", err)
	}

	status := map[string]interface{}{
		"total_migration_files": totalFiles,
		"applied_migrations":    appliedCount,
		"pending_migrations":    len(pending),
		"is_up_to_date":         len(pending) == 0,
		"applied_list":          appliedMigrations,
		"pending_list":          pending,
	}

	return status, nil
}

func (mr *MigrationRunner) RollbackMigration(version string) error {
	// Check if migration is applied
	var migration Migration
	if err := mr.db.Where("version = ?", version).First(&migration).Error; err != nil {
		return fmt.Errorf("migration %s not found or not applied: %w", version, err)
	}

	// Execute down migration
	downFile := filepath.Join(mr.dir, version+".down.sql")
	content, err := os.ReadFile(downFile)
	if err != nil {
		return fmt.Errorf("failed to read down migration file %s: %w", downFile, err)
	}

	if err := mr.db.Exec(string(content)).Error; err != nil {
		return fmt.Errorf("failed to execute down migration %s: %w", version, err)
	}

	// Remove from migrations table
	if err := mr.db.Delete(&migration).Error; err != nil {
		return fmt.Errorf("failed to remove migration record %s: %w", version, err)
	}

	zap.L().Info("Rollback completed", zap.String("version", version))
	return nil
}
