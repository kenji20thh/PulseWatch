package scheduler

import (
	"fmt"
	"time"

	"github.com/pulsewatch/backend/internal/checker"
	"github.com/pulsewatch/backend/internal/incidents"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

// handleIncident opens, escalates, downgrades or resolves the monitor's incident.
// It runs inside the same transaction as the result, so a monitor's status, its check result
// and its incident never disagree.
func handleIncident(tx *gorm.DB, m models.Monitor, o outcome, res checker.Result, now time.Time, email bool) error {
	active, err := incidents.Active(tx, m.ID)
	if err != nil {
		return err
	}
	severity := ""
	if active != nil {
		severity = active.Severity
	}
	action, newSeverity := incidents.Decide(severity, o.Health)

	var detail string
	switch action {
	case incidents.ActOpen:
		desc, msg := openText(m, o, res, newSeverity)
		cause := res.ErrorType
		if newSeverity == models.SeverityMinor {
			cause = "slow"
		}
		detail = msg
		err = incidents.Create(tx, &m, newSeverity, desc, cause, msg, now)
	case incidents.ActEscalate:
		detail = "Escalated to an outage: " + failureText(res)
		err = incidents.SetSeverity(tx, active, newSeverity, detail, now)
	case incidents.ActDowngrade:
		msg := fmt.Sprintf("The monitor is responding again but slowly (%d ms, threshold %d ms).", res.ResponseMs, m.SlowThresholdMs)
		err = incidents.SetSeverity(tx, active, newSeverity, msg, now)
	case incidents.ActResolve:
		detail = fmt.Sprintf("Resolved automatically: the monitor is responding again (HTTP %d, %d ms).", res.StatusCode, res.ResponseMs)
		err = incidents.Close(tx, active, detail, now)
	}
	if err != nil || !email {
		return err
	}
	return notify(tx, m, action, newSeverity, detail, now)
}

func failureText(res checker.Result) string {
	if res.ErrorMessage != "" {
		return res.ErrorMessage
	}
	return "the check failed"
}

func openText(m models.Monitor, o outcome, res checker.Result, severity string) (description, message string) {
	if severity == models.SeverityMinor {
		d := fmt.Sprintf("Response time was above %d ms for %d consecutive checks (latest: %d ms).",
			m.SlowThresholdMs, o.ConsecutiveSlow, res.ResponseMs)
		return d, "Opened automatically. " + d
	}
	d := failureText(res)
	return d, fmt.Sprintf("Opened automatically after %d consecutive failed checks. Last error: %s", o.ConsecutiveFailures, d)
}
