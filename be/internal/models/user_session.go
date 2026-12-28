package models

import "time"

// UserSession represents one login of a user on one device.
type UserSession struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	ExpiresAt time.Time `gorm:"not null;index" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// TableName specifies the table name for UserSession model.
func (UserSession) TableName() string {
	return "user_sessions"
}
