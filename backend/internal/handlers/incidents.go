package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/pulsewatch/backend/internal/middleware"
	"github.com/pulsewatch/backend/internal/models"
)

func (h *Handler) findOwnedIncident(c *gin.Context) (*models.Incident, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
		return nil, false
	}
	var found []models.Incident
	err = h.DB.Where("id = ? AND user_id = ?", id, middleware.UserID(c)).Limit(1).Find(&found).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load incident"})
		return nil, false
	}
	if len(found) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "incident not found"})
		return nil, false
	}
	return &found[0], true
}

// ListIncidents supports ?status=active|resolved|all, ?monitor_id= and ?limit=.
func (h *Handler) ListIncidents(c *gin.Context) {
	uid := middleware.UserID(c)
	q := h.DB.Where("user_id = ?", uid)

	switch s := c.DefaultQuery("status", "all"); s {
	case "all":
	case models.IncidentActive, models.IncidentResolved:
		q = q.Where("status = ?", s)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "status must be active, resolved or all"})
		return
	}
	if mid := c.Query("monitor_id"); mid != "" {
		id, err := uuid.Parse(mid)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid monitor_id"})
			return
		}
		q = q.Where("monitor_id = ?", id)
	}
	limit := 50
	if v, err := strconv.Atoi(c.Query("limit")); err == nil && v > 0 {
		limit = min(v, 200)
	}

	list := []models.Incident{}
	if err := q.Order("started_at DESC").Limit(limit).Find(&list).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list incidents"})
		return
	}
	now := time.Now()
	for i := range list {
		list[i].FillDuration(now)
	}
	var activeCount int64
	h.DB.Model(&models.Incident{}).Where("user_id = ? AND status = ?", uid, models.IncidentActive).Count(&activeCount)
	c.JSON(http.StatusOK, gin.H{"incidents": list, "active_count": activeCount})
}

func (h *Handler) GetIncident(c *gin.Context) {
	inc, ok := h.findOwnedIncident(c)
	if !ok {
		return
	}
	updates := []models.IncidentUpdate{}
	err := h.DB.Where("incident_id = ?", inc.ID).Order("created_at ASC, id ASC").Find(&updates).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load incident timeline"})
		return
	}
	inc.FillDuration(time.Now())
	c.JSON(http.StatusOK, gin.H{"incident": inc, "updates": updates})
}

type incidentNoteInput struct {
	Message string `json:"message" binding:"required,max=2000"`
}

// AddIncidentUpdate appends a human note (explanation, status update, post-mortem) to the timeline.
func (h *Handler) AddIncidentUpdate(c *gin.Context) {
	inc, ok := h.findOwnedIncident(c)
	if !ok {
		return
	}
	var in incidentNoteInput
	if err := c.ShouldBindJSON(&in); err != nil || strings.TrimSpace(in.Message) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message is required (max 2000 characters)"})
		return
	}
	var user models.User
	if err := h.DB.Select("name").Where("id = ?", middleware.UserID(c)).Take(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not add update"})
		return
	}
	upd := models.IncidentUpdate{
		IncidentID: inc.ID, Kind: "note", Message: strings.TrimSpace(in.Message),
		AuthorName: user.Name, CreatedAt: time.Now(),
	}
	if err := h.DB.Create(&upd).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not add update"})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"update": upd})
}
