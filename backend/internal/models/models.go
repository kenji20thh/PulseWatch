package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	RoleUser  = "user"
	RoleAdmin = "admin" // platform administrator (Phase 7 admin dashboard)
)

const (
	StatusPending  = "pending"
	StatusUp       = "up"
	StatusDegraded = "degraded"
	StatusDown     = "down"
	StatusPaused   = "paused"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	Email        string    `gorm:"uniqueIndex;not null" json:"email"`
	Name         string    `gorm:"not null" json:"name"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Role         string    `gorm:"not null;default:user" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Monitor struct {
	ID               uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID           uuid.UUID `gorm:"type:uuid;not null;index" json:"-"`
	Name             string    `gorm:"not null" json:"name"`
	URL              string    `gorm:"not null" json:"url"`
	Method           string    `gorm:"not null;default:GET" json:"method"`
	Headers          string    `gorm:"type:jsonb;not null;default:'{}'" json:"headers"` // JSON object string
	Body             string    `json:"body"`
	ExpectedStatus   string    `gorm:"not null;default:200-299" json:"expected_status"` // e.g. "200-299" or "200,204"
	TimeoutSeconds   int       `gorm:"not null;default:10" json:"timeout_seconds"`
	IntervalSeconds  int       `gorm:"not null;default:300" json:"interval_seconds"`
	FailureThreshold int       `gorm:"not null;default:3" json:"failure_threshold"`
	Keyword          string    `json:"keyword"`
	Group            string    `gorm:"column:group_name;index" json:"group"`
	Paused           bool      `gorm:"not null;default:false" json:"paused"`
	Status           string    `gorm:"not null;default:pending;index" json:"status"`
	SlowThresholdMs  int       `gorm:"not null;default:2000" json:"slow_threshold_ms"`

	// Maintained by the scheduler (Phase 2).
	NextCheckAt         *time.Time `gorm:"index" json:"next_check_at"`
	LastCheckedAt       *time.Time `json:"last_checked_at"`
	LastResponseMs      *int       `json:"last_response_ms"`
	LastError           string     `json:"last_error"`
	ConsecutiveFailures int        `gorm:"not null;default:0" json:"consecutive_failures"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CheckResult is one executed check. Retention is enforced by the scheduler.
type CheckResult struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	MonitorID    uuid.UUID `gorm:"type:uuid;not null;index:idx_results_monitor_time,priority:1" json:"monitor_id"`
	CheckedAt    time.Time `gorm:"not null;index:idx_results_monitor_time,priority:2;index:idx_results_checked_at" json:"checked_at"`
	Success      bool      `gorm:"not null" json:"success"`
	StatusCode   int       `json:"status_code"`
	ResponseMs   int       `json:"response_ms"`
	ErrorType    string    `json:"error_type"`
	ErrorMessage string    `json:"error_message"`
	Region       string    `gorm:"not null;default:local" json:"region"`
}
