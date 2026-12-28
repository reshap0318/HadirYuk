package repositories

import (
	"time"

	"github.com/reshap0318/hadirYuk/internal/models"
	"gorm.io/gorm"
)

type UserShiftAssignmentRepository struct {
	*GenericRepository[models.UserShiftAssignment]
}

func NewUserShiftAssignmentRepository(db *gorm.DB) *UserShiftAssignmentRepository {
	return &UserShiftAssignmentRepository{
		GenericRepository: NewGenericRepository(db, &models.UserShiftAssignment{}),
	}
}

// FindByUserID finds the active shift assignment for a user that is valid today.
func (r *UserShiftAssignmentRepository) FindByUserID(tx *gorm.DB, userID uint, preloads ...string) (*models.UserShiftAssignment, error) {
	db := r.getDB(tx)
	var instance *models.UserShiftAssignment

	now := time.Now()
	todayStr := now.Format("2006-01-02")

	query := db.Model(&instance).
		Where("user_id = ? AND is_active = ?", userID, true).
		Where("start_date <= ?", todayStr).
		Where("end_date IS NULL OR end_date >= ?", todayStr)

	for _, preload := range preloads {
		query = query.Preload(preload)
	}

	if err := query.First(&instance).Error; err != nil {
		return nil, err
	}
	return instance, nil
}

// FindAllActiveForUserDate finds all active shift assignments for a user on a given date.
func (r *UserShiftAssignmentRepository) FindAllActiveForUserDate(tx *gorm.DB, userID uint, date time.Time, preloads ...string) ([]models.UserShiftAssignment, error) {
	db := r.getDB(tx)
	dateStr := date.Format("2006-01-02")

	query := db.Model(&models.UserShiftAssignment{}).
		Where("user_id = ? AND is_active = ?", userID, true).
		Where("start_date <= ?", dateStr).
		Where("end_date IS NULL OR end_date >= ?", dateStr).
		Where("shift_id IN (?)", db.Model(&models.Shift{}).Select("id"))

	for _, preload := range preloads {
		query = query.Preload(preload)
	}

	var assignments []models.UserShiftAssignment
	if err := query.Find(&assignments).Error; err != nil {
		return nil, err
	}
	return assignments, nil
}

// IsShiftInUse reports whether a current or future active assignment of a non-deleted user uses the shift.
// Yesterday still counts: a night shift may be running and the nightly job has yet to record absences.
func (r *UserShiftAssignmentRepository) IsShiftInUse(tx *gorm.DB, shiftID uint) (bool, error) {
	var count int64
	err := r.getDB(tx).Model(&models.UserShiftAssignment{}).
		Joins("JOIN users ON users.id = user_shift_assignments.user_id AND users.deleted_at IS NULL").
		Where("shift_id = ? AND is_active = ?", shiftID, true).
		Where("end_date IS NULL OR end_date >= ?", time.Now().AddDate(0, 0, -1).Format("2006-01-02")).
		Count(&count).Error
	return count > 0, err
}

