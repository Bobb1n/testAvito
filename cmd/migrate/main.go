package main

import (
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	appconfig "testAvito/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
)

var (
	ErrMigrationsDirNotFound = errors.New("migrations directory not found")
)

type Config struct {
	Username string
	Password string
	Host     string
	Port     string
	DbName   string
}

func createDatabaseIfNotExists(dbConfig Config) error {
	defaultDSN := fmt.Sprintf("postgres://%v:%v@%v:%v/postgres?sslmode=disable",
		dbConfig.Username, dbConfig.Password, dbConfig.Host, dbConfig.Port)

	sqlDB, err := sql.Open("postgres", defaultDSN)
	if err != nil {
		return fmt.Errorf("failed to connect to postgres database: %w", err)
	}
	defer func() {
		if closeErr := sqlDB.Close(); closeErr != nil {
			log.Printf("Error closing database connection: %v", closeErr)
		}
	}()

	var exists int
	checkQuery := "SELECT 1 FROM pg_database WHERE datname = $1"
	err = sqlDB.QueryRow(checkQuery, dbConfig.DbName).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		createQuery := "CREATE DATABASE " + dbConfig.DbName
		_, err = sqlDB.Exec(createQuery)
		if err != nil {
			return fmt.Errorf("failed to create database: %w", err)
		}
		log.Printf("Database '%s' created successfully", dbConfig.DbName)
	} else if err != nil {
		return fmt.Errorf("failed to check database existence: %w", err)
	}

	return nil
}

func validateMigrationsPath(migrationsPath string) error {
	absPath, err := filepath.Abs(migrationsPath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	wd, _ := os.Getwd()
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("%w: %s (working dir: %s)", ErrMigrationsDirNotFound, absPath, wd)
	}

	return nil
}

func main() {
	var migrationsPath string
	var command string
	var createDB bool

	flag.StringVar(&migrationsPath, "path", "./migrations", "path to migrations directory")
	flag.StringVar(&command, "command", "up", "migration command: up, down, version")
	flag.BoolVar(&createDB, "create-db", false, "create database if it does not exist")
	flag.Parse()

	cfg, err := appconfig.ParseConfigFromEnv()
	if err != nil {
		log.Fatalf("Failed to parse config: %v", err)
	}

	dbConfig := Config{
		Username: cfg.DB.Username,
		Password: cfg.DB.Password,
		Host:     cfg.DB.Host,
		Port:     cfg.DB.Port,
		DbName:   cfg.DB.DbName,
	}

	if err := validateMigrationsPath(migrationsPath); err != nil {
		log.Fatalf("Migration path validation failed: %v", err)
	}

	if createDB {
		if err := createDatabaseIfNotExists(dbConfig); err != nil {
			log.Fatalf("Failed to create database: %v", err)
		}
	}

	absPath, err := filepath.Abs(migrationsPath)
	if err != nil {
		log.Fatalf("Failed to get absolute path: %v", err)
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbConfig.Username,
		dbConfig.Password,
		dbConfig.Host,
		dbConfig.Port,
		dbConfig.DbName,
	)

	m, err := migrate.New(
		fmt.Sprintf("file://%s", absPath),
		dsn,
	)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer func() {
		_, closeErr := m.Close()
		if closeErr != nil {
			log.Printf("Error closing migrate instance: %v", closeErr)
		}
	}()

	switch command {
	case "up":
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("Failed to apply migrations: %v", err)
		}
		log.Println("Migrations applied successfully!")

	case "down":
		if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			log.Fatalf("Failed to rollback migrations: %v", err)
		}
		log.Println("Migrations rolled back successfully!")

	case "version":
		version, dirty, err := m.Version()
		if err != nil {
			log.Fatalf("Failed to get version: %v", err)
		}
		log.Printf("Current version: %d, Dirty: %v", version, dirty)

	default:
		log.Printf("Unknown command: %s", command)
		log.Println("Available commands: up, down, version")
		os.Exit(1)
	}
}
