package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pulsewatch/backend/internal/middleware"
	"github.com/pulsewatch/backend/internal/models"
)

// queueVerification stores a new one-time token and queues the email with its link.
func (h *Handler) queueVerification(u *models.User) error {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	token := hex.EncodeToString(raw)
	expires := time.Now().Add(24 * time.Hour)
	if err := h.DB.Model(u).Updates(map[string]any{"verify_token_hash": hashToken(token), "verify_expires_at": expires}).Error; err != nil {
		return err
	}
	// The token goes after # so it stays out of web server logs.
	link := strings.TrimRight(h.Cfg.CORSOrigin, "/") + "/verify#" + token
	return h.DB.Create(&models.EmailNotification{
		Recipient:     u.Email,
		Subject:       "[PulseWatch] Verify your email",
		Body:          "Open this link within 24 hours to verify your email:\n\n" + link + "\n\nIf you did not sign up, ignore this message.",
		NextAttemptAt: time.Now(),
	}).Error
}

func (h *Handler) SendVerification(c *gin.Context) {
	if !h.Cfg.SMTP.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "email is not set up on this server"})
		return
	}
	var user models.User
	if err := h.DB.First(&user, "id = ?", middleware.UserID(c)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	if !user.EmailVerified {
		if err := h.queueVerification(&user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "could not send the email"})
			return
		}
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) VerifyEmail(c *gin.Context) {
	var in struct {
		Token string `json:"token" binding:"required,len=64"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired link"})
		return
	}
	res := h.DB.Model(&models.User{}).
		Where("verify_token_hash = ? AND verify_expires_at > ?", hashToken(in.Token), time.Now()).
		Updates(map[string]any{"email_verified": true, "verify_token_hash": "", "verify_expires_at": nil})
	if res.Error != nil || res.RowsAffected == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired link"})
		return
	}
	c.Status(http.StatusNoContent)
}
