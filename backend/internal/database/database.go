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
	return db.AutoMigrate(&models.User{}, &models.Monitor{}, &models.CheckResult{})
}
