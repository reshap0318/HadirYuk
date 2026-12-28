package services

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/reshap0318/hadirYuk/internal/dtos"
	"github.com/reshap0318/hadirYuk/internal/helpers"
	"github.com/reshap0318/hadirYuk/internal/models"
	"github.com/reshap0318/hadirYuk/internal/repositories"
)

// parseAssignmentDates reads DATE values in server time: a UTC midnight compares later than
// the same DATE in the database. An empty end means ongoing.
func parseAssignmentDates(start, end string) (time.Time, *time.Time, error) {
	startDate, err := time.ParseInLocation("2006-01-02", start, time.Local)
	if err != nil {
		return time.Time{}, nil, &helpers.FieldError{Field: "start_date", Message: "Format tanggal tidak valid, gunakan YYYY-MM-DD"}
	}
	if end == "" {
		return startDate, nil, nil
	}
	endDate, err := time.ParseInLocation("2006-01-02", end, time.Local)
	if err != nil {
		return time.Time{}, nil, &helpers.FieldError{Field: "end_date", Message: "Format tanggal tidak valid, gunakan YYYY-MM-DD"}
	}
	if endDate.Before(startDate) {
		return time.Time{}, nil, &helpers.FieldError{Field: "end_date", Message: "Tanggal selesai tidak boleh sebelum tanggal mulai"}
	}
	return startDate, &endDate, nil
}

// ShiftAssignToUser assigns a shift to a user.
func (s *Services) ShiftAssignToUser(ctx context.Context, req dtos.ShiftAssignmentRequest) (*dtos.ShiftAssignmentDTO, error) {
	s.Logger.LogStart("ShiftAssignToUser", "Assigning shift to user ID: %d, shift ID: %d", req.UserID, req.ShiftID)

	// Check user exists
	user, err := s.repo.User.FindByID(nil, req.UserID)
	if err != nil {
		s.Logger.LogEndWithError("ShiftAssignToUser", "User not found: %v", err)
		return nil, &helpers.FieldError{Field: "user_id", Message: "User not found"}
	}

	// Check shift exists
	shift, err := s.repo.Shift.FindByID(nil, req.ShiftID)
	if err != nil {
		s.Logger.LogEndWithError("ShiftAssignToUser", "Shift not found: %v", err)
		return nil, &helpers.FieldError{Field: "shift_id", Message: "Shift not found"}
	}

	startDate, endDate, err := parseAssignmentDates(req.StartDate, req.EndDate)
	if err != nil {
		s.Logger.LogEndWithError("ShiftAssignToUser", "Invalid dates: %v", err)
		return nil, err
	}

	// Check for overlapping active assignment (same user + shift)
	overlapping, err := s.repo.UserShiftAssignment.FindOverlappingAssignments(nil, req.UserID, req.ShiftID, startDate, endDate, 0)
	if err != nil {
		s.Logger.LogEndWithError("ShiftAssignToUser", "Failed to check existing assignment: %v", err)
		return nil, err
	}
	if len(overlapping) > 0 {
		s.Logger.LogEndWithError("ShiftAssignToUser", "User already has an overlapping shift assignment for this period")
		return nil, &helpers.FieldError{Field: "start_date", Message: "User already has an overlapping shift assignment for this period"}
	}

	assignment := &models.UserShiftAssignment{
		UserID:    req.UserID,
		ShiftID:   req.ShiftID,
		StartDate: startDate,
		IsActive:  true,
		EndDate:   endDate,
	}

	var result *models.UserShiftAssignment
	res, err := s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
		var err error
		result, err = s.repo.UserShiftAssignment.Create(tx, assignment)
		if err != nil {
			return nil, err
		}

		_ = s.NotificationCreate(ctx, &NotificationCreateParams{
			Type:    "success",
			Title:   "Shift Assigned",
			Message: fmt.Sprintf("Shift %s assigned to %s", shift.Name, user.Name),
			Data: map[string]interface{}{
				"user_id":  req.UserID,
				"shift_id": req.ShiftID,
				"user":     user.Name,
				"shift":    shift.Name,
			},
		})

		return result, nil
	})
	if err != nil {
		s.Logger.LogEndWithError("ShiftAssignToUser", "Failed to assign shift: %v", err)
		return nil, err
	}

	result = res.(*models.UserShiftAssignment)
	dto := dtos.ToShiftAssignmentDTO(result)
	s.Logger.LogEnd("ShiftAssignToUser", "Shift assigned: user ID %d, shift ID %d", req.UserID, req.ShiftID)
	return &dto, nil
}

