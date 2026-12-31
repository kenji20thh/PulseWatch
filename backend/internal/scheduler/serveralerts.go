package scheduler

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	serverOfflineAfter = 2 * time.Minute
	usageWindow        = 5 * time.Minute
	minSamples         = 15 // of about 20 sent in the window
	alertAt            = 90.0
	recoverBelow       = 85.0 // the gap stops repeated emails around the limit
)

// usageAlert says whether an alert should be active, given the window's readings.
// It starts when every reading is high and ends when every reading is back down.
func usageAlert(active bool, values []float64) bool {
	if len(values) < minSamples {
		return active
	}
	high, low := true, true
	for _, v := range values {
		high = high && v >= alertAt
		low = low && v < recoverBelow
	}
	if active {
		return !low
	}
	return high
}

// RunServerAlerts checks every server twice a minute until ctx is cancelled.
func (s *Scheduler) RunServerAlerts(ctx context.Context) {
	// Agents could not report while the API was down, so give them time first.
	select {
	case <-ctx.Done():
		return
	case <-time.After(serverOfflineAfter):
	}
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		var ids []string
		if err := s.db.Model(&models.Server{}).Where("last_seen_at IS NOT NULL").Pluck("id", &ids).Error; err != nil {
			log.Printf("server alerts: %v", err)
		}
		for _, id := range ids {
			if err := s.db.Transaction(func(tx *gorm.DB) error { return checkServer(tx, id, time.Now()) }); err != nil {
				log.Printf("server alerts: server %s: %v", id, err)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func checkServer(tx *gorm.DB, id string, now time.Time) error {
	var found []models.Server
	// The row lock stops two API instances sending the same alert.
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).Where("id = ?", id).Find(&found).Error; err != nil || len(found) == 0 {
		return err
	}
	srv := found[0]
	var user models.User
	if err := tx.Select("email", "email_verified", "alerts_off").First(&user, "id = ?", srv.UserID).Error; err != nil {
		return err
	}
	send := func(subject string) error {
		if !user.EmailVerified || user.AlertsOff {
			return nil
		}
		return tx.Create(&models.EmailNotification{
			Recipient: user.Email, Subject: "[PulseWatch] " + srv.Name + " " + subject,
			Body:          fmt.Sprintf("Server: %s\n%s\nTime: %s", srv.Name, subject, now.UTC().Format("2006-01-02 15:04 UTC")),
			NextAttemptAt: now,
		}).Error
	}

	offline := now.Sub(*srv.LastSeenAt) >= serverOfflineAfter
	if offline != srv.AlertOffline {
		subject := "is back online"
		if offline {
			subject = "is offline"
		}
		if err := send(subject); err != nil {
			return err
		}
		if err := tx.Model(&srv).Update("alert_offline", offline).Error; err != nil {
			return err
		}
	}
	if offline {
		return nil // no current readings to judge
	}

	var rows []models.ServerMetric
	if err := tx.Where("server_id = ? AND at > ?", srv.ID, now.Add(-usageWindow)).Find(&rows).Error; err != nil {
		return err
	}
	var cpu, mem, disk []float64
	for _, r := range rows {
		cpu = append(cpu, r.CPUPercent)
		mem = append(mem, 100*float64(r.MemUsed)/float64(r.MemTotal))
		disk = append(disk, 100*float64(r.DiskUsed)/float64(r.DiskTotal))
	}
	for _, c := range []struct {
		column, label string
		active        bool
		values        []float64
	}{
		{"alert_cpu", "CPU", srv.AlertCPU, cpu},
		{"alert_memory", "memory", srv.AlertMemory, mem},
		{"alert_disk", "disk", srv.AlertDisk, disk},
	} {
		next := usageAlert(c.active, c.values)
		if next == c.active {
			continue
		}
		subject := c.label + " usage is back to normal"
		if next {
			subject = fmt.Sprintf("%s usage has been above %.0f%% for 5 minutes", c.label, alertAt)
		}
		if err := send(subject); err != nil {
			return err
		}
		if err := tx.Model(&srv).Update(c.column, next).Error; err != nil {
			return err
		}
	}
	return nil
}
