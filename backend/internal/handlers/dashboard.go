package handlers

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/pulsewatch/backend/internal/middleware"
	"github.com/pulsewatch/backend/internal/models"
)

// Bucket size per range keeps every chart at roughly 90-170 points.
var bucketSeconds = map[string]int{"24h": 900, "7d": 3600, "30d": 21600, "90d": 86400}

type seriesRow struct {
	Bucket time.Time
	Total  int64
	Failed int64
	AvgMs  float64
	MinMs  int
	MaxMs  int
}

type seriesPoint struct {
	Time            time.Time `json:"time"`
	Total           int64     `json:"total_checks"`
	Failed          int64     `json:"failed_checks"`
	UptimePercent   float64   `json:"uptime_percent"`
	AvgMs           int       `json:"avg_response_ms"`
	MinMs           int       `json:"min_response_ms"`
	MaxMs           int       `json:"max_response_ms"`
	DowntimeSeconds int       `json:"downtime_seconds"`
}

type activityRow struct {
	ID           uint      `json:"id"`
	CheckedAt    time.Time `json:"checked_at"`
	Success      bool      `json:"success"`
	StatusCode   int       `json:"status_code"`
	ResponseMs   int       `json:"response_ms"`
	ErrorType    string    `json:"error_type"`
	ErrorMessage string    `json:"error_message"`
	MonitorID    uuid.UUID `json:"monitor_id"`
	MonitorName  string    `json:"monitor_name"`
}

// seriesSQL builds the bucketed aggregation. bucket is an int from bucketSeconds and
// from/where are constants in this file, so nothing user-controlled is interpolated.
func seriesSQL(bucket int, join, where string) string {
	return fmt.Sprintf(`
		SELECT to_timestamp(floor(extract(epoch FROM r.checked_at) / %d) * %d) AS bucket,
		       COUNT(*) AS total,
		       COUNT(*) FILTER (WHERE NOT r.success) AS failed,
		       COALESCE(AVG(r.response_ms) FILTER (WHERE r.success), 0) AS avg_ms,
		       COALESCE(MIN(r.response_ms) FILTER (WHERE r.success), 0) AS min_ms,
		       COALESCE(MAX(r.response_ms) FILTER (WHERE r.success), 0) AS max_ms
		FROM check_results r %s
		WHERE %s
		GROUP BY bucket ORDER BY bucket`, bucket, bucket, join, where)
}

func uptimePercent(total, failed int64) float64 {
	if total <= 0 {
		return 100
	}
	return math.Round(float64(total-failed)/float64(total)*10000) / 100
}

// toPoints converts rows to chart points. When intervalSec > 0 it also estimates downtime
// as failed checks x check interval, capped at the bucket length.
func toPoints(rows []seriesRow, intervalSec, bucket int) []seriesPoint {
	pts := make([]seriesPoint, 0, len(rows))
	for _, r := range rows {
		p := seriesPoint{
			Time: r.Bucket, Total: r.Total, Failed: r.Failed,
			UptimePercent: uptimePercent(r.Total, r.Failed),
			AvgMs:         int(math.Round(r.AvgMs)), MinMs: r.MinMs, MaxMs: r.MaxMs,
		}
		if intervalSec > 0 {
			p.DowntimeSeconds = int(min(r.Failed*int64(intervalSec), int64(bucket)))
		}
		pts = append(pts, p)
	}
	return pts
}

