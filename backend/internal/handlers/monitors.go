package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/pulsewatch/backend/internal/incidents"
	"github.com/pulsewatch/backend/internal/middleware"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

var (
	expectedStatusRe = regexp.MustCompile(`^\d{3}(-\d{3})?(,\d{3}(-\d{3})?)*$`)
	headerNameRe     = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$") // RFC 7230 token
)

type monitorInput struct {
	Name             string            `json:"name" binding:"required,min=1,max=100"`
	URL              string            `json:"url" binding:"required,url,max=2048"`
	Method           string            `json:"method" binding:"omitempty,oneof=GET POST HEAD PUT PATCH DELETE OPTIONS"`
	Headers          map[string]string `json:"headers"`
	Body             string            `json:"body" binding:"max=10000"`
	ExpectedStatus   string            `json:"expected_status" binding:"max=50"`
	TimeoutSeconds   int               `json:"timeout_seconds" binding:"omitempty,min=1,max=60"`
	IntervalSeconds  int               `json:"interval_seconds" binding:"omitempty,oneof=60 300 600"`
	FailureThreshold int               `json:"failure_threshold" binding:"omitempty,min=1,max=10"`
	SlowThresholdMs  int               `json:"slow_threshold_ms" binding:"omitempty,min=100,max=60000"`
	Keyword          string            `json:"keyword" binding:"max=200"`
	Group            string            `json:"group" binding:"max=100"`
}

// validate performs checks beyond struct tags.
// NOTE: SSRF protection (private IPs, DNS pinning, redirect validation) is enforced
// in the checker, where requests are actually made.
func (in *monitorInput) validate() error {
	u, err := url.Parse(in.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return errors.New("url must be a valid http or https address")
	}
	if in.ExpectedStatus != "" && !expectedStatusRe.MatchString(in.ExpectedStatus) {
		return errors.New(`expected_status must look like "200-299" or "200,204"`)
	}
	if len(in.Headers) > 20 {
		return errors.New("at most 20 custom headers are allowed")
	}
	for k, v := range in.Headers {
		if !headerNameRe.MatchString(k) {
			return fmt.Errorf("invalid header name %q", k)
		}
		if len(v) > 1000 || strings.ContainsAny(v, "\r\n\x00") {
			return fmt.Errorf("invalid value for header %q", k)
		}
	}
	return nil
}

// apply copies validated input onto m, filling defaults for omitted fields.
func (in *monitorInput) apply(m *models.Monitor) error {
	headers := in.Headers
	if headers == nil {
		headers = map[string]string{}
	}
	hb, err := json.Marshal(headers)
	if err != nil {
		return err
	}
	m.Name = strings.TrimSpace(in.Name)
	m.URL = in.URL
	m.Method = orDefault(in.Method, "GET")
	m.Headers = string(hb)
	m.Body = in.Body
	m.ExpectedStatus = orDefault(in.ExpectedStatus, "200-299")
	m.TimeoutSeconds = intOrDefault(in.TimeoutSeconds, 10)
	m.IntervalSeconds = intOrDefault(in.IntervalSeconds, 300)
	m.FailureThreshold = intOrDefault(in.FailureThreshold, 3)
	m.SlowThresholdMs = intOrDefault(in.SlowThresholdMs, 2000)
	m.Keyword = in.Keyword
	m.Group = strings.TrimSpace(in.Group)
	return nil
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

func intOrDefault(v, d int) int {
	if v == 0 {
		return d
	}
	return v
}

// findOwned always scopes by user_id: this is the data-isolation boundary.
func (h *Handler) findOwned(c *gin.Context) (*models.Monitor, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "monitor not found"})
		return nil, false
	}
	var m models.Monitor
	err = h.DB.Where("id = ? AND user_id = ?", id, middleware.UserID(c)).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "monitor not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load monitor"})
		}
		return nil, false
	}
	return &m, true
}

