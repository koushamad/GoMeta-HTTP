package provider

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

// InitDatabase initializes the database connection
func InitDatabase(config *Config) (*sql.DB, error) {
	// Open database connection
	db, err := sql.Open(config.Database.Dialect, config.Database.DSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	if config.Database.MaxOpenConns > 0 {
		db.SetMaxOpenConns(config.Database.MaxOpenConns)
	}
	if config.Database.MaxIdleConns > 0 {
		db.SetMaxIdleConns(config.Database.MaxIdleConns)
	}
	if lifetime, err := config.Database.GetConnMaxLifetime(); err == nil && lifetime > 0 {
		db.SetConnMaxLifetime(lifetime)
	}

	log.Printf("Database connected: %s", config.Database.Dialect)

	return db, nil
}
