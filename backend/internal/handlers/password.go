package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pulsewatch/backend/internal/auth"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

const (
	resetTTL      = time.Hour
	resetCooldown = time.Minute // at most one reset email per account in this time
)

// ForgotPassword emails a reset link. It answers the same way whether or not
// the account exists, so it cannot be used to find out who has signed up.
func (h *Handler) ForgotPassword(c *gin.Context) {
	if !h.Cfg.SMTP.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "email is not set up on this server"})
		return
	}
	var in struct {
		Email string `json:"email" binding:"required,email,max=254"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "enter a valid email address"})
		return
	}
	if err := h.queuePasswordReset(strings.ToLower(strings.TrimSpace(in.Email))); err != nil {
		log.Printf("password reset email: %v", err)
	}
	c.Status(http.StatusNoContent)
}

// queuePasswordReset does nothing for an unknown email or during the cooldown.
func (h *Handler) queuePasswordReset(email string) error {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	token := hex.EncodeToString(raw)
	now := time.Now()

	return h.DB.Transaction(func(tx *gorm.DB) error {
		// A link with more than resetTTL-resetCooldown left was only just sent.
		res := tx.Model(&models.User{}).
			Where("email = ? AND (reset_expires_at IS NULL OR reset_expires_at < ?)", email, now.Add(resetTTL-resetCooldown)).
			Updates(map[string]any{"reset_token_hash": hashToken(token), "reset_expires_at": now.Add(resetTTL)})
		if res.Error != nil || res.RowsAffected == 0 {
			return res.Error
		}
		// The token goes after # so it stays out of web server logs.
		link := strings.TrimRight(h.Cfg.CORSOrigin, "/") + "/reset-password#" + token
		return tx.Create(&models.EmailNotification{
			Recipient:     email,
			Subject:       "[PulseWatch] Reset your password",
			Body:          "Open this link within 1 hour to choose a new password:\n\n" + link + "\n\nIf you did not ask for this, ignore this message. Your password has not changed.",
			Sensitive:     true,
			NextAttemptAt: now,
		}).Error
	})
}

// ResetPassword sets a new password using a one-time token.
func (h *Handler) ResetPassword(c *gin.Context) {
	var in struct {
		Token    string `json:"token" binding:"required,len=64"`
		Password string `json:"password" binding:"required,min=8"`
	}
	// bcrypt's limit is 72 bytes, so count bytes rather than characters.
	if err := c.ShouldBindJSON(&in); err != nil || len(in.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "use a password of 8 to 72 characters and a complete reset link"})
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not reset the password"})
		return
	}
	// One statement, so a token cannot be used twice even by parallel requests.
	res := h.DB.Model(&models.User{}).
		Where("reset_token_hash = ? AND reset_expires_at > ?", hashToken(in.Token), time.Now()).
		Updates(map[string]any{
			"password_hash":    hash,
			"reset_token_hash": "",
			"reset_expires_at": nil,
			"token_version":    gorm.Expr("token_version + 1"),
			// Opening the emailed link proves they own the address.
			"email_verified":    true,
			"verify_token_hash": "",
			"verify_expires_at": nil,
		})
	if res.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not reset the password"})
		return
	}
	if res.RowsAffected == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired link"})
		return
	}
	c.Status(http.StatusNoContent)
}