// ShiftBulkAssign assigns a shift to multiple users at once.
func (s *Services) ShiftBulkAssign(ctx context.Context, req dtos.ShiftBulkAssignRequest) (*dtos.ShiftBulkAssignResponse, error) {
	s.Logger.LogStart("ShiftBulkAssign", "Bulk assigning shift ID: %d to %d users", req.Shift, len(req.Users))

	// Check shift exists
	shift, err := s.repo.Shift.FindByID(nil, req.Shift)
	if err != nil {
		s.Logger.LogEndWithError("ShiftBulkAssign", "Shift not found: %v", err)
		return nil, &helpers.FieldError{Field: "shift", Message: "Shift not found"}
	}

	startDate, endDate, err := parseAssignmentDates(req.StartDate, req.EndDate)
	if err != nil {
		s.Logger.LogEndWithError("ShiftBulkAssign", "Invalid dates: %v", err)
		return nil, err
	}

	result := &dtos.ShiftBulkAssignResponse{
		Assigned: []dtos.ShiftAssignmentDTO{},
		Skipped:  []dtos.ShiftAssignSkippedDTO{},
	}
	skip := func(userID uint, name, reason string) {
		s.Logger.LogWarn("ShiftBulkAssign", "Skipping user ID: %d: %s", userID, reason)
		result.Skipped = append(result.Skipped, dtos.ShiftAssignSkippedDTO{UserID: userID, Name: name, Reason: reason})
	}

	for _, userID := range req.Users {
		// Check user exists
		user, err := s.repo.User.FindByID(nil, userID)
		if err != nil {
			skip(userID, "", "Karyawan tidak ditemukan")
			continue
		}

		// Check for overlapping active assignment (same user + shift)
		overlapping, err := s.repo.UserShiftAssignment.FindOverlappingAssignments(nil, userID, req.Shift, startDate, endDate, 0)
		if err != nil {
			s.Logger.LogWarn("ShiftBulkAssign", "Failed to check existing assignment for user ID: %d: %v", userID, err)
			skip(userID, user.Name, "Gagal memeriksa penugasan yang sudah ada")
			continue
		}
		if len(overlapping) > 0 {
			skip(userID, user.Name, "Sudah punya penugasan shift ini pada periode tersebut")
			continue
		}

		assignment := &models.UserShiftAssignment{
			UserID:    userID,
			ShiftID:   req.Shift,
			StartDate: startDate,
			IsActive:  true,
			EndDate:   endDate,
		}

		var created *models.UserShiftAssignment
		res, txErr := s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
			var err error
			created, err = s.repo.UserShiftAssignment.Create(tx, assignment)
			if err != nil {
				return nil, err
			}

			_ = s.NotificationCreate(ctx, &NotificationCreateParams{
				Type:    "success",
				Title:   "Shift Assigned",
				Message: fmt.Sprintf("Shift %s assigned to %s", shift.Name, user.Name),
				Data: map[string]interface{}{
					"user_id":  userID,
					"shift_id": req.Shift,
					"user":     user.Name,
					"shift":    shift.Name,
				},
			})

			return created, nil
		})
		if txErr != nil {
			s.Logger.LogWarn("ShiftBulkAssign", "Failed to assign shift to user ID: %d: %v", userID, txErr)
			skip(userID, user.Name, "Gagal menyimpan penugasan")
			continue
		}

		result.Assigned = append(result.Assigned, dtos.ToShiftAssignmentDTO(res.(*models.UserShiftAssignment)))
	}

	s.Logger.LogEnd("ShiftBulkAssign", "Bulk assign completed: %d of %d users assigned", len(result.Assigned), len(req.Users))
	if len(result.Assigned) == 0 {
		reasons := make([]string, len(result.Skipped))
		for i, sk := range result.Skipped {
			name := sk.Name
			if name == "" {
				name = fmt.Sprintf("ID %d", sk.UserID)
			}
			reasons[i] = name + ": " + sk.Reason
		}
		return nil, &helpers.CustomError{Status: http.StatusUnprocessableEntity, Message: "Tidak ada penugasan yang dibuat. " + strings.Join(reasons, "; ")}
	}
	return result, nil
}

