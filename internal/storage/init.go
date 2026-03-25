package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dmankovsky/incident-triage-assistant/internal/config"
)

// InitStorage initializes storage based on configuration
func InitStorage(cfg *config.StorageConfig) (Storage, error) {
	switch cfg.Type {
	case "sqlite":
		return initSQLite(cfg)
	case "postgres":
		return nil, fmt.Errorf("PostgreSQL storage not yet implemented")
	default:
		return nil, fmt.Errorf("unknown storage type: %s", cfg.Type)
	}
}

// initSQLite initializes SQLite storage
func initSQLite(cfg *config.StorageConfig) (*SQLiteStorage, error) {
	dbPath := cfg.SQLitePath
	if dbPath == "" {
		dbPath = "./data/incidents.db"
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Create storage
	storage, err := NewSQLiteStorage(dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create SQLite storage: %w", err)
	}

	// Run migrations
	if err := RunMigrations(storage, "./internal/storage/migrations"); err != nil {
		storage.Close()
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	// Verify health
	if err := storage.HealthCheck(context.Background()); err != nil {
		storage.Close()
		return nil, fmt.Errorf("storage health check failed: %w", err)
	}

	return storage, nil
}

// RunMigrations runs database migrations
func RunMigrations(storage *SQLiteStorage, migrationsDir string) error {
	// Read migration files
	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".sql" {
			continue
		}

		migrationPath := filepath.Join(migrationsDir, file.Name())

		// Read migration file
		content, err := os.ReadFile(migrationPath)
		if err != nil {
			return fmt.Errorf("failed to read migration %s: %w", file.Name(), err)
		}

		// Execute migration
		_, err = storage.db.Exec(string(content))
		if err != nil {
			return fmt.Errorf("failed to execute migration %s: %w", file.Name(), err)
		}
	}

	return nil
}

// MustInitStorage initializes storage and panics on error
func MustInitStorage(cfg *config.StorageConfig) Storage {
	storage, err := InitStorage(cfg)
	if err != nil {
		panic(fmt.Sprintf("failed to initialize storage: %v", err))
	}
	return storage
}
