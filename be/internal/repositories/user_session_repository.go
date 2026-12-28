package repositories

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/reshap0318/hadirYuk/internal/models"
)

// UserSessionRepository provides database operations for UserSession model.
type UserSessionRepository struct {
	*GenericRepository[models.UserSession]
}

// NewUserSessionRepository creates a new UserSessionRepository.
func NewUserSessionRepository(db *gorm.DB) *UserSessionRepository {
	return &UserSessionRepository{
		GenericRepository: NewGenericRepository(db, &models.UserSession{}),
	}
}

// maxSessionsPerUser is how many logins of one user stay active; a new one ends the oldest.
const maxSessionsPerUser = 20

// Start stores a session for a user whose password was just checked. It returns gorm.ErrRecordNotFound if the
// password changed or the user was deleted since: the row lock keeps such a change from missing this session.
// The lock is exclusive, so that parallel logins of one user do not deadlock while they delete the oldest sessions.
func (r *UserSessionRepository) Start(user *models.User, expiresAt time.Time) (*models.UserSession, error) {
	session := &models.UserSession{UserID: user.ID, ExpiresAt: expiresAt}
	err := r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").
			Where("id = ? AND password = ?", user.ID, user.Password).First(&models.User{}).Error; err != nil {
			return err
		}
		if err := tx.Create(session).Error; err != nil {
			return err
		}

		// Deleted by primary key: a range over user_id would also lock the gap where other users log in.
		var oldest []uint
		if err := tx.Model(&models.UserSession{}).Where("user_id = ?", user.ID).Order("id DESC").
			Offset(maxSessionsPerUser).Limit(100).Pluck("id", &oldest).Error; err != nil || len(oldest) == 0 {
			return err
		}
		return tx.Delete(&models.UserSession{}, oldest).Error
	})
	if err != nil {
		return nil, err
	}
	return session, nil
}

// IsActive reports whether the session belongs to the user and has not ended or expired.
func (r *UserSessionRepository) IsActive(id, userID uint) (bool, error) {
	return r.ExistsByCondition(nil, "id = ? AND user_id = ? AND expires_at > ?", id, userID, time.Now())
}

// DeleteByUser ends all sessions of a user.
func (r *UserSessionRepository) DeleteByUser(tx *gorm.DB, userID uint) error {
	return r.getDB(tx).Where("user_id = ?", userID).Delete(&models.UserSession{}).Error
}

// DeleteExpired removes the sessions that nobody can use any more.
func (r *UserSessionRepository) DeleteExpired() error {
	return r.DB.Where("expires_at <= ?", time.Now()).Delete(&models.UserSession{}).Error
}