// Overview powers the main dashboard: status counts, totals, charts and recent activity.
func (h *Handler) Overview(c *gin.Context) {
	name, since, ok := parseRange(c)
	if !ok {
		return
	}
	uid := middleware.UserID(c)
	bucket := bucketSeconds[name]

	var counts []struct {
		Status string
		N      int64
	}
	if err := h.DB.Raw(`SELECT status, COUNT(*) AS n FROM monitors WHERE user_id = ? GROUP BY status`, uid).Scan(&counts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load overview"})
		return
	}
	byStatus := map[string]int64{
		models.StatusUp: 0, models.StatusDegraded: 0, models.StatusDown: 0,
		models.StatusPaused: 0, models.StatusPending: 0,
	}
	var totalMonitors int64
	for _, r := range counts {
		byStatus[r.Status] += r.N
		totalMonitors += r.N
	}

	var agg struct {
		Total  int64
		Failed int64
		AvgMs  float64
	}
	err := h.DB.Raw(`
		SELECT COUNT(*) AS total,
		       COUNT(*) FILTER (WHERE NOT r.success) AS failed,
		       COALESCE(AVG(r.response_ms) FILTER (WHERE r.success), 0) AS avg_ms
		FROM check_results r JOIN monitors m ON m.id = r.monitor_id
		WHERE m.user_id = ? AND r.checked_at >= ?`, uid, since).Scan(&agg).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load overview"})
		return
	}

	var rows []seriesRow
	err = h.DB.Raw(seriesSQL(bucket, "JOIN monitors m ON m.id = r.monitor_id", "m.user_id = ? AND r.checked_at >= ?"), uid, since).Scan(&rows).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load overview"})
		return
	}

	recent := []activityRow{}
	err = h.DB.Raw(`
		SELECT r.id, r.checked_at, r.success, r.status_code, r.response_ms, r.error_type, r.error_message,
		       m.id AS monitor_id, m.name AS monitor_name
		FROM check_results r JOIN monitors m ON m.id = r.monitor_id
		WHERE m.user_id = ? ORDER BY r.checked_at DESC LIMIT 15`, uid).Scan(&recent).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load overview"})
		return
	}

	var activeIncidents int64
	h.DB.Model(&models.Incident{}).Where("user_id = ? AND status = ?", uid, models.IncidentActive).Count(&activeIncidents)
	recentIncidents := []models.Incident{}
	if err := h.DB.Where("user_id = ?", uid).Order("started_at DESC").Limit(5).Find(&recentIncidents).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load overview"})
		return
	}
	now := time.Now()
	for i := range recentIncidents {
		recentIncidents[i].FillDuration(now)
	}

	var uptime *float64
	if agg.Total > 0 {
		u := uptimePercent(agg.Total, agg.Failed)
		uptime = &u
	}
	c.JSON(http.StatusOK, gin.H{
		"range": name,
		"monitors": gin.H{
			"total": totalMonitors, "up": byStatus[models.StatusUp], "degraded": byStatus[models.StatusDegraded],
			"down": byStatus[models.StatusDown], "paused": byStatus[models.StatusPaused], "pending": byStatus[models.StatusPending],
		},
		"total_checks":    agg.Total,
		"failed_checks":   agg.Failed,
		"uptime_percent":  uptime,
		"avg_response_ms": int(math.Round(agg.AvgMs)),
		"series":          toPoints(rows, 0, bucket),
		"recent":          recent,
		"active_incidents": activeIncidents,
		"recent_incidents": recentIncidents,
	})
}

// MonitorTimeseries returns bucketed history for one monitor's charts.
func (h *Handler) MonitorTimeseries(c *gin.Context) {
	m, ok := h.findOwned(c)
	if !ok {
		return
	}
	name, since, ok := parseRange(c)
	if !ok {
		return
	}
	bucket := bucketSeconds[name]

	var rows []seriesRow
	if err := h.DB.Raw(seriesSQL(bucket, "", "r.monitor_id = ? AND r.checked_at >= ?"), m.ID, since).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load history"})
		return
	}
	points := toPoints(rows, m.IntervalSeconds, bucket)
	downtime := 0
	for _, p := range points {
		downtime += p.DowntimeSeconds
	}
	c.JSON(http.StatusOK, gin.H{
		"range": name, "bucket_seconds": bucket, "points": points,
		"estimated_downtime_seconds": downtime,
	})
}
