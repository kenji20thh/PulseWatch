package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/pulsewatch/backend/internal/auth"
	"github.com/pulsewatch/backend/internal/middleware"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

var slugRe = regexp.MustCompile(`^[a-z0-9-]{3,50}$`)

func fail(c *gin.Context, code int, msg string) { c.JSON(code, gin.H{"error": msg}) }

func (h *Handler) currentUser(c *gin.Context) (u models.User, ok bool) {
	if err := h.DB.First(&u, "id = ?", middleware.UserID(c)).Error; err != nil {
		fail(c, 500, "could not load your account")
		return u, false
	}
	return u, true
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	var in struct {
		Name string `json:"name" binding:"required,max=100"`
	}
	if c.ShouldBindJSON(&in) != nil || strings.TrimSpace(in.Name) == "" {
		fail(c, 400, "enter a name")
		return
	}
	if err := h.DB.Model(&models.User{}).Where("id = ?", middleware.UserID(c)).Update("name", strings.TrimSpace(in.Name)).Error; err != nil {
		fail(c, 500, "could not save")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	var in struct {
		Current string `json:"current" binding:"required"`
		New     string `json:"new" binding:"required,min=8"`
	}
	if c.ShouldBindJSON(&in) != nil || len(in.New) > 72 {
		fail(c, 400, "the new password must be 8-72 characters")
		return
	}
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	if !auth.CheckPassword(u.PasswordHash, in.Current) {
		fail(c, 400, "current password is incorrect") // not 401, which would sign you out
		return
	}
	hash, err := auth.HashPassword(in.New)
	if err == nil {
		u.PasswordHash, u.TokenVersion = hash, u.TokenVersion+1
		err = h.DB.Model(&u).Select("password_hash", "token_version").Updates(&u).Error
	}
	if err != nil {
		fail(c, 500, "could not change the password")
		return
	}
	h.respondWithToken(c, http.StatusOK, &u)
}

func (h *Handler) GetNotifications(c *gin.Context) {
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	recent := []struct {
		ID        uint    `json:"id"`
		Subject   string  `json:"subject"`
		CreatedAt string  `json:"created_at"`
		SentAt    *string `json:"sent_at"`
	}{}
	if err := h.DB.Model(&models.EmailNotification{}).Where("recipient = ? AND NOT sensitive", u.Email).Order("id DESC").Limit(20).Find(&recent).Error; err != nil {
		fail(c, 500, "could not load notifications")
		return
	}
	c.JSON(200, gin.H{"email_alerts": !u.AlertsOff, "smtp": h.Cfg.SMTP.Enabled(), "recent": recent})
}

func (h *Handler) SetNotifications(c *gin.Context) {
	var in struct {
		EmailAlerts *bool `json:"email_alerts" binding:"required"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "invalid input")
		return
	}
	if err := h.DB.Model(&models.User{}).Where("id = ?", middleware.UserID(c)).Update("alerts_off", !*in.EmailAlerts).Error; err != nil {
		fail(c, 500, "could not save")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListKeys(c *gin.Context) {
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	keys := []models.APIKey{}
	if err := h.DB.Where("user_id = ? AND token_version = ?", u.ID, u.TokenVersion).Order("created_at DESC").Find(&keys).Error; err != nil {
		fail(c, 500, "could not load keys")
		return
	}
	c.JSON(200, gin.H{"keys": keys})
}

func (h *Handler) CreateKey(c *gin.Context) {
	var in struct {
		Name string `json:"name" binding:"required,max=100"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "enter a name")
		return
	}
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		fail(c, 500, "could not create the key")
		return
	}
	key := "pw_" + hex.EncodeToString(raw)
	if err := h.DB.Create(&models.APIKey{UserID: u.ID, Name: in.Name, Hash: models.HashKey(key), TokenVersion: u.TokenVersion}).Error; err != nil {
		fail(c, 500, "could not create the key")
		return
	}
	c.JSON(201, gin.H{"key": key})
}

func (h *Handler) DeleteKey(c *gin.Context)  { h.deleteOwned(c, &models.APIKey{}) }
func (h *Handler) DeletePage(c *gin.Context) { h.deleteOwned(c, &models.StatusPage{}) }

