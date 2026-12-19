package scheduler

import (
	"github.com/pulsewatch/backend/internal/checker"
	"github.com/pulsewatch/backend/internal/incidents"
	"github.com/pulsewatch/backend/internal/models"
)

type outcome struct {
	Status              string
	ConsecutiveFailures int
	ConsecutiveSlow     int
	Health              incidents.Health
}

// nextState decides a monitor's new status and the incident-relevant health after one check.
//   - success: up, or degraded when slower than slowMs. Slow checks are counted; once
//     threshold consecutive checks are slow the health becomes Slow (incident-worthy).
//   - failure: counter increments; the monitor is only marked down once the counter reaches
//     the threshold. Below it, an up/degraded/down monitor keeps its status (no flapping) and a
//     not-yet-checked monitor shows degraded.
func nextState(prevStatus string, prevFailures, prevSlow, threshold, slowMs int, res checker.Result) outcome {
	if threshold < 1 {
		threshold = 1
	}
	if res.Success {
		if slowMs > 0 && res.ResponseMs > slowMs {
			slow := prevSlow + 1
			h := incidents.Recovering
			if slow >= threshold {
				h = incidents.Slow
			}
			return outcome{models.StatusDegraded, 0, slow, h}
		}
		return outcome{models.StatusUp, 0, 0, incidents.OK}
	}
	failures := prevFailures + 1
	if failures >= threshold {
		return outcome{models.StatusDown, failures, 0, incidents.Down}
	}
	status := models.StatusDegraded
	switch prevStatus {
	case models.StatusUp, models.StatusDegraded, models.StatusDown:
		status = prevStatus
	}
	return outcome{status, failures, 0, incidents.Unconfirmed}
}
