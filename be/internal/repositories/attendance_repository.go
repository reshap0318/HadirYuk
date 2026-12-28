package repositories

import (
	"errors"
	"time"

	"github.com/reshap0318/hadirYuk/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AttendanceRepository struct {
	*GenericRepository[models.Attendance]
}

func NewAttendanceRepository(db *gorm.DB) *AttendanceRepository {
	return &AttendanceRepository{
		GenericRepository: NewGenericRepository(db, &models.Attendance{}),
	}
}

// ErrSessionClosed means the session already has a check-out.
var ErrSessionClosed = errors.New("attendance session already closed")

// preloadAttendance loads the relations. A deleted shift or user is loaded too: the hours are still
// needed to calculate the attendances that used the shift, the name to tell whose row it is.
func preloadAttendance(query *gorm.DB, preloads []string) *gorm.DB {
	for _, preload := range preloads {
		if preload == "Shift" || preload == "User" {
			query = query.Preload(preload, func(db *gorm.DB) *gorm.DB { return db.Unscoped() })
		} else {
			query = query.Preload(preload)
		}
	}
	return query
}

// FindByUserDateRange finds attendance records for a specific user from one date to another (inclusive).
func (r *AttendanceRepository) FindByUserDateRange(tx *gorm.DB, userID uint, from, to time.Time, preloads ...string) ([]models.Attendance, error) {
	db := r.getDB(tx)
	var attendances []models.Attendance

	query := db.Model(&models.Attendance{}).
		Where("user_id = ? AND date BETWEEN ? AND ?", userID, from.Format("2006-01-02"), to.Format("2006-01-02")).
		Order("date, id")

	if err := preloadAttendance(query, preloads).Find(&attendances).Error; err != nil {
		return nil, err
	}

	return attendances, nil
}

// FindByIDWithShift finds an attendance record with its shift, also when the shift was deleted.
func (r *AttendanceRepository) FindByIDWithShift(tx *gorm.DB, id uint) (*models.Attendance, error) {
	var attendance models.Attendance
	if err := preloadAttendance(r.getDB(tx), []string{"Shift"}).First(&attendance, id).Error; err != nil {
		return nil, err
	}
	return &attendance, nil
}

// FindForUpdate reads an attendance and locks its row until tx ends.
func (r *AttendanceRepository) FindForUpdate(tx *gorm.DB, id uint) (*models.Attendance, error) {
	var attendance models.Attendance
	if err := r.getDB(tx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&attendance, id).Error; err != nil {
		return nil, err
	}
	return &attendance, nil
}

// CreateCorrection adds an entry to the correction log.
func (r *AttendanceRepository) CreateCorrection(tx *gorm.DB, correction *models.AttendanceCorrection) error {
	return r.getDB(tx).Create(correction).Error
}

// FindCorrections lists the corrections of an attendance, newest first, with who made them.
func (r *AttendanceRepository) FindCorrections(tx *gorm.DB, attendanceID uint) ([]models.AttendanceCorrection, error) {
	var corrections []models.AttendanceCorrection
	err := r.getDB(tx).
		Preload("Corrector", func(db *gorm.DB) *gorm.DB { return db.Unscoped() }).
		Where("attendance_id = ?", attendanceID).
		Order("id DESC"). // ids are given inside the row lock, created_at before it
		Find(&corrections).Error
	return corrections, err
}

// FindDepartments lists the departments of the users that are not deleted.
func (r *AttendanceRepository) FindDepartments(tx *gorm.DB) ([]string, error) {
	departments := []string{}
	err := r.getDB(tx).Model(&models.UserProfile{}).
		Joins("JOIN users ON users.id = user_profiles.user_id AND users.deleted_at IS NULL").
		Where("TRIM(department) <> ''").
		Distinct("department").Order("department").
		Pluck("department", &departments).Error
	return departments, err
}

