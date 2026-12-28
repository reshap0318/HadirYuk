package repositories

import (
	"time"

	"gorm.io/gorm"

	"github.com/reshap0318/hadirYuk/internal/models"
)

// PasswordResetRepository provides database operations for PasswordReset model.
type PasswordResetRepository struct {
	*GenericRepository[models.PasswordReset]
}

// NewPasswordResetRepository creates a new PasswordResetRepository.
func NewPasswordResetRepository(db *gorm.DB) *PasswordResetRepository {
	return &PasswordResetRepository{
		GenericRepository: NewGenericRepository(db, &models.PasswordReset{}),
	}
}

// Use marks the token of a reset link as used and returns it, or gorm.ErrRecordNotFound if it is unknown,
// expired or used. One statement, so that a link works once even with two requests at the same time.
func (r *PasswordResetRepository) Use(tx *gorm.DB, token string) (*models.PasswordReset, error) {
	result := tx.Model(&models.PasswordReset{}).
		Where("token = ? AND used = ? AND expires_at > ?", token, false, time.Now()).
		Update("used", true)
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var reset models.PasswordReset
	return &reset, tx.Where("token = ?", token).First(&reset).Error
}

// InvalidateByEmail marks all password reset tokens for an email as used.
func (r *PasswordResetRepository) InvalidateByEmail(tx *gorm.DB, email string) error {
	return tx.Model(&models.PasswordReset{}).Where("email = ? AND used = ?", email, false).Update("used", true).Error
}
