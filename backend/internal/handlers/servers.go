package handlers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/pulsewatch/backend/internal/middleware"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

// offlineAfter is four missed reports from an agent that sends every 15 seconds.
const offlineAfter = time.Minute

func hashToken(t string) string {
	sum := sha256.Sum256([]byte(t))
	return hex.EncodeToString(sum[:])
}

func markOnline(s *models.Server) {
	s.Online = s.LastSeenAt != nil && time.Since(*s.LastSeenAt) < offlineAfter
}

// CreateServer registers a server and returns its token, which is shown only once.
func (h *Handler) CreateServer(c *gin.Context) {
	var in struct {
		Name string `json:"name" binding:"required,max=100"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a name of up to 100 characters is required"})
		return
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create token"})
		return
	}
	token := "pw_" + hex.EncodeToString(raw)
	s := models.Server{UserID: middleware.UserID(c), Name: strings.TrimSpace(in.Name), TokenHash: hashToken(token)}
	if err := h.createWithinLimit(s.UserID, h.Cfg.MaxServersPerUser, &s); err != nil {
		if errors.Is(err, errLimitReached) {
			c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf("you have reached the limit of %d servers. Delete one to add another", h.Cfg.MaxServersPerUser)})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create server"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"server": s, "token": token})
}

func (h *Handler) ListServers(c *gin.Context) {
	servers := []models.Server{}
	if err := h.DB.Where("user_id = ?", middleware.UserID(c)).Order("name").Find(&servers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load servers"})
		return
	}
	for i := range servers {
		markOnline(&servers[i])
	}
	c.JSON(http.StatusOK, gin.H{"servers": servers})
}

func (h *Handler) findServer(c *gin.Context) (*models.Server, bool) {
	id, err := uuid.Parse(c.Param("id"))
	var s models.Server
	if err != nil || h.DB.Where("id = ? AND user_id = ?", id, middleware.UserID(c)).First(&s).Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "server not found"})
		return nil, false
	}
	markOnline(&s)
	return &s, true
}

// GetServer returns the server and its last hour of readings.
func (h *Handler) GetServer(c *gin.Context) {
	s, ok := h.findServer(c)
	if !ok {
		return
	}
	metrics := []models.ServerMetric{}
	if err := h.DB.Where("server_id = ? AND at > ?", s.ID, time.Now().Add(-time.Hour)).Order("at").Find(&metrics).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load readings"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"server": s, "metrics": metrics})
}

func (h *Handler) DeleteServer(c *gin.Context) {
	s, ok := h.findServer(c)
	if !ok {
		return
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("server_id = ?", s.ID).Delete(&models.ServerMetric{}).Error; err != nil {
			return err
		}
		return tx.Delete(s).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete server"})
		return
	}
	c.Status(http.StatusNoContent)
}

// AgentReport stores one reading. The agent authenticates with its server token.
func (h *Handler) AgentReport(c *gin.Context) {
	token, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
	var s models.Server
	if !ok || h.DB.Where("token_hash = ?", hashToken(token)).First(&s).Error != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid server token"})
		return
	}
	var in struct {
		Hostname string `json:"hostname" binding:"max=253"`
		models.Sample
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid reading"})
		return
	}
	now := time.Now()
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&s).Updates(map[string]any{"hostname": in.Hostname, "last_seen_at": now}).Error; err != nil {
			return err
		}
		return tx.Create(&models.ServerMetric{ServerID: s.ID, At: now, Sample: in.Sample}).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save reading"})
		return
	}
	c.Status(http.StatusNoContent)
}
