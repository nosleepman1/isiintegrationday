package database

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"isiintegrationday/internal/config"
)

//go:embed schema.sql
var schemaSQL string

// Open connects to PostgreSQL, configures the pool, applies schema migrations, and seeds initial data.
func Open(cfg config.Config) (*sql.DB, error) {
	if err := ensureUploadDirs(cfg.UploadDir); err != nil {
		return nil, err
	}

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	if _, err := db.ExecContext(ctx, schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply postgres schema: %w", err)
	}

	if err := seedDefaults(ctx, db, cfg); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("seed defaults: %w", err)
	}

	return db, nil
}

func ensureUploadDirs(uploadDir string) error {
	for _, sub := range []string{"avatars", "proofs"} {
		if err := os.MkdirAll(filepath.Join(uploadDir, sub), 0o755); err != nil {
			return fmt.Errorf("create upload dir %s: %w", sub, err)
		}
	}
	return nil
}
