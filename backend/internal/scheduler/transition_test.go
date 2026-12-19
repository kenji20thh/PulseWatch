package scheduler

import (
	"testing"

	"github.com/pulsewatch/backend/internal/checker"
	"github.com/pulsewatch/backend/internal/incidents"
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
		slowCount    int
		threshold    int
		res          checker.Result
		wantStatus   string
		wantFailures int
		wantSlow     int
		wantHealth   incidents.Health
	}{
		{"first success", models.StatusPending, 0, 0, 3, good, models.StatusUp, 0, 0, incidents.OK},
		{"first slow check", models.StatusUp, 0, 0, 3, slow, models.StatusDegraded, 0, 1, incidents.Recovering},
		{"third slow check is confirmed", models.StatusDegraded, 0, 2, 3, slow, models.StatusDegraded, 0, 3, incidents.Slow},
		{"recovery resets counters", models.StatusDown, 5, 0, 3, good, models.StatusUp, 0, 0, incidents.OK},
		{"one failure keeps up", models.StatusUp, 0, 0, 3, bad, models.StatusUp, 1, 0, incidents.Unconfirmed},
		{"second failure keeps up", models.StatusUp, 1, 0, 3, bad, models.StatusUp, 2, 0, incidents.Unconfirmed},
		{"threshold reached goes down", models.StatusUp, 2, 0, 3, bad, models.StatusDown, 3, 0, incidents.Down},
		{"stays down", models.StatusDown, 7, 0, 3, bad, models.StatusDown, 8, 0, incidents.Down},
		{"first check failing, below threshold", models.StatusPending, 0, 0, 3, bad, models.StatusDegraded, 1, 0, incidents.Unconfirmed},
		{"threshold 1 is immediate", models.StatusUp, 0, 0, 1, bad, models.StatusDown, 1, 0, incidents.Down},
		{"threshold 1 slow is immediate", models.StatusUp, 0, 0, 1, slow, models.StatusDegraded, 0, 1, incidents.Slow},
		{"failure resets slow counter", models.StatusDegraded, 0, 2, 3, bad, models.StatusDegraded, 1, 0, incidents.Unconfirmed},
	}
	for _, c := range cases {
		got := nextState(c.prev, c.failures, c.slowCount, c.threshold, 2000, c.res)
		want := outcome{c.wantStatus, c.wantFailures, c.wantSlow, c.wantHealth}
		if got != want {
			t.Errorf("%s: got %+v want %+v", c.name, got, want)
		}
	}
}
