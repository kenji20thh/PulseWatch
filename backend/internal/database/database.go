package database

import (
	"time"

	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Connect(url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		Logger:         logger.Default.LogMode(logger.Warn),
		TranslateError: true, // maps driver errors to gorm.ErrDuplicatedKey etc.
	})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	return db, sqlDB.Ping()
}

// Migrate uses AutoMigrate for now; switch to versioned migrations before production (Phase 7).
func Migrate(db *gorm.DB) error {
	// Accounts created before email verification existed stay verified.
	backfill := db.Migrator().HasTable(&models.User{}) && !db.Migrator().HasColumn(&models.User{}, "EmailVerified")
	if err := db.AutoMigrate(&models.User{}, &models.Monitor{}, &models.CheckResult{},
		&models.Incident{}, &models.IncidentUpdate{},
		&models.EmailNotification{},
		&models.APIKey{}, &models.StatusPage{},
		&models.Server{}, &models.ServerMetric{}); err != nil {
		return err
	}
	if backfill {
		if err := db.Exec(`UPDATE users SET email_verified = true`).Error; err != nil {
			return err
		}
	}
	// Guarantees at most one active incident per monitor, even under concurrency.
	return db.Exec(`CREATE UNIQUE INDEX IF NOT EXISTS idx_incidents_one_active ON incidents (monitor_id) WHERE status = 'active'`).Error
}
