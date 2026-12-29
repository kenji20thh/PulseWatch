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
	ConsecutiveSlow     int        `gorm:"not null;default:0" json:"consecutive_slow"`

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

const (
	IncidentActive   = "active"
	IncidentResolved = "resolved"

	SeverityCritical = "critical" // outage: the monitor is failing
	SeverityMinor    = "minor"    // degraded performance: responding, but slowly
)

// Incident is opened and resolved automatically by the scheduler. Monitor name and URL are
// copied onto it so the record stays readable even if the monitor is renamed later.
type Incident struct {
	ID              uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID          uuid.UUID  `gorm:"type:uuid;not null;index" json:"-"`
	MonitorID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"monitor_id"`
	MonitorName     string     `gorm:"not null" json:"monitor_name"`
	MonitorURL      string     `gorm:"not null" json:"monitor_url"`
	Title           string     `gorm:"not null" json:"title"`
	Description     string     `json:"description"`
	Severity        string     `gorm:"not null" json:"severity"`
	Status          string     `gorm:"not null;index" json:"status"`
	Cause           string     `json:"cause"`
	StartedAt       time.Time  `gorm:"not null;index" json:"started_at"`
	ResolvedAt      *time.Time `json:"resolved_at"`
	DurationSeconds int        `gorm:"-" json:"duration_seconds"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// FillDuration sets DurationSeconds: start to resolution, or start to now while active.
func (i *Incident) FillDuration(now time.Time) {
	end := now
	if i.ResolvedAt != nil {
		end = *i.ResolvedAt
	}
	d := int(end.Sub(i.StartedAt).Seconds())
	if d < 0 {
		d = 0
	}
	i.DurationSeconds = d
}

// IncidentUpdate is one entry in an incident's timeline: automatic ("system") or a person's note.
type IncidentUpdate struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	IncidentID uuid.UUID `gorm:"type:uuid;not null;index" json:"incident_id"`
	Kind       string    `gorm:"not null" json:"kind"` // "system" or "note"
	Message    string    `gorm:"not null" json:"message"`
	AuthorName string    `json:"author_name"`
	CreatedAt  time.Time `json:"created_at"`
}

// EmailNotification is one alert email waiting to be sent, or already sent.
type EmailNotification struct {
	ID            uint       `gorm:"primaryKey"`
	Recipient     string     `gorm:"not null"`
	Subject       string     `gorm:"not null"`
	Body          string     `gorm:"not null"`
	Attempts      int        `gorm:"not null;default:0"`
	NextAttemptAt time.Time  `gorm:"not null;index"`
	SentAt        *time.Time `gorm:"index"`
	LastError     string
	CreatedAt     time.Time
}
