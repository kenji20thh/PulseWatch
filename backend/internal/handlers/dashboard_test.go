package handlers

import "testing"

func TestUptimePercent(t *testing.T) {
	cases := []struct {
		total, failed int64
		want          float64
	}{
		{0, 0, 100}, {100, 0, 100}, {100, 1, 99}, {3, 1, 66.67}, {10, 10, 0}, {1440, 5, 99.65},
	}
	for _, c := range cases {
		if got := uptimePercent(c.total, c.failed); got != c.want {
			t.Errorf("uptimePercent(%d,%d)=%v want %v", c.total, c.failed, got, c.want)
		}
	}
}

func TestToPointsDowntimeEstimate(t *testing.T) {
	rows := []seriesRow{
		{Total: 3, Failed: 1, AvgMs: 150.4},
		{Total: 3, Failed: 3},
		{Total: 3, Failed: 0},
	}
	pts := toPoints(rows, 300, 900)
	if pts[0].DowntimeSeconds != 300 {
		t.Errorf("1 failed x 300s should be 300, got %d", pts[0].DowntimeSeconds)
	}
	if pts[1].DowntimeSeconds != 900 { // 3x300 = 900, equals the bucket cap
		t.Errorf("expected 900, got %d", pts[1].DowntimeSeconds)
	}
	if pts[2].DowntimeSeconds != 0 {
		t.Errorf("no failures should be 0, got %d", pts[2].DowntimeSeconds)
	}
	if pts[0].AvgMs != 150 {
		t.Errorf("avg should round to 150, got %d", pts[0].AvgMs)
	}
	capped := toPoints([]seriesRow{{Total: 10, Failed: 10}}, 600, 900)
	if capped[0].DowntimeSeconds != 900 {
		t.Errorf("downtime must be capped at bucket length, got %d", capped[0].DowntimeSeconds)
	}
	if got := toPoints(rows, 0, 900)[0].DowntimeSeconds; got != 0 {
		t.Errorf("interval 0 disables the estimate, got %d", got)
	}
}
