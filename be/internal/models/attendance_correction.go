package models

import "time"

// AttendanceValues are the values of an attendance that a correction changes.
type AttendanceValues struct {
	TimeIn          *time.Time `json:"time_in"`
	TimeOut         *time.Time `json:"time_out"`
	Status          string     `json:"status"`
	StatusOut       string     `json:"status_out"`
	DurationMinutes int        `json:"duration_minutes"`
	OvertimeMinutes int        `json:"overtime_minutes"`
}

// AttendanceCorrection is one HR correction. It is never updated or deleted.
type AttendanceCorrection struct {
	ID           uint             `gorm:"primaryKey"`
	AttendanceID uint             `gorm:"not null;index"`
	CorrectedBy  uint             `gorm:"not null"`
	Reason       string           `gorm:"type:text;not null"`
	CreatedAt    time.Time        `gorm:"not null"`
	Old          AttendanceValues `gorm:"embedded;embeddedPrefix:old_"`
	New          AttendanceValues `gorm:"embedded;embeddedPrefix:new_"`

	Corrector User `gorm:"foreignKey:CorrectedBy"`
}