// canViewAllAssignments: whoever manages assignments must see them, also a custom role without attendance.view-all.
func (s *Services) canViewAllAssignments(ctx context.Context) bool {
	return s.Access.HasPermission(ctx, "attendance.view-all", "shift-assign.create", "shift-assign.update", "shift-assign.delete")
}

// ShiftGetUserAssignments returns paginated shift assignments for a specific user.
// Someone else's assignments need canViewAllAssignments.
func (s *Services) ShiftGetUserAssignments(ctx context.Context, userID uint, opts *repositories.QueryOptions) (*repositories.PagedResult[dtos.ShiftAssignmentDTO], error) {
	if userID != helpers.GetCallerID(ctx) && !s.canViewAllAssignments(ctx) {
		return nil, helpers.ErrForbidden
	}

	if opts == nil {
		opts = &repositories.QueryOptions{}
	}
	if opts.SortBy == "" {
		opts.SortBy = "id"
	}
	if opts.Order == "" {
		opts.Order = "DESC"
	}

	result, err := s.repo.UserShiftAssignment.FindByUserIDWithHistory(nil, userID, opts, "User", "Shift")
	if err != nil {
		return nil, err
	}

	assignmentDTOs := make([]dtos.ShiftAssignmentDTO, len(result.Data))
	for i, a := range result.Data {
		assignmentDTOs[i] = dtos.ToShiftAssignmentDTO(&a)
	}

	return &repositories.PagedResult[dtos.ShiftAssignmentDTO]{
		Data:       assignmentDTOs,
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}, nil
}

// ShiftGetAllAssignments returns paginated shift assignments with search and date range filter.
// Without canViewAllAssignments only the caller's own assignments are returned.
func (s *Services) ShiftGetAllAssignments(ctx context.Context, opts *repositories.QueryOptions, startDate, endDate *time.Time) (*repositories.PagedResult[dtos.ShiftAssignmentDTO], error) {
	if opts == nil {
		opts = &repositories.QueryOptions{}
	}
	if opts.SortBy == "" {
		opts.SortBy = "id"
	}
	if opts.Order == "" {
		opts.Order = "DESC"
	}
	if len(opts.Preloads) == 0 {
		opts.Preloads = []string{"User", "Shift"}
	}

	var onlyUser *uint
	if !s.canViewAllAssignments(ctx) {
		callerID := helpers.GetCallerID(ctx)
		onlyUser = &callerID
	}
	result, err := s.repo.UserShiftAssignment.FindAllWithSearch(nil, opts, onlyUser, startDate, endDate)
	if err != nil {
		return nil, err
	}

	assignmentDTOs := make([]dtos.ShiftAssignmentDTO, len(result.Data))
	for i, a := range result.Data {
		assignmentDTOs[i] = dtos.ToShiftAssignmentDTO(&a)
	}

	return &repositories.PagedResult[dtos.ShiftAssignmentDTO]{
		Data:       assignmentDTOs,
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}, nil
}

// ShiftGetUserActiveAssignment returns the active shift assignment for a user.
// Someone else's assignment needs canViewAllAssignments.
func (s *Services) ShiftGetUserActiveAssignment(ctx context.Context, userID uint) (*dtos.ShiftAssignmentDTO, error) {
	if userID != helpers.GetCallerID(ctx) && !s.canViewAllAssignments(ctx) {
		return nil, helpers.ErrForbidden
	}

	assignment, err := s.repo.UserShiftAssignment.FindByUserID(nil, userID, "User", "Shift")
	if err != nil {
		return nil, helpers.ErrNotFound
	}

	dto := dtos.ToShiftAssignmentDTO(assignment)
	return &dto, nil
}

