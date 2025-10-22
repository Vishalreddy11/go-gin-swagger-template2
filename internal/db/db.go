package db

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"go-gin-swagger-template/internal/models"
)

var DB *gorm.DB
var Connected bool // ✅ tells handlers whether DB is usable

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func InitDB() error {
	dsn := os.Getenv("db_dsn")
	if dsn == "" {
		dbHost := getenv("db_host", "localhost")
		dbPort := getenv("db_port", "5432")
		dbUser := os.Getenv("db_user")
		dbPass := os.Getenv("db_pass")
		dbName := os.Getenv("db_name")

		if dbUser == "" || dbName == "" {
			return fmt.Errorf("missing required env vars: db_user or db_name")
		}

		dsn = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
			dbHost, dbUser, dbPass, dbName, dbPort,
		)
	}

	gdb, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		Connected = false
		return fmt.Errorf("failed to open DB connection: %w", err)
	}
	DB = gdb

	sqlDB, err := DB.DB()
	if err != nil {
		Connected = false
		return fmt.Errorf("failed to get DB handle: %w", err)
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		Connected = false
		return fmt.Errorf("failed to ping database: %w", err)
	}

	if !DB.Migrator().HasTable(&models.User{}) {
		log.Println("🆕 'users' table not found — creating via AutoMigrate...")
		if err := DB.AutoMigrate(&models.User{}); err != nil {
			Connected = false
			return fmt.Errorf("auto-migrate: %w", err)
		}
	} else {
		log.Println("✅ 'users' table already exists — skipping AutoMigrate")
	}

	log.Printf("✅ connected to Postgres database '%s' successfully", os.Getenv("db_name"))
	Connected = true
	return nil
}
