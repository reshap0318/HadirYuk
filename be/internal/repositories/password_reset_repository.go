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

// FindUsable finds a reset link by its token, or gorm.ErrRecordNotFound if it is unknown, expired or used.
func (r *PasswordResetRepository) FindUsable(token string) (*models.PasswordReset, error) {
	var reset models.PasswordReset
	err := r.DB.Where("token = ? AND used = ? AND expires_at > ?", token, false, time.Now()).First(&reset).Error
	return &reset, err
}

// Use marks a reset link as used, or returns gorm.ErrRecordNotFound if another request already did.
func (r *PasswordResetRepository) Use(tx *gorm.DB, id uint) error {
	result := tx.Model(&models.PasswordReset{}).Where("id = ? AND used = ?", id, false).Update("used", true)
	if result.Error == nil && result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

// InvalidateByEmail marks all password reset tokens for an email as used.
func (r *PasswordResetRepository) InvalidateByEmail(tx *gorm.DB, email string) error {
	return tx.Model(&models.PasswordReset{}).Where("email = ? AND used = ?", email, false).Update("used", true).Error
}
