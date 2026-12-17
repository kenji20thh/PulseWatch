package scheduler

import (
	"github.com/pulsewatch/backend/internal/checker"
	"github.com/pulsewatch/backend/internal/models"
)

type outcome struct {
	Status              string
	ConsecutiveFailures int
}

// nextState decides a monitor's new status after one check.
//   - success: up (or degraded when slower than slowMs); failure counter resets.
//   - failure: counter increments; the monitor is only marked down once the counter
//     reaches the failure threshold. Below the threshold an "up"/"degraded" monitor keeps its
//     status (avoids flapping on one bad check) and a not-yet-checked monitor shows degraded.
func nextState(prevStatus string, prevFailures, threshold, slowMs int, res checker.Result) outcome {
	if res.Success {
		if slowMs > 0 && res.ResponseMs > slowMs {
			return outcome{models.StatusDegraded, 0}
		}
		return outcome{models.StatusUp, 0}
	}
	if threshold < 1 {
		threshold = 1
	}
	failures := prevFailures + 1
	if failures >= threshold {
		return outcome{models.StatusDown, failures}
	}
	switch prevStatus {
	case models.StatusUp, models.StatusDegraded, models.StatusDown:
		return outcome{prevStatus, failures}
	default: // pending, paused, unknown
		return outcome{models.StatusDegraded, failures}
	}
}
