package scheduler

import (
	"fmt"
	"time"

	"github.com/pulsewatch/backend/internal/incidents"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

// queueEmail saves an alert for the monitor's owner in the incident's transaction.
func queueEmail(tx *gorm.DB, m models.Monitor, subject, detail string, now time.Time) error {
	var user models.User
	if err := tx.Select("email", "email_verified", "alerts_off").First(&user, "id = ?", m.UserID).Error; err != nil {
		return err
	}
	if !user.EmailVerified || user.AlertsOff {
		return nil // never email an address nobody has proved they own
	}
	return tx.Create(&models.EmailNotification{
		Recipient:     user.Email,
		Subject:       "[PulseWatch] " + subject,
		Body:          fmt.Sprintf("%s\n\nMonitor: %s\nURL: %s\nTime: %s", detail, m.Name, m.URL, now.UTC().Format("2006-01-02 15:04 UTC")),
		NextAttemptAt: now,
	}).Error
}

// notify queues an email for the incident actions worth interrupting someone for.
func notify(tx *gorm.DB, m models.Monitor, action incidents.Action, severity, detail string, now time.Time) error {
	switch action {
	case incidents.ActOpen, incidents.ActEscalate:
		return queueEmail(tx, m, incidents.Title(m.Name, severity), detail, now)
	case incidents.ActResolve:
		return queueEmail(tx, m, m.Name+" has recovered", detail, now)
	}
	return nil
}