func (h *Handler) deleteOwned(c *gin.Context, model any) {
	res := h.DB.Where("id::text = ? AND user_id = ?", c.Param("id"), middleware.UserID(c)).Delete(model)
	if res.Error != nil || res.RowsAffected == 0 {
		fail(c, 404, "not found")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListPages(c *gin.Context) {
	pages := []models.StatusPage{}
	if err := h.DB.Where("user_id = ?", middleware.UserID(c)).Order("title").Find(&pages).Error; err != nil {
		fail(c, 500, "could not load status pages")
		return
	}
	c.JSON(200, gin.H{"pages": pages})
}

func (h *Handler) CreatePage(c *gin.Context) {
	var in struct {
		Title      string   `json:"title" binding:"required,max=100"`
		Slug       string   `json:"slug"`
		MonitorIDs []string `json:"monitor_ids" binding:"required,min=1,max=50"`
	}
	if c.ShouldBindJSON(&in) != nil || !slugRe.MatchString(in.Slug) {
		fail(c, 400, "add a title, at least one monitor, and an address of 3-50 lowercase letters, numbers or hyphens")
		return
	}
	p := models.StatusPage{UserID: middleware.UserID(c), Title: in.Title, Slug: in.Slug, MonitorIDs: in.MonitorIDs}
	if err := h.DB.Create(&p).Error; err != nil {
		fail(c, 409, "could not create the page; that address may be taken")
		return
	}
	c.JSON(201, p)
}

// PublicStatus needs no login, so it returns names and states only, never URLs.
func (h *Handler) PublicStatus(c *gin.Context) {
	var p models.StatusPage
	if h.DB.First(&p, "slug = ?", c.Param("slug")).Error != nil {
		fail(c, 404, "status page not found")
		return
	}
	monitors := []struct {
		Name   string `json:"name"`
		Status string `json:"status"`
	}{}
	if err := h.DB.Model(&models.Monitor{}).Where("user_id = ? AND id::text IN ?", p.UserID, p.MonitorIDs).Order("name").Find(&monitors).Error; err != nil {
		fail(c, 500, "could not load status")
		return
	}
	c.JSON(200, gin.H{"title": p.Title, "monitors": monitors})
}

// DeleteAccount removes the user and everything they own, all or nothing.
func (h *Handler) DeleteAccount(c *gin.Context) {
	var in struct {
		Password string `json:"password" binding:"required"`
	}
	if c.ShouldBindJSON(&in) != nil {
		fail(c, 400, "enter your password")
		return
	}
	u, ok := h.currentUser(c)
	if !ok {
		return
	}
	if !auth.CheckPassword(u.PasswordHash, in.Password) {
		fail(c, 400, "password is incorrect")
		return
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		for _, q := range []string{
			// Lock first, so a running check cannot add rows behind the delete.
			`SELECT id FROM monitors WHERE user_id = ? FOR UPDATE`,
			`SELECT id FROM servers WHERE user_id = ? FOR UPDATE`,
			`DELETE FROM incident_updates WHERE incident_id IN (SELECT id FROM incidents WHERE user_id = ?)`,
			`DELETE FROM incidents WHERE user_id = ?`,
			`DELETE FROM check_results WHERE monitor_id IN (SELECT id FROM monitors WHERE user_id = ?)`,
			`DELETE FROM monitors WHERE user_id = ?`,
			`DELETE FROM server_metrics WHERE server_id IN (SELECT id FROM servers WHERE user_id = ?)`,
			`DELETE FROM servers WHERE user_id = ?`,
			`DELETE FROM api_keys WHERE user_id = ?`,
			`DELETE FROM status_pages WHERE user_id = ?`,
		} {
			if err := tx.Exec(q, u.ID).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("recipient = ?", u.Email).Delete(&models.EmailNotification{}).Error; err != nil {
			return err
		}
		return tx.Delete(&u).Error
	})
	if err != nil {
		fail(c, 500, "could not delete the account")
		return
	}
	c.Status(http.StatusNoContent)
}
