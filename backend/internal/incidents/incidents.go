// Package incidents holds the incident lifecycle rules and the database helpers shared by
// the scheduler (automatic incidents) and the HTTP handlers.
package incidents

import (
	"time"

	"github.com/google/uuid"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

// Health is the verdict of one check, after failure/slowness thresholds are applied.
type Health int

const (
	Unconfirmed Health = iota // failing, but fewer consecutive failures than the threshold
	Recovering                // responded, but slow, for fewer consecutive checks than the threshold
	OK                        // responded normally
	Slow                      // slow for at least threshold consecutive checks
	Down                      // failing for at least threshold consecutive checks
)

type Action int

const (
	ActNone Action = iota
	ActOpen
	ActEscalate
	ActDowngrade
	ActResolve
)

// Decide maps the current active incident severity ("" for none) and a check's health to an action.
func Decide(activeSeverity string, h Health) (Action, string) {
	switch activeSeverity {
	case "":
		switch h {
		case Down:
			return ActOpen, models.SeverityCritical
		case Slow:
			return ActOpen, models.SeverityMinor
		}
	case models.SeverityCritical:
		switch h {
		case OK, Recovering: // it responds again; an unconfirmed slow check is not a new incident
			return ActResolve, ""
		case Slow:
			return ActDowngrade, models.SeverityMinor
		}
	case models.SeverityMinor:
		switch h {
		case OK:
			return ActResolve, ""
		case Down:
			return ActEscalate, models.SeverityCritical
		}
	}
	return ActNone, ""
}

func Title(name, severity string) string {
	if severity == models.SeverityMinor {
		return name + " is responding slowly"
	}
	return name + " is down"
}

// Active returns the monitor's active incident, or nil.
func Active(tx *gorm.DB, monitorID uuid.UUID) (*models.Incident, error) {
	var found []models.Incident
	err := tx.Where("monitor_id = ? AND status = ?", monitorID, models.IncidentActive).Limit(1).Find(&found).Error
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}

func AddUpdate(tx *gorm.DB, incidentID uuid.UUID, kind, message, author string, at time.Time) error {
	return tx.Create(&models.IncidentUpdate{
		IncidentID: incidentID, Kind: kind, Message: message, AuthorName: author, CreatedAt: at,
	}).Error
}

func Create(tx *gorm.DB, m *models.Monitor, severity, description, cause, message string, at time.Time) error {
	inc := models.Incident{
		UserID: m.UserID, MonitorID: m.ID, MonitorName: m.Name, MonitorURL: m.URL,
		Title: Title(m.Name, severity), Description: description, Severity: severity,
		Status: models.IncidentActive, Cause: cause, StartedAt: at,
	}
	if err := tx.Create(&inc).Error; err != nil {
		return err
	}
	return AddUpdate(tx, inc.ID, "system", message, "", at)
}

func SetSeverity(tx *gorm.DB, inc *models.Incident, severity, message string, at time.Time) error {
	err := tx.Model(inc).Updates(map[string]any{
		"severity": severity, "title": Title(inc.MonitorName, severity),
	}).Error
	if err != nil {
		return err
	}
	return AddUpdate(tx, inc.ID, "system", message, "", at)
}

func Close(tx *gorm.DB, inc *models.Incident, message string, at time.Time) error {
	err := tx.Model(inc).Updates(map[string]any{"status": models.IncidentResolved, "resolved_at": at}).Error
	if err != nil {
		return err
	}
	return AddUpdate(tx, inc.ID, "system", message, "", at)
}