// CloseSession saves a check-out only while the session is still open, so that of two check-outs
// sent at the same moment the second cannot overwrite the first. Returns ErrSessionClosed if it lost.
func (r *AttendanceRepository) CloseSession(tx *gorm.DB, id uint, update map[string]interface{}) (*models.Attendance, error) {
	db := r.getDB(tx)

	res := db.Model(&models.Attendance{}).Where("id = ? AND time_out IS NULL", id).Updates(update)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrSessionClosed
	}

	var attendance models.Attendance
	if err := db.First(&attendance, id).Error; err != nil {
		return nil, err
	}
	return &attendance, nil
}

// KeepShiftHours records the hours of a shift, before they change, on its attendances that have none:
// rows written by a version without these columns.
func (r *AttendanceRepository) KeepShiftHours(tx *gorm.DB, shift *models.Shift) error {
	return r.getDB(tx).Model(&models.Attendance{}).
		Where("shift_id = ? AND shift_start = ''", shift.ID).
		UpdateColumns(map[string]interface{}{"shift_start": shift.StartTime, "shift_end": shift.EndTime}).Error
}

// FindActiveSessionByUserID finds the active session (TimeIn != nil AND TimeOut == nil) for a user across ALL dates.
func (r *AttendanceRepository) FindActiveSessionByUserID(tx *gorm.DB, userID uint, preloads ...string) (*models.Attendance, error) {
	db := r.getDB(tx)
	var attendance models.Attendance

	query := db.Model(&attendance).
		Where("user_id = ? AND time_in IS NOT NULL AND time_out IS NULL", userID)

	query = preloadAttendance(query, preloads)

	err := query.First(&attendance).Error
	if err != nil {
		return nil, err
	}

	return &attendance, nil
}

