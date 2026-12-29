package handlers

import (
	"errors"

	"github.com/google/uuid"
	"github.com/pulsewatch/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errLimitReached = errors.New("account limit reached")

// createWithinLimit saves record unless the user already owns limit rows of its type.
// Locking the user's row makes parallel requests take turns, so none can pass the limit.
func (h *Handler) createWithinLimit(userID uuid.UUID, limit int, record any) error {
	return h.DB.Transaction(func(tx *gorm.DB) error {
		var user models.User
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").First(&user, "id = ?", userID).Error; err != nil {
			return err
		}
		var owned int64
		if err := tx.Model(record).Where("user_id = ?", userID).Count(&owned).Error; err != nil {
			return err
		}
		if owned >= int64(limit) {
			return errLimitReached
		}
		return tx.Create(record).Error
	})
}
