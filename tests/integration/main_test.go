package integration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"testAvito/pkg/db"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
)

var (
	testDB     *db.Database
	testConfig db.Config
)

func TestMain(m *testing.M) {
	testConfig = db.Config{
		Username: getEnv("POSTGRES_USER", "postgres"),
		Password: getEnv("POSTGRES_PASSWORD", "postgres"),
		Host:     getEnv("POSTGRES_HOST", "localhost"),
		Port:     getEnv("POSTGRES_PORT", "5432"),
		DbName:   getEnv("POSTGRES_DB_TEST", "postgres_test"),
	}

	var err error

	adminConfig := testConfig
	adminConfig.DbName = "postgres"
	adminDB, err := db.New(adminConfig)
	if err != nil {
		fmt.Printf("Failed to connect to admin DB: %v\n", err)
		os.Exit(1)
	}
	defer adminDB.Close()

	createTestDB(adminDB.Pool)

	testDB, err = db.New(testConfig)
	if err != nil {
		fmt.Printf("Failed to connect to test DB: %v\n", err)
		os.Exit(1)
	}

	if err := runMigrations(); err != nil {
		fmt.Printf("Failed to run migrations: %v\n", err)
		testDB.Close()
		os.Exit(1)
	}

	code := m.Run()

	cleanupDB()
	testDB.Close()

	os.Exit(code)
}

func findProjectRoot(startDir string) string {
	dir := startDir
	for {
		goModPath := filepath.Join(dir, "go.mod")
		if _, err := os.Stat(goModPath); err == nil {
			return dir
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func createTestDB(pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exists bool
	err := pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)",
		testConfig.DbName).Scan(&exists)

	if err != nil {
		fmt.Printf("Failed to check DB existence: %v\n", err)
		return
	}

	if !exists {
		_, err = pool.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s", testConfig.DbName))
		if err != nil {
			fmt.Printf("Failed to create test DB: %v\n", err)
		}
	}
}

func runMigrations() error {
	var migrationsPath string
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	projectRoot := findProjectRoot(wd)
	if projectRoot == "" {
		return fmt.Errorf("failed to find project root (go.mod not found). Current dir: %s", wd) //nolint:err113 // dynamic error with context is needed
	}

	migrationsPath = filepath.Join(projectRoot, "migrations")
	if _, err := os.Stat(migrationsPath); os.IsNotExist(err) {
		return fmt.Errorf("migrations directory not found at: %s", migrationsPath) //nolint:err113 // dynamic error with path is needed
	}

	absPath, err := filepath.Abs(migrationsPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	normalizedPath := filepath.ToSlash(absPath)

	var sourceURL string
	if runtime.GOOS == "windows" {
		sourceURL = fmt.Sprintf("file://%s", normalizedPath)
	} else {
		sourceURL = fmt.Sprintf("file:///%s", normalizedPath)
	}

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		testConfig.Username,
		testConfig.Password,
		testConfig.Host,
		testConfig.Port,
		testConfig.DbName)

	sqlDB, err := sql.Open("postgres", dbURL)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer func() {
		if closeErr := sqlDB.Close(); closeErr != nil {
			fmt.Printf("Error closing database connection: %v\n", closeErr)
		}
	}()

	driver, err := postgres.WithInstance(sqlDB, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create postgres driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(sourceURL, "postgres", driver)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer func() {
		sourceErr, dbErr := m.Close()
		if sourceErr != nil {
			fmt.Printf("Error closing migrate source: %v\n", sourceErr)
		}
		if dbErr != nil {
			fmt.Printf("Error closing migrate database: %v\n", dbErr)
		}
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

func cleanupDB() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tables := []string{"pull_requests", "users", "teams"}
	for _, table := range tables {
		_, err := testDB.Pool.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s RESTART IDENTITY CASCADE", table))
		if err != nil {
			fmt.Printf("Failed to truncate %s: %v\n", table, err)
		}
	}
}
