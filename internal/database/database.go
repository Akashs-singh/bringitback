package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/bringitback/backend/internal/models"
)

// Connect opens a GORM connection to PostgreSQL. Traffic on this product is
// expected to be low (tags are only hit when something is lost/found), so a
// single Postgres instance with a modest connection pool is sufficient —
// deliberately no Redis, no read replicas, no connection poolers.
func Connect(dsn string, isProduction bool) (*gorm.DB, error) {
	logLevel := logger.Info
	if isProduction {
		logLevel = logger.Warn
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:         logger.Default.LogMode(logLevel),
		TranslateError: true,
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("connecting to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("getting underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}

// AutoMigrate keeps the schema in sync with the model structs. This is
// fine for a low-complexity product like this one; if the schema needs to
// evolve more carefully later (e.g. backfills, zero-downtime column
// changes), swap this for a proper migration tool (golang-migrate, atlas).
func AutoMigrate(db *gorm.DB) error {
	log.Println("running auto-migration...")
	return db.AutoMigrate(
		&models.User{},
		&models.Tag{},
		&models.TagScanEvent{},
		&models.TagContactRequest{},
		&models.Notification{},
	)
}