// FindHistory finds attendance records with filters and pagination.
func (r *AttendanceRepository) FindHistory(tx *gorm.DB, userID uint, dateFrom, dateTo *string, status string, page, pageSize int, preloads ...string) (*PagedResult[models.Attendance], error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	db := r.getDB(tx)
	query := db.Model(&models.Attendance{}).Where("user_id = ?", userID)

	if dateFrom != nil {
		query = query.Where("date >= ?", *dateFrom)
	}
	if dateTo != nil {
		query = query.Where("date <= ?", *dateTo)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query = preloadAttendance(query, preloads)

	query = query.Order("date DESC, time_in DESC, id DESC")

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Pagination
	offset := (page - 1) * pageSize
	var attendances []models.Attendance
	if err := query.Limit(pageSize).Offset(offset).Find(&attendances).Error; err != nil {
		return nil, err
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	return &PagedResult[models.Attendance]{
		Data:       attendances,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// FindHistoryAll finds attendance records with filters and pagination, for all users or one user or department.
func (r *AttendanceRepository) FindHistoryAll(tx *gorm.DB, userID *uint, department string, dateFrom, dateTo *string, status string, page, pageSize int, preloads ...string) (*PagedResult[models.Attendance], error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	db := r.getDB(tx)
	query := db.Model(&models.Attendance{})

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	if department != "" {
		query = query.Where("user_id IN (SELECT user_id FROM user_profiles WHERE department = ?)", department)
	}
	if dateFrom != nil {
		query = query.Where("date >= ?", *dateFrom)
	}
	if dateTo != nil {
		query = query.Where("date <= ?", *dateTo)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query = preloadAttendance(query, preloads)

	query = query.Order("date DESC, time_in DESC, id DESC")

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Pagination
	offset := (page - 1) * pageSize
	var attendances []models.Attendance
	if err := query.Limit(pageSize).Offset(offset).Find(&attendances).Error; err != nil {
		return nil, err
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	return &PagedResult[models.Attendance]{
		Data:       attendances,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// FindMonthlyStats calculates monthly attendance statistics for a user.
func (r *AttendanceRepository) FindMonthlyStats(tx *gorm.DB, userID uint, year, month int) (present, late, absent, totalOvertime int, avgDurationMins float64, err error) {
	db := r.getDB(tx)
	startDate := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.Local)
	endDate := startDate.AddDate(0, 1, 0)

	type Stats struct {
		Present            int     `gorm:"column:present"`
		Late               int     `gorm:"column:late"`
		Absent             int     `gorm:"column:absent"`
		Overtime           int     `gorm:"column:overtime"`
		AvgDurationMinutes float64 `gorm:"column:avg_duration_minutes"`
	}

	var stats Stats
	err = db.Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN status = 'present' THEN 1 ELSE 0 END), 0) as present,
			COALESCE(SUM(CASE WHEN status = 'late' THEN 1 ELSE 0 END), 0) as late,
			COALESCE(SUM(CASE WHEN status = 'absent' THEN 1 ELSE 0 END), 0) as absent,
			COALESCE(SUM(overtime_minutes), 0) as overtime,
			COALESCE(AVG(CASE WHEN status IN ('present', 'late') AND duration_minutes > 0 THEN duration_minutes ELSE NULL END), 0) as avg_duration_minutes
		FROM attendances
		WHERE user_id = ? AND date >= ? AND date < ? AND deleted_at IS NULL
	`, userID, startDate, endDate).Scan(&stats).Error

	return stats.Present, stats.Late, stats.Absent, stats.Overtime, stats.AvgDurationMinutes, err
}

// FindByDateAll finds all attendance records for a specific date.
func (r *AttendanceRepository) FindByDateAll(tx *gorm.DB, date time.Time, preloads ...string) ([]models.Attendance, error) {
	db := r.getDB(tx)
	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	endOfDay := startOfDay.Add(24 * time.Hour)

	query := db.Model(&models.Attendance{}).
		Where("date >= ? AND date < ?", startOfDay, endOfDay)

	query = preloadAttendance(query, preloads)

	var attendances []models.Attendance
	if err := query.Find(&attendances).Error; err != nil {
		return nil, err
	}
	return attendances, nil
}

// lateQuery selects the late attendance records that match the filters.
func (r *AttendanceRepository) lateQuery(tx *gorm.DB, dateFrom, dateTo *string, userID *uint) *gorm.DB {
	query := r.getDB(tx).Model(&models.Attendance{}).Where("status = ?", "late")

	if dateFrom != nil {
		query = query.Where("date >= ?", *dateFrom)
	}
	if dateTo != nil {
		query = query.Where("date <= ?", *dateTo)
	}
	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}
	return query
}

// LateDay is the number of late records and late minutes on one date.
type LateDay struct {
	Date         time.Time
	LateCount    int
	TotalMinutes int
}

// FindLateTrend sums all late records that match the filters per date. Deleted shifts count too.
func (r *AttendanceRepository) FindLateTrend(tx *gorm.DB, dateFrom, dateTo *string, userID *uint) ([]LateDay, error) {
	var days []LateDay
	err := r.lateQuery(tx, dateFrom, dateTo, userID).
		Joins("LEFT JOIN shifts ON shifts.id = attendances.shift_id").
		Select(`date, COUNT(*) AS late_count,
			COALESCE(SUM(GREATEST(0, TIMESTAMPDIFF(MINUTE, TIMESTAMP(date, COALESCE(NULLIF(shift_start, ''), shifts.start_time)), time_in))), 0) AS total_minutes`).
		Group("date").Order("date").Scan(&days).Error
	return days, err
}

// FindLateStats finds late attendance records with filters.
func (r *AttendanceRepository) FindLateStats(tx *gorm.DB, dateFrom, dateTo *string, userID *uint, page, pageSize int, preloads ...string) (*PagedResult[models.Attendance], error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	query := r.lateQuery(tx, dateFrom, dateTo, userID)

	query = preloadAttendance(query, preloads)

	query = query.Order("date DESC, time_in DESC, id DESC")

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	// Pagination
	offset := (page - 1) * pageSize
	var attendances []models.Attendance
	if err := query.Limit(pageSize).Offset(offset).Find(&attendances).Error; err != nil {
		return nil, err
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	return &PagedResult[models.Attendance]{
		Data:       attendances,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}