// ShiftUpdateAssignment updates an existing shift assignment.
func (s *Services) ShiftUpdateAssignment(ctx context.Context, id uint, req dtos.ShiftAssignmentUpdateRequest) (*dtos.ShiftAssignmentDTO, error) {
	s.Logger.LogStart("ShiftUpdateAssignment", "Updating assignment ID: %d", id)

	// Check assignment exists
	existing, err := s.repo.UserShiftAssignment.FindByID(nil, id, "User", "Shift")
	if err != nil {
		s.Logger.LogEndWithError("ShiftUpdateAssignment", "Assignment not found: %v", err)
		return nil, helpers.ErrNotFound
	}

	// Check shift exists
	_, err = s.repo.Shift.FindByID(nil, req.Shift)
	if err != nil {
		s.Logger.LogEndWithError("ShiftUpdateAssignment", "Shift not found: %v", err)
		return nil, &helpers.FieldError{Field: "shift", Message: "Shift not found"}
	}

	// Changing the shift of days that already passed would leave the old attendances without an assignment
	// and make the nightly job mark the employee absent for the new shift.
	if existing.ShiftID != req.Shift {
		attended, err := s.repo.Attendance.Exists(nil, map[string]interface{}{
			"user_id": existing.UserID, "shift_id": existing.ShiftID, "date": existing.StartDate.Format("2006-01-02"),
		})
		if err != nil {
			return nil, err
		}
		if attended || existing.StartDate.Before(startOfDay(time.Now())) {
			s.Logger.LogEndWithError("ShiftUpdateAssignment", "Assignment %d has already started", id)
			return nil, &helpers.FieldError{Field: "shift", Message: "Penugasan sudah berjalan. Akhiri penugasan ini, lalu buat penugasan baru untuk shift lain"}
		}
	}

	startDate, endDate, err := parseAssignmentDates(req.StartDate, req.EndDate)
	if err != nil {
		s.Logger.LogEndWithError("ShiftUpdateAssignment", "Invalid dates: %v", err)
		return nil, err
	}

	// Check for overlapping active assignment (same user + shift, exclude current record)
	overlapping, err := s.repo.UserShiftAssignment.FindOverlappingAssignments(nil, existing.UserID, req.Shift, startDate, endDate, id)
	if err != nil {
		s.Logger.LogEndWithError("ShiftUpdateAssignment", "Failed to check existing assignment: %v", err)
		return nil, err
	}
	if len(overlapping) > 0 {
		s.Logger.LogEndWithError("ShiftUpdateAssignment", "User already has an overlapping shift assignment for this period")
		return nil, &helpers.FieldError{Field: "start_date", Message: "User already has an overlapping shift assignment for this period"}
	}

	updates := map[string]interface{}{
		"shift_id":   req.Shift,
		"start_date": startDate,
		"end_date":   endDate,
	}

	var result *models.UserShiftAssignment
	res, err := s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
		var err error
		result, err = s.repo.UserShiftAssignment.UpdateMap(tx, &models.UserShiftAssignment{ID: id}, updates)
		if err != nil {
			return nil, err
		}

		_ = s.NotificationCreate(ctx, &NotificationCreateParams{
			Type:    "info",
			Title:   "Shift Assignment Updated",
			Message: fmt.Sprintf("Shift assignment updated for %s", existing.User.Name),
			Data: map[string]interface{}{
				"id":        id,
				"user_id":   existing.UserID,
				"user":      existing.User.Name,
				"is_active": result.IsActive,
			},
		})

		return result, nil
	})
	if err != nil {
		s.Logger.LogEndWithError("ShiftUpdateAssignment", "Failed to update assignment: %v", err)
		return nil, err
	}

	result = res.(*models.UserShiftAssignment)
	dto := dtos.ToShiftAssignmentDTO(result)
	s.Logger.LogEnd("ShiftUpdateAssignment", "Assignment updated: ID %d", id)
	return &dto, nil
}

// ShiftDeleteAssignment deletes a shift assignment.
func (s *Services) ShiftDeleteAssignment(ctx context.Context, id uint) error {
	s.Logger.LogStart("ShiftDeleteAssignment", "Deleting assignment ID: %d", id)

	existing, err := s.repo.UserShiftAssignment.FindByID(nil, id, "User", "Shift")
	if err != nil {
		s.Logger.LogEndWithError("ShiftDeleteAssignment", "Assignment not found: %v", err)
		return helpers.ErrNotFound
	}

	err = s.repo.TxManager.WithinTransaction(func(tx *gorm.DB) error {
		_, err := s.repo.UserShiftAssignment.Delete(tx, id)
		if err != nil {
			return err
		}

		_ = s.NotificationCreate(ctx, &NotificationCreateParams{
			Type:    "warning",
			Title:   "Shift Assignment Deleted",
			Message: fmt.Sprintf("Shift assignment deleted for %s", existing.User.Name),
			Data: map[string]interface{}{
				"id":      id,
				"user_id": existing.UserID,
				"user":    existing.User.Name,
			},
		})

		return nil
	})
	if err != nil {
		s.Logger.LogEndWithError("ShiftDeleteAssignment", "Failed to delete assignment: %v", err)
		return err
	}

	s.Logger.LogEnd("ShiftDeleteAssignment", "Assignment deleted: ID %d", id)
	return nil
}