func (h *Handler) ListMonitors(c *gin.Context) {
	q := h.DB.Where("user_id = ?", middleware.UserID(c))
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s) + "%"
		q = q.Where("(name ILIKE ? OR url ILIKE ?)", like, like)
	}
	if g := c.Query("group"); g != "" {
		q = q.Where("group_name = ?", g)
	}
	if st := c.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	monitors := []models.Monitor{}
	if err := q.Order("created_at DESC").Limit(500).Find(&monitors).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list monitors"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"monitors": monitors})
}

func (h *Handler) CreateMonitor(c *gin.Context) {
	var in monitorInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input: check name, url and the numeric limits"})
		return
	}
	if err := in.validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	m := models.Monitor{UserID: middleware.UserID(c), Status: models.StatusPending}
	if err := in.apply(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid headers"})
		return
	}
	if err := h.createWithinLimit(m.UserID, h.Cfg.MaxMonitorsPerUser, &m); err != nil {
		if errors.Is(err, errLimitReached) {
			c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf("you have reached the limit of %d monitors. Delete one to add another", h.Cfg.MaxMonitorsPerUser)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create monitor"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"monitor": m})
}

func (h *Handler) GetMonitor(c *gin.Context) {
	if m, ok := h.findOwned(c); ok {
		c.JSON(http.StatusOK, gin.H{"monitor": m})
	}
}

func (h *Handler) UpdateMonitor(c *gin.Context) {
	m, ok := h.findOwned(c)
	if !ok {
		return
	}
	var in monitorInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input: check name, url and the numeric limits"})
		return
	}
	if err := in.validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := in.apply(m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid headers"})
		return
	}
	m.NextCheckAt = nil // re-check soon with the new settings
	// Only user-editable columns are written, so a concurrent check result is never overwritten.
	if err := h.DB.Model(m).Select("Name", "URL", "Method", "Headers", "Body", "ExpectedStatus",
		"TimeoutSeconds", "IntervalSeconds", "FailureThreshold", "SlowThresholdMs", "Keyword", "Group",
		"NextCheckAt").Updates(m).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update monitor"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"monitor": m})
}

func (h *Handler) DeleteMonitor(c *gin.Context) {
	m, ok := h.findOwned(c)
	if !ok {
		return
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`DELETE FROM incident_updates WHERE incident_id IN (SELECT id FROM incidents WHERE monitor_id = ?)`, m.ID).Error; err != nil {
			return err
		}
		if err := tx.Where("monitor_id = ?", m.ID).Delete(&models.Incident{}).Error; err != nil {
			return err
		}
		if err := tx.Where("monitor_id = ?", m.ID).Delete(&models.CheckResult{}).Error; err != nil {
			return err
		}
		return tx.Delete(m).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete monitor"})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) PauseMonitor(c *gin.Context)  { h.setPaused(c, true) }
func (h *Handler) ResumeMonitor(c *gin.Context) { h.setPaused(c, false) }

func (h *Handler) setPaused(c *gin.Context, paused bool) {
	m, ok := h.findOwned(c)
	if !ok {
		return
	}
	m.Paused = paused
	if paused {
		m.Status = models.StatusPaused
	} else {
		m.Status = models.StatusPending
	}
	m.NextCheckAt = nil
	m.ConsecutiveFailures = 0
	m.ConsecutiveSlow = 0
	if err := h.DB.Model(m).Select("Paused", "Status", "NextCheckAt", "ConsecutiveFailures", "ConsecutiveSlow").Updates(m).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update monitor"})
		return
	}
	if paused {
		// A paused monitor produces no checks, so an open incident could never resolve itself.
		err := h.DB.Transaction(func(tx *gorm.DB) error {
			inc, err := incidents.Active(tx, m.ID)
			if err != nil || inc == nil {
				return err
			}
			return incidents.Close(tx, inc, "Closed automatically: monitoring was paused.", time.Now())
		})
		if err != nil {
			log.Printf("closing incident of paused monitor %s failed: %v", m.ID, err)
		}
	}
	c.JSON(http.StatusOK, gin.H{"monitor": m})
}
