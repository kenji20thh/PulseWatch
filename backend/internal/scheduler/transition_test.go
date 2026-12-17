package scheduler

import (
	"testing"

	"github.com/pulsewatch/backend/internal/checker"
	"github.com/pulsewatch/backend/internal/models"
)

var (
	good = checker.Result{Success: true, StatusCode: 200, ResponseMs: 120}
	slow = checker.Result{Success: true, StatusCode: 200, ResponseMs: 5000}
	bad  = checker.Result{ErrorType: checker.ErrStatus, StatusCode: 500}
)

func TestNextState(t *testing.T) {
	cases := []struct {
		name         string
		prev         string
		failures     int
		threshold    int
		res          checker.Result
		wantStatus   string
		wantFailures int
	}{
		{"first success", models.StatusPending, 0, 3, good, models.StatusUp, 0},
		{"slow success is degraded", models.StatusUp, 0, 3, slow, models.StatusDegraded, 0},
		{"recovery resets counter", models.StatusDown, 5, 3, good, models.StatusUp, 0},
		{"one failure keeps up", models.StatusUp, 0, 3, bad, models.StatusUp, 1},
		{"second failure keeps up", models.StatusUp, 1, 3, bad, models.StatusUp, 2},
		{"threshold reached goes down", models.StatusUp, 2, 3, bad, models.StatusDown, 3},
		{"stays down", models.StatusDown, 7, 3, bad, models.StatusDown, 8},
		{"first check failing, below threshold", models.StatusPending, 0, 3, bad, models.StatusDegraded, 1},
		{"threshold 1 is immediate", models.StatusUp, 0, 1, bad, models.StatusDown, 1},
	}
	for _, c := range cases {
		got := nextState(c.prev, c.failures, c.threshold, 2000, c.res)
		if got.Status != c.wantStatus || got.ConsecutiveFailures != c.wantFailures {
			t.Errorf("%s: got %+v want status=%s failures=%d", c.name, got, c.wantStatus, c.wantFailures)
		}
	}
}
