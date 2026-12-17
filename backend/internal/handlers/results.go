package handlers

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pulsewatch/backend/internal/models"
)

var ranges = map[string]time.Duration{
	"24h": 24 * time.Hour,
	"7d":  7 * 24 * time.Hour,
	"30d": 30 * 24 * time.Hour,
	"90d": 90 * 24 * time.Hour,
}

func parseRange(c *gin.Context) (string, time.Time, bool) {
	name := c.DefaultQuery("range", "24h")
	d, ok := ranges[name]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "range must be one of 24h, 7d, 30d, 90d"})
		return "", time.Time{}, false
	}
	return name, time.Now().Add(-d), true
}

func (h *Handler) MonitorResults(c *gin.Context) {
	m, ok := h.findOwned(c)
	if !ok {
		return
	}
	name, since, ok := parseRange(c)
	if !ok {
		return
	}
	limit := 200
	if v, err := strconv.Atoi(c.Query("limit")); err == nil && v > 0 {
		limit = min(v, 1000)
	}
	results := []models.CheckResult{}
	err := h.DB.Where("monitor_id = ? AND checked_at >= ?", m.ID, since).
		Order("checked_at DESC").Limit(limit).Find(&results).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load results"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"range": name, "results": results})
}

func (h *Handler) MonitorStats(c *gin.Context) {
	m, ok := h.findOwned(c)
	if !ok {
		return
	}
	name, since, ok := parseRange(c)
	if !ok {
		return
	}
	var row struct {
		Total     int64
		Succeeded int64
		AvgMs     float64
		MinMs     int
		MaxMs     int
	}
	err := h.DB.Raw(`
		SELECT COUNT(*) AS total,
		       COUNT(*) FILTER (WHERE success) AS succeeded,
		       COALESCE(AVG(response_ms) FILTER (WHERE success), 0) AS avg_ms,
		       COALESCE(MIN(response_ms) FILTER (WHERE success), 0) AS min_ms,
		       COALESCE(MAX(response_ms) FILTER (WHERE success), 0) AS max_ms
		FROM check_results WHERE monitor_id = ? AND checked_at >= ?`, m.ID, since).Scan(&row).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not compute stats"})
		return
	}
	var uptime *float64
	if row.Total > 0 {
		u := math.Round(float64(row.Succeeded)/float64(row.Total)*10000) / 100
		uptime = &u
	}
	c.JSON(http.StatusOK, gin.H{
		"range":           name,
		"total_checks":    row.Total,
		"failed_checks":   row.Total - row.Succeeded,
		"uptime_percent":  uptime,
		"avg_response_ms": int(math.Round(row.AvgMs)),
		"min_response_ms": row.MinMs,
		"max_response_ms": row.MaxMs,
	})
}
