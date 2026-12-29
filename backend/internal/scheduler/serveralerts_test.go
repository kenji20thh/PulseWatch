package scheduler

import "testing"

func TestUsageAlert(t *testing.T) {
	fill := func(v float64, n int) []float64 {
		out := make([]float64, n)
		for i := range out {
			out[i] = v
		}
		return out
	}
	if !usageAlert(false, fill(95, 20)) || usageAlert(false, fill(95, 3)) {
		t.Fatal("alert should need a full window of high readings")
	}
	if !usageAlert(true, fill(87, 20)) || usageAlert(true, fill(50, 20)) {
		t.Fatal("alert should only end below the recovery limit")
	}
}
