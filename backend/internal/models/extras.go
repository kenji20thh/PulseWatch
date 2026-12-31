package models

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
)

type APIKey struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID       uuid.UUID `gorm:"type:uuid;not null;index" json:"-"`
	Name         string    `json:"name"`
	Hash         string    `gorm:"uniqueIndex;not null" json:"-"`
	TokenVersion int       `json:"-"` // a password change or reset voids older keys
	CreatedAt    time.Time `json:"created_at"`
}

type StatusPage struct {
	ID         uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID     uuid.UUID `gorm:"type:uuid;not null;index" json:"-"`
	Title      string    `json:"title"`
	Slug       string    `gorm:"uniqueIndex;not null" json:"slug"`
	MonitorIDs []string  `gorm:"serializer:json" json:"monitor_ids"`
}

func HashKey(k string) string {
	s := sha256.Sum256([]byte(k))
	return hex.EncodeToString(s[:])
}
