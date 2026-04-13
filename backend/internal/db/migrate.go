package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/lib/pq"
)

func RunMigrations(databaseURL string, migrationsDir string) error {
	fileURL, err := toFileURL(migrationsDir)
	if err != nil {
		return err
	}

	migrator, err := migrate.New(fileURL, databaseURL)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}
	defer func() {
		_, _ = migrator.Close()
	}()

	if err := migrator.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("run migrations up: %w", err)
	}

	return nil
}

func RunSeedFile(databaseURL string, seedFile string) error {
	seedSQL, err := os.ReadFile(seedFile)
	if err != nil {
		return fmt.Errorf("read seed file: %w", err)
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return fmt.Errorf("open sql db: %w", err)
	}
	defer db.Close()

	if _, err := db.Exec(string(seedSQL)); err != nil {
		return fmt.Errorf("run seed file: %w", err)
	}

	return nil
}

func toFileURL(migrationsDir string) (string, error) {
	absPath, err := filepath.Abs(migrationsDir)
	if err != nil {
		return "", fmt.Errorf("resolve migrations path: %w", err)
	}

	normalized := filepath.ToSlash(absPath)
	if strings.HasPrefix(normalized, "/") {
		return "file://" + normalized, nil
	}

	return "file:///" + normalized, nil
}