// FindByUserIDWithHistory finds all shift assignments for a user (including inactive).
func (r *UserShiftAssignmentRepository) FindByUserIDWithHistory(tx *gorm.DB, userID uint, opts *QueryOptions, preloads ...string) (*PagedResult[models.UserShiftAssignment], error) {
	db := r.getDB(tx)
	var instance *models.UserShiftAssignment
	query := db.Model(&instance).Where("user_id = ?", userID)

	for _, preload := range preloads {
		query = query.Preload(preload)
	}

	query = r.applyOptions(query, opts)

	var total int64
	if err := query.Model(&instance).Count(&total).Error; err != nil {
		return nil, err
	}

	page := 1
	pageSize := 10
	if opts != nil {
		if opts.Page > 0 {
			page = opts.Page
		}
		if opts.PageSize > 0 {
			pageSize = opts.PageSize
		}
	}

	if pageSize > 0 {
		offset := (page - 1) * pageSize
		query = query.Limit(pageSize).Offset(offset)
	}

	datas := []models.UserShiftAssignment{}
	if err := query.Find(&datas).Error; err != nil {
		return nil, err
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	return &PagedResult[models.UserShiftAssignment]{
		Data:       datas,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// FindOverlappingAssignments finds active assignments for a user+shift that overlap with a given period.
// Overlap condition: new_start <= existing_end AND new_end >= existing_start
// endDate of nil means ongoing (treated as infinity).
// excludeID is used to skip the current record during updates (pass 0 to include all).
func (r *UserShiftAssignmentRepository) FindOverlappingAssignments(tx *gorm.DB, userID uint, shiftID uint, startDate time.Time, endDate *time.Time, excludeID uint) ([]models.UserShiftAssignment, error) {
	db := r.getDB(tx)

	// Build overlap query:
	// (existing.end_date IS NULL OR new_start <= existing.end_date)
	// AND (new_end IS NULL OR existing.start_date <= new_end)
	query := db.Model(&models.UserShiftAssignment{}).
		Where("user_id = ? AND shift_id = ? AND is_active = ?", userID, shiftID, true)

	// Overlap: new_start <= existing_end (or existing_end is NULL/ongoing)
	if endDate == nil {
		// New assignment is ongoing — overlaps with anything that has not ended before new_start
		query = query.Where("end_date IS NULL OR ? <= end_date", startDate)
	} else {
		// New assignment has end date
		query = query.Where("(end_date IS NULL OR ? <= end_date) AND start_date <= ?", startDate, *endDate)
	}

	// Exclude current record during updates
	if excludeID > 0 {
		query = query.Where("id != ?", excludeID)
	}

	var assignments []models.UserShiftAssignment
	if err := query.Find(&assignments).Error; err != nil {
		return nil, err
	}
	return assignments, nil
}

// FindAllActiveForUserDateRange finds all active shift assignments for a user within a date range.
func (r *UserShiftAssignmentRepository) FindAllActiveForUserDateRange(tx *gorm.DB, userID uint, startDate, endDate time.Time, preloads ...string) ([]models.UserShiftAssignment, error) {
	db := r.getDB(tx)
	startStr := startDate.Format("2006-01-02")
	endStr := endDate.Format("2006-01-02")

	query := db.Model(&models.UserShiftAssignment{}).
		Where("user_id = ? AND is_active = ?", userID, true).
		Where("start_date <= ?", endStr).
		Where("end_date IS NULL OR end_date >= ?", startStr).
		Where("shift_id IN (?)", db.Model(&models.Shift{}).Select("id"))

	for _, preload := range preloads {
		query = query.Preload(preload)
	}

	var assignments []models.UserShiftAssignment
	if err := query.Find(&assignments).Error; err != nil {
		return nil, err
	}
	return assignments, nil
}

// FindAllInDateRange finds all active assignments for all users within a date range.
func (r *UserShiftAssignmentRepository) FindAllInDateRange(tx *gorm.DB, startDate, endDate time.Time, preloads ...string) ([]models.UserShiftAssignment, error) {
	db := r.getDB(tx)
	startStr := startDate.Format("2006-01-02")
	endStr := endDate.Format("2006-01-02")

	query := db.Model(&models.UserShiftAssignment{}).
		Where("is_active = ?", true).
		Where("start_date <= ?", endStr).
		Where("end_date IS NULL OR end_date >= ?", startStr).
		// Deleting a user or shift leaves its assignments behind.
		Where("user_id IN (?) AND shift_id IN (?)", db.Model(&models.User{}).Select("id"), db.Model(&models.Shift{}).Select("id"))

	for _, preload := range preloads {
		query = query.Preload(preload)
	}

	var assignments []models.UserShiftAssignment
	if err := query.Find(&assignments).Error; err != nil {
		return nil, err
	}
	return assignments, nil
}

// FindAllWithSearch finds all assignments with search on user name, email, and shift name.
func (r *UserShiftAssignmentRepository) FindAllWithSearch(tx *gorm.DB, opts *QueryOptions, userID *uint, startDate, endDate *time.Time) (*PagedResult[models.UserShiftAssignment], error) {
	db := r.getDB(tx)
	var instance *models.UserShiftAssignment

	query := db.Model(&instance)

	// Preload relations
	for _, preload := range opts.Preloads {
		query = query.Preload(preload)
	}

	if userID != nil {
		query = query.Where("user_shift_assignments.user_id = ?", *userID)
	}

	// Search with JOINs
	if opts.Search != "" {
		searchPattern := "%" + opts.Search + "%"
		query = query.Joins("LEFT JOIN users ON users.id = user_shift_assignments.user_id").
			Joins("LEFT JOIN shifts ON shifts.id = user_shift_assignments.shift_id").
			Where("users.name LIKE ? OR users.email LIKE ? OR shifts.name LIKE ?", searchPattern, searchPattern, searchPattern)
	}

	// Date range filter (overlap logic)
	if startDate != nil && endDate != nil {
		query = query.Where(
			"user_shift_assignments.start_date <= ? AND (user_shift_assignments.end_date IS NULL OR user_shift_assignments.end_date >= ?)",
			endDate.Format("2006-01-02"), startDate.Format("2006-01-02"),
		)
	} else if startDate != nil {
		query = query.Where("user_shift_assignments.end_date IS NULL OR user_shift_assignments.end_date >= ?", startDate.Format("2006-01-02"))
	} else if endDate != nil {
		query = query.Where("user_shift_assignments.start_date <= ?", endDate.Format("2006-01-02"))
	}

	// Sorting
	if opts.SortBy != "" {
		order := "ASC"
		if opts.Order == "DESC" {
			order = "DESC"
		}
		query = query.Order("user_shift_assignments." + opts.SortBy + " " + order)
	} else {
		query = query.Order("user_shift_assignments.id DESC")
	}

	// Count total
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	page := 1
	pageSize := 10
	if opts.Page > 0 {
		page = opts.Page
	}
	if opts.PageSize > 0 {
		pageSize = opts.PageSize
	}

	// Pagination
	if pageSize > 0 {
		offset := (page - 1) * pageSize
		query = query.Limit(pageSize).Offset(offset)
	}

	datas := []models.UserShiftAssignment{}
	if err := query.Find(&datas).Error; err != nil {
		return nil, err
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize != 0 {
		totalPages++
	}

	return &PagedResult[models.UserShiftAssignment]{
		Data:       datas,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}
