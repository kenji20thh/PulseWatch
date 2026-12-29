package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pulsewatch/backend/internal/auth"
	"github.com/pulsewatch/backend/internal/middleware"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
)

const tokenTTL = 24 * time.Hour

type registerInput struct {
	Name     string `json:"name" binding:"required,min=1,max=100"`
	Email    string `json:"email" binding:"required,email,max=254"`
	Password string `json:"password" binding:"required,min=8,max=72"` // bcrypt limit is 72 bytes
}

type loginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Register(c *gin.Context) {
	var in registerInput
	// bcrypt's limit is 72 bytes, and the max tag counts characters.
	if err := c.ShouldBindJSON(&in); err != nil || len(in.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input: name, a valid email and a password of 8-72 characters are required"})
		return
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create account"})
		return
	}
	user := models.User{
		Name:         strings.TrimSpace(in.Name),
		Email:        strings.ToLower(strings.TrimSpace(in.Email)),
		PasswordHash: hash,
		Role:         models.RoleUser,
	}
	if err := h.DB.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			c.JSON(http.StatusConflict, gin.H{"error": "an account with this email already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create account"})
		return
	}
	if err := h.queueVerification(&user); err != nil {
		log.Printf("verification email for user %s: %v", user.ID, err) // they can request another
	}
	h.respondWithToken(c, http.StatusCreated, &user)
}

func (h *Handler) Login(c *gin.Context) {
	var in loginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}
	var user models.User
	err := h.DB.Where("email = ?", strings.ToLower(strings.TrimSpace(in.Email))).First(&user).Error
	// Same message for unknown email and wrong password to avoid account enumeration.
	if err != nil || !auth.CheckPassword(user.PasswordHash, in.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "incorrect email or password"})
		return
	}
	h.respondWithToken(c, http.StatusOK, &user)
}

func (h *Handler) Me(c *gin.Context) {
	var user models.User
	if err := h.DB.First(&user, "id = ?", middleware.UserID(c)).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *Handler) respondWithToken(c *gin.Context, status int, u *models.User) {
	token, err := auth.IssueToken(h.Cfg.JWTSecret, u.ID.String(), u.Role, u.TokenVersion, tokenTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not issue token"})
		return
	}
	c.JSON(status, gin.H{"token": token, "user": u})
}
