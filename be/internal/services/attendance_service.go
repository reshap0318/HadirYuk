package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"

	"github.com/reshap0318/hadirYuk/internal/dtos"
	"github.com/reshap0318/hadirYuk/internal/helpers"
	"github.com/reshap0318/hadirYuk/internal/models"
	"github.com/reshap0318/hadirYuk/internal/repositories"
)

// GetTodayStatus returns the enriched attendance status for the current user today.
func (s *Services) GetTodayStatus(ctx context.Context) (*dtos.AttendanceTodayResponse, error) {
	s.Logger.LogStart("GetTodayStatus", "Fetching today's attendance status")

	userID := helpers.GetCallerID(ctx)
	if userID == 0 {
		s.Logger.LogEndWithError("GetTodayStatus", "Invalid token: caller ID not found")
		return nil, helpers.ErrInvalidToken
	}

	now := time.Now()

	// Check for active session across ALL dates (cross-day scenario)
	activeSession, err := s.repo.Attendance.FindActiveSessionByUserID(nil, userID, "Shift")
	if err != nil && err != gorm.ErrRecordNotFound {
		s.Logger.LogEndWithError("GetTodayStatus", "Failed to fetch active session: %v", err)
		return nil, err
	}

	occurrences, attendances, err := s.loadShiftOccurrences(userID, now)
	if err != nil {
		s.Logger.LogEndWithError("GetTodayStatus", "Failed to fetch shifts and attendances: %v", err)
		return nil, err
	}

	response := buildTodayStatus(now, activeSession, occurrences, attendances)
	s.Logger.LogEnd("GetTodayStatus", "User %d has %d sessions, action: %s", userID, len(response.Sessions), response.CurrentAction.Action)
	return response, nil
}

// buildTodayStatus turns the loaded shifts and attendances into the status shown at now.
func buildTodayStatus(now time.Time, activeSession *models.Attendance, occurrences []shiftOccurrence, attendances []models.Attendance) *dtos.AttendanceTodayResponse {
	today := startOfDay(now)
	response := &dtos.AttendanceTodayResponse{
		Sessions:     []dtos.AttendanceSessionDTO{},
		TodaysShifts: []dtos.TodaysShiftDTO{},
	}

	// Sessions: today's, last night's cross-midnight ones, and an early check-in for tomorrow's 00:00 shift.
	// The active session is always listed, whatever its date: the page reads it from here.
	activeListed := activeSession == nil
	for i := range attendances {
		att := &attendances[i]
		isActive := activeSession != nil && att.ID == activeSession.ID
		_, end, ok := shiftWindow(attendanceShift(att), att.Date)
		if !isActive && (att.TimeIn == nil || att.Date.Before(today) && (!ok || !end.After(today))) {
			continue
		}
		activeListed = activeListed || isActive
		response.Sessions = append(response.Sessions, toAttendanceSessionDTO(att))
	}
	if !activeListed {
		response.Sessions = append(response.Sessions, toAttendanceSessionDTO(activeSession))
	}

	// Build todays_shifts with session linkage
	for _, o := range currentOccurrences(occurrences, now) {
		shift := o.Assignment.Shift
		if o.Attendance != nil {
			shift = attendanceShift(o.Attendance)
		}
		shiftDTO := dtos.TodaysShiftDTO{
			ID:        shift.ID,
			Name:      shift.Name,
			StartTime: shift.StartTime,
			EndTime:   shift.EndTime,
			ColorCode: shift.ColorCode,
			Status:    "not_started",
		}

		// An absent row has no time_in: it is not a session.
		if o.Attendance != nil && o.Attendance.TimeIn != nil {
			session := toAttendanceSessionDTO(o.Attendance)
			shiftDTO.Session = &session
			shiftDTO.Status = "completed"
			if o.isActive() {
				shiftDTO.Status = "active"
			}
		} else if now.After(o.End) {
			shiftDTO.Status = "missed"
		}

		response.TodaysShifts = append(response.TodaysShifts, shiftDTO)
	}

	// Determine current action
	if activeSession != nil {
		// There's an active session — user must check out first
		shift := attendanceShift(activeSession)
		response.CurrentAction = dtos.CurrentActionDTO{
			Action: "checkout",
			Shift: &dtos.ShiftDTO{
				ID:        activeSession.ShiftID,
				Name:      shift.Name,
				StartTime: shift.StartTime,
				EndTime:   shift.EndTime,
				ColorCode: shift.ColorCode,
			},
		}

		// Forgotten check-out: from an earlier date and the shift is over. A night shift that is still running is normal.
		_, shiftEndTime, ok := shiftWindow(attendanceShift(activeSession), activeSession.Date)
		if activeSession.Date.Before(today) && (!ok || now.After(shiftEndTime)) {
			response.CurrentAction.CrossDaySession = &dtos.CrossDaySessionDTO{
				ID:        activeSession.ID,
				ShiftName: activeSession.Shift.Name,
				Date:      activeSession.Date.Format("2006-01-02"),
			}
		}

		return response
	}

	// Check if there's an applicable shift for check-in
	match := pickOccurrence(occurrences, now)
	if match != nil && match.Attendance == nil {
		response.CurrentAction = dtos.CurrentActionDTO{
			Action: "checkin",
			Shift: &dtos.ShiftDTO{
				ID:        match.Assignment.ShiftID,
				Name:      match.Assignment.Shift.Name,
				StartTime: match.Assignment.Shift.StartTime,
				EndTime:   match.Assignment.Shift.EndTime,
				ColorCode: match.Assignment.Shift.ColorCode,
			},
		}
	} else {
		// No applicable shift — check if all shifts for today are done
		allDone := true
		for _, ts := range response.TodaysShifts {
			if ts.Status != "completed" {
				allDone = false
				break
			}
		}
		if allDone || len(response.TodaysShifts) == 0 {
			response.CurrentAction = dtos.CurrentActionDTO{Action: "done"}
		} else {
			// Shifts exist but none are applicable right now (too early or between windows)
			response.CurrentAction = dtos.CurrentActionDTO{Action: "waiting"}
		}
	}

	return response
}

// NearestOffice finds the nearest active office location to the given coordinates.
func (s *Services) NearestOffice(ctx context.Context, req dtos.NearestOfficeRequest) (*dtos.NearestOfficeResponse, error) {
	s.Logger.LogStart("NearestOffice", "Finding nearest office for coordinates: %.6f, %.6f", req.Lat, req.Lng)

	locations, err := s.repo.OfficeLocation.FindByFieldMap(nil, map[string]interface{}{
		"is_active": true,
	})
	if err != nil {
		s.Logger.LogEndWithError("NearestOffice", "Failed to fetch office locations: %v", err)
		return nil, err
	}

	if len(locations) == 0 {
		s.Logger.LogEndWithError("NearestOffice", "No active office locations found")
		return nil, &helpers.CustomError{Message: "Tidak ada lokasi kantor yang aktif"}
	}

	var nearestOffice *models.OfficeLocation
	minDistance := math.MaxFloat64

	for i := range locations {
		dist := haversineDistance(req.Lat, req.Lng, locations[i].Latitude, locations[i].Longitude)
		if dist < minDistance {
			minDistance = dist
			nearestOffice = &locations[i]
		}
	}

	if nearestOffice == nil {
		s.Logger.LogEndWithError("NearestOffice", "No nearest office found")
		return nil, &helpers.CustomError{Message: "Tidak dapat menemukan kantor terdekat"}
	}

	response := dtos.NearestOfficeResponse{
		ID:           nearestOffice.ID,
		Name:         nearestOffice.Name,
		Latitude:     nearestOffice.Latitude,
		Longitude:    nearestOffice.Longitude,
		RadiusMeters: nearestOffice.RadiusMeters,
		Distance:     math.Round(minDistance*100) / 100,
	}

	s.Logger.LogEnd("NearestOffice", "Nearest office: %s, distance: %.2f meters", nearestOffice.Name, minDistance)
	return &response, nil
}

// AttendanceCheckIn handles the check-in process with auto-detect shift.
func (s *Services) AttendanceCheckIn(ctx context.Context, req dtos.AttendanceCheckInRequest) (*dtos.AttendanceDTO, error) {
	s.Logger.LogStart("AttendanceCheckIn", "Processing check-in for user")

	userID := helpers.GetCallerID(ctx)
	if userID == 0 {
		s.Logger.LogEndWithError("AttendanceCheckIn", "Invalid token: caller ID not found")
		return nil, helpers.ErrInvalidToken
	}

	// Validate photo UUID - check file exists in tmp
	s.Logger.LogStep("AttendanceCheckIn", "Validating photo evidence UUID: %s", req.Image)
	fileMeta, err := helpers.GetFileMetadata(req.Image, "storage/public/tmp")
	if err != nil {
		s.Logger.LogEndWithError("AttendanceCheckIn", "Photo validation failed: %v", err)
		return nil, &helpers.CustomError{Message: "Foto bukti tidak valid atau tidak ditemukan"}
	}

	// Validate file extension
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowedExts[fileMeta.Extension] {
		s.Logger.LogEndWithError("AttendanceCheckIn", "Photo extension not allowed: %s", fileMeta.Extension)
		return nil, &helpers.CustomError{Message: "Format foto tidak didukung. Gunakan JPG, PNG, atau WEBP"}
	}

	// Validate file size (max 5MB)
	maxSizeMB := 5.0
	if fileMeta.SizeMB > maxSizeMB {
		s.Logger.LogEndWithError("AttendanceCheckIn", "Photo size too large: %.2fMB", fileMeta.SizeMB)
		return nil, &helpers.CustomError{Message: fmt.Sprintf("Ukuran foto terlalu besar (maks %.0fMB)", maxSizeMB)}
	}

	s.Logger.LogStep("AttendanceCheckIn", "Photo validated: %s, size: %.2fMB, ext: %s", req.Image, fileMeta.SizeMB, fileMeta.Extension)

	now := time.Now()

	// MS-06: Auto-detect shift via findApplicableShift (supports cross-midnight shifts)
	// Load the shifts before checking for an active session: on a double tap the other request must be seen by
	// that check, otherwise this one would open a second overlapping shift.
	shiftResult := s.findApplicableShift(userID, now)

	// MS-05: Validate NO active session exists (check ALL dates, not just today)
	activeSession, err := s.repo.Attendance.FindActiveSessionByUserID(nil, userID, "Shift")
	if err != nil && err != gorm.ErrRecordNotFound {
		s.Logger.LogEndWithError("AttendanceCheckIn", "Failed to check active session: %v", err)
		return nil, err
	}
	if activeSession != nil {
		sessionDate := activeSession.Date.Format("02/01")
		s.Logger.LogEndWithError("AttendanceCheckIn", "User has active session from %s", sessionDate)
		return nil, &helpers.CustomError{
			Message: fmt.Sprintf("Anda memiliki sesi check-in yang belum di-checkout dari tanggal %s. Silakan check-out terlebih dahulu.", sessionDate),
		}
	}

	if shiftResult == nil {
		s.Logger.LogEndWithError("AttendanceCheckIn", "No applicable shift found for current time")
		return nil, &helpers.CustomError{Message: "Tidak ada shift yang tersedia untuk check-in saat ini"}
	}
	applicableShift := shiftResult.Assignment
	shiftDate := shiftResult.ShiftDate

	s.Logger.LogStep("AttendanceCheckIn", "Applicable shift detected: %s (%s-%s), shiftDate: %s", applicableShift.Shift.Name, applicableShift.Shift.StartTime, applicableShift.Shift.EndTime, shiftDate.Format("2006-01-02"))

	// MS-08: Duplicate check per shift date (cross-midnight shifts belong to the day they started)
	if existing := shiftResult.Attendance; existing != nil {
		s.Logger.LogEndWithError("AttendanceCheckIn", "Attendance %d already exists for this shift", existing.ID)
		if existing.TimeIn == nil {
			return nil, &helpers.CustomError{Message: fmt.Sprintf("Absensi untuk shift %s hari ini sudah tercatat", applicableShift.Shift.Name)}
		}
		return nil, &helpers.CustomError{Message: fmt.Sprintf("Anda sudah melakukan check-in untuk shift %s hari ini", applicableShift.Shift.Name)}
	}

	// Find nearest active office location
	nearestOffice, minDistance, err := s.findNearestOffice(req.Lat, req.Lng)
	if err != nil {
		return nil, err
	}

	s.Logger.LogStep("AttendanceCheckIn", "Nearest office: %s, distance: %.2f meters, radius: %d meters", nearestOffice.Name, minDistance, nearestOffice.RadiusMeters)

	// Validate distance against office radius
	if minDistance > float64(nearestOffice.RadiusMeters) {
		s.Logger.LogEndWithError("AttendanceCheckIn", "User outside office area: %.2f > %d", minDistance, nearestOffice.RadiusMeters)
		return nil, &helpers.CustomError{Message: "Anda berada di luar area kantor"}
	}

	// MS-07: findApplicableShift already checked the window; flexi does not excuse lateness
	status := "present"
	if isLate(now, shiftResult.Start) {
		status = "late"
	}

	// Move photo from tmp to attendance-evidence
	fotoPath, err := helpers.MoveFile(req.Image, "storage/public/tmp", "storage/public/attendance-evidence")
	if err != nil {
		s.Logger.LogEndWithError("AttendanceCheckIn", "Failed to move photo evidence: %v", err)
		return nil, &helpers.CustomError{Message: "Foto bukti gagal disimpan atau sudah dipakai. Muat ulang halaman untuk melihat status absensi"}
	}

	// Create attendance record (Date = shiftDate, not today, for cross-midnight shifts)
	attendance := &models.Attendance{
		UserID:         userID,
		ShiftID:        applicableShift.ShiftID,
		ShiftStart:     applicableShift.Shift.StartTime,
		ShiftEnd:       applicableShift.Shift.EndTime,
		Date:           shiftDate,
		TimeIn:         &now,
		LatIn:          &req.Lat,
		LngIn:          &req.Lng,
		OfficeID:       nearestOffice.ID,
		Status:         status,
		DistanceMeters: &minDistance,
		ImageIn:        fotoPath,
	}

	var result *models.Attendance
	res, err := s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
		var err error
		result, err = s.repo.Attendance.Create(tx, attendance)
		if err != nil {
			return nil, err
		}

		_ = s.NotificationCreate(ctx, &NotificationCreateParams{
			Type:    "success",
			Title:   "Check-in Berhasil",
			Message: fmt.Sprintf("Check-in berhasil di %s (%.0fm dari kantor) — Shift %s", nearestOffice.Name, minDistance, applicableShift.Shift.Name),
			Data: map[string]interface{}{
				"id":              result.ID,
				"user_id":         userID,
				"status":          status,
				"distance_meters": minDistance,
				"office":          nearestOffice.Name,
				"shift_id":        applicableShift.ShiftID,
			},
		})

		return result, nil
	})
	if err != nil {
		s.Logger.LogEndWithError("AttendanceCheckIn", "Failed to create attendance: %v", err)
		// The unique index stops two check-ins sent at the same moment. Keep the photo:
		// on a double tap both requests use the same file, and the saved attendance needs it.
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, &helpers.CustomError{Message: fmt.Sprintf("Absensi untuk shift %s hari ini sudah tercatat", applicableShift.Shift.Name)}
		}
		if _, rollbackErr := helpers.MoveFile(req.Image, "storage/public/attendance-evidence", "storage/public/tmp"); rollbackErr != nil {
			s.Logger.LogEndWithError("AttendanceCheckIn", "Failed to rollback photo move: %v", rollbackErr)
		}
		return nil, err
	}

	result = res.(*models.Attendance)
	dto := dtos.ToAttendanceDTO(result)
	s.Logger.LogEnd("AttendanceCheckIn", "Check-in successful: user %d, shift %s, status %s, distance %.2fm", userID, applicableShift.Shift.Name, status, minDistance)
	return &dto, nil
}

// AttendanceQRCheckIn handles check-in via QR Code (no photo, no GPS).
func (s *Services) AttendanceQRCheckIn(ctx context.Context, req dtos.AttendanceQRCheckInRequest) (*dtos.AttendanceDTO, error) {
	s.Logger.LogStart("AttendanceQRCheckIn", "Processing QR check-in")

	userID := helpers.GetCallerID(ctx)
	if userID == 0 {
		s.Logger.LogEndWithError("AttendanceQRCheckIn", "Invalid token: caller ID not found")
		return nil, helpers.ErrInvalidToken
	}

	// Validate QR Code
	qrCode, err := s.QRCodeValidate(ctx, req.CodeValue)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceQRCheckIn", "QR validation failed: %v", err)
		return nil, &helpers.CustomError{Message: "QR Code tidak valid"}
	}

	s.Logger.LogStep("AttendanceQRCheckIn", "QR code validated: office_id=%d", qrCode.OfficeID)

	now := time.Now()

	// Auto-detect shift (supports cross-midnight shifts)
	// Load the shifts before checking for an active session: on a double tap the other request must be seen by
	// that check, otherwise this one would open a second overlapping shift.
	shiftResult := s.findApplicableShift(userID, now)

	// Validate NO active session exists (check ALL dates)
	activeSession, err := s.repo.Attendance.FindActiveSessionByUserID(nil, userID, "Shift")
	if err != nil && err != gorm.ErrRecordNotFound {
		s.Logger.LogEndWithError("AttendanceQRCheckIn", "Failed to check active session: %v", err)
		return nil, err
	}
	if activeSession != nil {
		sessionDate := activeSession.Date.Format("02/01")
		s.Logger.LogEndWithError("AttendanceQRCheckIn", "User has active session from %s", sessionDate)
		return nil, &helpers.CustomError{
			Message: fmt.Sprintf("Anda memiliki sesi check-in yang belum di-checkout dari tanggal %s. Silakan check-out terlebih dahulu.", sessionDate),
		}
	}

	if shiftResult == nil {
		s.Logger.LogEndWithError("AttendanceQRCheckIn", "No applicable shift found")
		return nil, &helpers.CustomError{Message: "Tidak ada shift yang tersedia untuk check-in saat ini"}
	}
	applicableShift := shiftResult.Assignment
	shiftDate := shiftResult.ShiftDate

	s.Logger.LogStep("AttendanceQRCheckIn", "Applicable shift: %s, shiftDate: %s", applicableShift.Shift.Name, shiftDate.Format("2006-01-02"))

	// MS-08: Duplicate check per shift date (cross-midnight shifts belong to the day they started)
	if existing := shiftResult.Attendance; existing != nil {
		s.Logger.LogEndWithError("AttendanceQRCheckIn", "Attendance %d already exists for this shift", existing.ID)
		if existing.TimeIn == nil {
			return nil, &helpers.CustomError{Message: fmt.Sprintf("Absensi untuk shift %s hari ini sudah tercatat", applicableShift.Shift.Name)}
		}
		return nil, &helpers.CustomError{Message: fmt.Sprintf("Anda sudah melakukan check-in untuk shift %s hari ini", applicableShift.Shift.Name)}
	}

	// MS-07: findApplicableShift already checked the window; flexi does not excuse lateness
	status := "present"
	if isLate(now, shiftResult.Start) {
		status = "late"
	}

	// Create attendance record (Date = shiftDate for cross-midnight support)
	attendance := &models.Attendance{
		UserID:     userID,
		ShiftID:    applicableShift.ShiftID,
		ShiftStart: applicableShift.Shift.StartTime,
		ShiftEnd:   applicableShift.Shift.EndTime,
		Date:       shiftDate,
		TimeIn:     &now,
		OfficeID:   qrCode.OfficeID,
		Status:     status,
	}

	var result *models.Attendance
	res, err := s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
		var err error
		result, err = s.repo.Attendance.Create(tx, attendance)
		if err != nil {
			return nil, err
		}

		_ = s.NotificationCreate(ctx, &NotificationCreateParams{
			Type:    "success",
			Title:   "Check-in Berhasil (QR Code)",
			Message: fmt.Sprintf("Check-in via QR Code berhasil — Shift %s", applicableShift.Shift.Name),
			Data: map[string]interface{}{
				"id":       result.ID,
				"user_id":  userID,
				"status":   status,
				"office":   qrCode.OfficeID,
				"shift_id": applicableShift.ShiftID,
			},
		})

		return result, nil
	})
	if err != nil {
		s.Logger.LogEndWithError("AttendanceQRCheckIn", "Failed to create attendance: %v", err)
		// The unique index stops two check-ins sent at the same moment.
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, &helpers.CustomError{Message: fmt.Sprintf("Absensi untuk shift %s hari ini sudah tercatat", applicableShift.Shift.Name)}
		}
		return nil, err
	}

	result = res.(*models.Attendance)
	dto := dtos.ToAttendanceDTO(result)
	s.Logger.LogEnd("AttendanceQRCheckIn", "QR check-in successful: user %d, shift %s, status %s", userID, applicableShift.Shift.Name, status)
	return &dto, nil
}

// AttendanceQRCheckOut handles check-out via QR Code (no photo, no GPS).
func (s *Services) AttendanceQRCheckOut(ctx context.Context, req dtos.AttendanceQRCheckInRequest) (*dtos.AttendanceDTO, error) {
	s.Logger.LogStart("AttendanceQRCheckOut", "Processing QR check-out")

	userID := helpers.GetCallerID(ctx)
	if userID == 0 {
		s.Logger.LogEndWithError("AttendanceQRCheckOut", "Invalid token: caller ID not found")
		return nil, helpers.ErrInvalidToken
	}

	// Validate QR Code
	qrCode, err := s.QRCodeValidate(ctx, req.CodeValue)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceQRCheckOut", "QR validation failed: %v", err)
		return nil, &helpers.CustomError{Message: "QR Code tidak valid"}
	}

	s.Logger.LogStep("AttendanceQRCheckOut", "QR code validated: office_id=%d", qrCode.OfficeID)

	now := time.Now()

	// Validate active session exists
	activeSession, err := s.repo.Attendance.FindActiveSessionByUserID(nil, userID, "Shift")
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.Logger.LogEndWithError("AttendanceQRCheckOut", "No active session found")
			return nil, &helpers.CustomError{Message: "Tidak ada sesi yang berjalan: Anda belum check-in atau sudah check-out"}
		}
		s.Logger.LogEndWithError("AttendanceQRCheckOut", "Failed to fetch active session: %v", err)
		return nil, err
	}

	s.Logger.LogStep("AttendanceQRCheckOut", "Active session found: ID=%d, Shift=%s", activeSession.ID, activeSession.Shift.Name)

	// MS-10: Validate window
	shiftStartTime, shiftEndTime, ok := shiftWindow(attendanceShift(activeSession), activeSession.Date)
	if !ok {
		s.Logger.LogEndWithError("AttendanceQRCheckOut", "Shift %d has invalid hours", activeSession.ShiftID)
		return nil, errInvalidShiftHours
	}

	buffer := time.Duration(activeSession.Shift.FlexiMinutes) * time.Minute
	earliestCheckout := shiftEndTime.Add(-buffer)

	if now.Before(earliestCheckout) {
		s.Logger.LogEndWithError("AttendanceQRCheckOut", "Check-out before window")
		return nil, &helpers.CustomError{Message: fmt.Sprintf("Belum waktunya check-out. Check-out dapat dilakukan setelah %s", earliestCheckout.Format("15:04"))}
	}

	// MS-11: overtime, status_out and duration
	work, err := closeWork(shiftStartTime, shiftEndTime, *activeSession.TimeIn, now, req.CheckoutReason)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceQRCheckOut", "Overtime or forgotten check-out not answered")
		return nil, err
	}

	// Update attendance record
	var result *models.Attendance
	res, err := s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
		var err error
		result, err = s.repo.Attendance.CloseSession(tx, activeSession.ID, map[string]interface{}{
			"time_out":         &now,
			"status_out":       work.StatusOut,
			"duration":         work.Duration,
			"duration_minutes": work.DurationMinutes,
			"overtime_minutes": work.OvertimeMinutes,
		})
		if err != nil {
			return nil, err
		}

		msg := fmt.Sprintf("Check-out via QR Code berhasil. Durasi kerja: %s", work.Duration)
		msg += checkOutNote(work)

		_ = s.NotificationCreate(ctx, &NotificationCreateParams{
			Type:    "info",
			Title:   "Check-out Berhasil (QR Code)",
			Message: msg,
			Data: map[string]interface{}{
				"id":               result.ID,
				"user_id":          userID,
				"duration":         work.Duration,
				"overtime_minutes": work.OvertimeMinutes,
			},
		})

		return result, nil
	})
	if err != nil {
		s.Logger.LogEndWithError("AttendanceQRCheckOut", "Failed to update attendance: %v", err)
		if errors.Is(err, repositories.ErrSessionClosed) {
			return nil, &helpers.CustomError{Message: "Anda sudah melakukan check-out"}
		}
		return nil, err
	}

	result = res.(*models.Attendance)
	dto := dtos.ToAttendanceDTO(result)
	s.Logger.LogEnd("AttendanceQRCheckOut", "QR check-out successful: user %d, duration %s, overtime %dm", userID, work.Duration, work.OvertimeMinutes)
	return &dto, nil
}

// AttendanceCheckOut handles the check-out process with window validation and overtime calculation.
func (s *Services) AttendanceCheckOut(ctx context.Context, req dtos.AttendanceCheckInRequest) (*dtos.AttendanceDTO, error) {
	s.Logger.LogStart("AttendanceCheckOut", "Processing check-out for user")

	userID := helpers.GetCallerID(ctx)
	if userID == 0 {
		s.Logger.LogEndWithError("AttendanceCheckOut", "Invalid token: caller ID not found")
		return nil, helpers.ErrInvalidToken
	}

	// Validate photo UUID - check file exists in tmp
	s.Logger.LogStep("AttendanceCheckOut", "Validating photo evidence UUID: %s", req.Image)
	fileMeta, err := helpers.GetFileMetadata(req.Image, "storage/public/tmp")
	if err != nil {
		s.Logger.LogEndWithError("AttendanceCheckOut", "Photo validation failed: %v", err)
		return nil, &helpers.CustomError{Message: "Foto bukti tidak valid atau tidak ditemukan"}
	}

	// Validate file extension
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowedExts[fileMeta.Extension] {
		s.Logger.LogEndWithError("AttendanceCheckOut", "Photo extension not allowed: %s", fileMeta.Extension)
		return nil, &helpers.CustomError{Message: "Format foto tidak didukung. Gunakan JPG, PNG, atau WEBP"}
	}

	// Validate file size (max 5MB)
	maxSizeMB := 5.0
	if fileMeta.SizeMB > maxSizeMB {
		s.Logger.LogEndWithError("AttendanceCheckOut", "Photo size too large: %.2fMB", fileMeta.SizeMB)
		return nil, &helpers.CustomError{Message: fmt.Sprintf("Ukuran foto terlalu besar (maks %.0fMB)", maxSizeMB)}
	}

	s.Logger.LogStep("AttendanceCheckOut", "Photo validated: %s, size: %.2fMB, ext: %s", req.Image, fileMeta.SizeMB, fileMeta.Extension)

	now := time.Now()

	// MS-09: Validate active session exists (TimeIn != nil AND TimeOut == nil)
	activeSession, err := s.repo.Attendance.FindActiveSessionByUserID(nil, userID, "Shift")
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			s.Logger.LogEndWithError("AttendanceCheckOut", "No active session found")
			return nil, &helpers.CustomError{Message: "Tidak ada sesi yang berjalan: Anda belum check-in atau sudah check-out"}
		}
		s.Logger.LogEndWithError("AttendanceCheckOut", "Failed to fetch active session: %v", err)
		return nil, err
	}

	s.Logger.LogStep("AttendanceCheckOut", "Active session found: ID=%d, Shift=%s, Date=%v", activeSession.ID, activeSession.Shift.Name, activeSession.Date)

	// MS-10: Validate window
	shiftStartTime, shiftEndTime, ok := shiftWindow(attendanceShift(activeSession), activeSession.Date)
	if !ok {
		s.Logger.LogEndWithError("AttendanceCheckOut", "Shift %d has invalid hours", activeSession.ShiftID)
		return nil, errInvalidShiftHours
	}

	buffer := time.Duration(activeSession.Shift.FlexiMinutes) * time.Minute
	earliestCheckout := shiftEndTime.Add(-buffer)

	if now.Before(earliestCheckout) {
		s.Logger.LogEndWithError("AttendanceCheckOut", "Check-out before window: %s < %s", now.Format("15:04"), earliestCheckout.Format("15:04"))
		return nil, &helpers.CustomError{Message: fmt.Sprintf("Belum waktunya check-out. Check-out dapat dilakukan setelah %s", earliestCheckout.Format("15:04"))}
	}

	// Find nearest active office location
	nearestOffice, minDistance, err := s.findNearestOffice(req.Lat, req.Lng)
	if err != nil {
		return nil, err
	}

	s.Logger.LogStep("AttendanceCheckOut", "Nearest office: %s, distance: %.2f meters", nearestOffice.Name, minDistance)

	// Validate distance against office radius
	if minDistance > float64(nearestOffice.RadiusMeters) {
		s.Logger.LogEndWithError("AttendanceCheckOut", "User outside office area: %.2f > %d", minDistance, nearestOffice.RadiusMeters)
		return nil, &helpers.CustomError{Message: "Anda berada di luar area kantor"}
	}

	// MS-11: overtime, status_out and duration
	work, err := closeWork(shiftStartTime, shiftEndTime, *activeSession.TimeIn, now, req.CheckoutReason)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceCheckOut", "Overtime or forgotten check-out not answered")
		return nil, err
	}

	// Move photo from tmp to attendance-evidence
	fotoPath, err := helpers.MoveFile(req.Image, "storage/public/tmp", "storage/public/attendance-evidence")
	if err != nil {
		s.Logger.LogEndWithError("AttendanceCheckOut", "Failed to move photo evidence: %v", err)
		return nil, &helpers.CustomError{Message: "Foto bukti gagal disimpan atau sudah dipakai. Muat ulang halaman untuk melihat status absensi"}
	}

	// Update attendance record
	var result *models.Attendance
	res, err := s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
		var err error
		result, err = s.repo.Attendance.CloseSession(tx, activeSession.ID, map[string]interface{}{
			"time_out":         &now,
			"status_out":       work.StatusOut,
			"lat_out":          &req.Lat,
			"lng_out":          &req.Lng,
			"image_out":        fotoPath,
			"duration":         work.Duration,
			"duration_minutes": work.DurationMinutes,
			"overtime_minutes": work.OvertimeMinutes,
		})
		if err != nil {
			return nil, err
		}

		msg := fmt.Sprintf("Check-out berhasil di %s. Durasi kerja: %s", nearestOffice.Name, work.Duration)
		msg += checkOutNote(work)

		_ = s.NotificationCreate(ctx, &NotificationCreateParams{
			Type:    "info",
			Title:   "Check-out Berhasil",
			Message: msg,
			Data: map[string]interface{}{
				"id":               result.ID,
				"user_id":          userID,
				"duration":         work.Duration,
				"distance_meters":  minDistance,
				"office":           nearestOffice.Name,
				"overtime_minutes": work.OvertimeMinutes,
			},
		})

		return result, nil
	})
	if err != nil {
		s.Logger.LogEndWithError("AttendanceCheckOut", "Failed to update attendance: %v", err)
		// Another check-out was saved first. Keep the photo: on a double tap both requests use the same file.
		if errors.Is(err, repositories.ErrSessionClosed) {
			return nil, &helpers.CustomError{Message: "Anda sudah melakukan check-out"}
		}
		if _, rollbackErr := helpers.MoveFile(req.Image, "storage/public/attendance-evidence", "storage/public/tmp"); rollbackErr != nil {
			s.Logger.LogEndWithError("AttendanceCheckOut", "Failed to rollback photo move: %v", rollbackErr)
		}
		return nil, err
	}

	result = res.(*models.Attendance)
	dto := dtos.ToAttendanceDTO(result)
	s.Logger.LogEnd("AttendanceCheckOut", "Check-out successful: user %d, duration %s, overtime %dm", userID, work.Duration, work.OvertimeMinutes)
	return &dto, nil
}

// shiftOccurrence is one assigned shift on one date.
type shiftOccurrence struct {
	Assignment *models.UserShiftAssignment
	ShiftDate  time.Time // the date the shift starts on; yesterday or tomorrow around midnight
	Start      time.Time
	End        time.Time
	Attendance *models.Attendance // nil = nothing recorded yet
}

// isOpen reports whether a check-in at now falls in [start - flexi, end].
func (o *shiftOccurrence) isOpen(now time.Time) bool {
	flexi := time.Duration(o.Assignment.Shift.FlexiMinutes) * time.Minute
	return !now.Before(o.Start.Add(-flexi)) && !now.After(o.End)
}

// isActive reports whether the user checked in and has not checked out yet.
func (o *shiftOccurrence) isActive() bool {
	return o.Attendance != nil && o.Attendance.TimeIn != nil && o.Attendance.TimeOut == nil
}

var errInvalidShiftHours = &helpers.CustomError{Message: "Jam shift tidak valid. Hubungi HR"}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// shiftWindow returns the start and end of a shift on the given date, in server time.
// A shift whose end is before its start ends on the next day. ok is false if the hours cannot be read.
func shiftWindow(shift models.Shift, date time.Time) (start, end time.Time, ok bool) {
	startClock, errStart := time.Parse("15:04", shift.StartTime)
	endClock, errEnd := time.Parse("15:04", shift.EndTime)
	if errStart != nil || errEnd != nil {
		return start, end, false
	}

	endDay := date.Day()
	if endClock.Before(startClock) {
		endDay++
	}
	start = time.Date(date.Year(), date.Month(), date.Day(), startClock.Hour(), startClock.Minute(), 0, 0, time.Local)
	end = time.Date(date.Year(), date.Month(), endDay, endClock.Hour(), endClock.Minute(), 0, 0, time.Local)
	return start, end, true
}

// attendanceShift is the shift of an attendance with the hours it had when the attendance was recorded.
func attendanceShift(att *models.Attendance) models.Shift {
	shift := att.Shift
	// Empty only if a version without these columns wrote the row, e.g. during a rollback.
	if att.ShiftStart != "" && att.ShiftEnd != "" {
		shift.StartTime, shift.EndTime = att.ShiftStart, att.ShiftEnd
	}
	return shift
}

// isLate counts whole minutes, as the pages show them: for a shift at 08:00, 08:00:59 is on time and 08:01 is late.
func isLate(timeIn, shiftStart time.Time) bool {
	return !timeIn.Before(shiftStart.Add(time.Minute))
}

const (
	// askAfterShift: real overtime can be this long, but so can a forgotten check-out. Only the employee knows.
	askAfterShift = 6 * time.Hour
	// maxAfterShift is how long after the shift end a check-out can still be real. Later means it was forgotten.
	maxAfterShift = 24 * time.Hour
)

const statusOutForgot = "forgot"

// workResult holds the values saved when a session is closed or corrected.
type workResult struct {
	StatusOut       string
	Duration        string
	DurationMinutes int
	OvertimeMinutes int
}

// calculateWork counts work from the shift start (coming early is not counted) and overtime from the shift end.
func calculateWork(shiftStart, shiftEnd, timeIn, timeOut time.Time) workResult {
	work := workResult{StatusOut: "on_time"}
	if timeOut.Before(shiftEnd) {
		work.StatusOut = "early_leave"
	}

	workStart := timeIn
	if workStart.Before(shiftStart) {
		workStart = shiftStart
	}
	overtimeStart := workStart
	if overtimeStart.Before(shiftEnd) {
		overtimeStart = shiftEnd
	}

	work.DurationMinutes = max(0, int(timeOut.Sub(workStart).Minutes()))
	work.OvertimeMinutes = max(0, int(timeOut.Sub(overtimeStart).Minutes()))
	work.Duration = fmt.Sprintf("%dh %dm", work.DurationMinutes/60, work.DurationMinutes%60)
	return work
}

// closeWork calculates a check-out at now. Long after the shift end, reason tells whether it was overtime
// or a forgotten check-out; a forgotten one counts up to the shift end, without overtime.
func closeWork(shiftStart, shiftEnd, timeIn, now time.Time, reason string) (workResult, error) {
	forgot := now.After(shiftEnd.Add(maxAfterShift))
	if !forgot && now.After(shiftEnd.Add(askAfterShift)) {
		if reason == "" {
			return workResult{}, &helpers.FieldError{
				Field:   "checkout_reason",
				Message: fmt.Sprintf("Shift Anda selesai %s. Anda lembur atau lupa check-out?", shiftEnd.Format("02/01/2006 15:04")),
			}
		}
		forgot = reason == statusOutForgot
	}
	if !forgot {
		return calculateWork(shiftStart, shiftEnd, timeIn, now), nil
	}
	work := calculateWork(shiftStart, shiftEnd, timeIn, shiftEnd)
	work.StatusOut = statusOutForgot
	return work, nil
}

// checkOutNote is the last part of the check-out notification.
func checkOutNote(work workResult) string {
	if work.StatusOut == statusOutForgot {
		return ". Tercatat lupa check-out, jadi dihitung sampai jam selesai shift. Hubungi HR kalau perlu dikoreksi"
	}
	if work.OvertimeMinutes > 0 {
		return fmt.Sprintf(" (Lembur: %d menit)", work.OvertimeMinutes)
	}
	return ""
}

// buildShiftOccurrences lists the shifts dated yesterday, today and tomorrow, one per shift and date.
// Yesterday is needed for a night shift that is still running, tomorrow for coming early to a 00:00 shift.
func buildShiftOccurrences(assignments []models.UserShiftAssignment, attendances []models.Attendance, now time.Time) []shiftOccurrence {
	today := startOfDay(now)

	type key struct {
		shiftID uint
		date    string
	}
	recorded := make(map[key]*models.Attendance)
	for i := range attendances {
		att := &attendances[i]
		recorded[key{att.ShiftID, att.Date.Format("2006-01-02")}] = att
	}

	seen := make(map[key]bool)
	var occurrences []shiftOccurrence
	for i := range assignments {
		assignment := &assignments[i]
		for offset := -1; offset <= 1; offset++ {
			date := today.AddDate(0, 0, offset)
			if date.Before(assignment.StartDate) || (assignment.EndDate != nil && date.After(*assignment.EndDate)) {
				continue
			}
			k := key{assignment.ShiftID, date.Format("2006-01-02")}
			shift := assignment.Shift
			if recorded[k] != nil {
				shift = attendanceShift(recorded[k])
			}
			start, end, ok := shiftWindow(shift, date)
			if !ok || seen[k] {
				continue
			}
			seen[k] = true
			occurrences = append(occurrences, shiftOccurrence{assignment, date, start, end, recorded[k]})
		}
	}
	return occurrences
}

// pickOccurrence returns the shift a check-in at now belongs to: of the open ones the earliest end,
// but one that is already recorded only if nothing else is open. Returns nil if none is open.
func pickOccurrence(occurrences []shiftOccurrence, now time.Time) *shiftOccurrence {
	var best *shiftOccurrence
	for i := range occurrences {
		o := &occurrences[i]
		if !o.isOpen(now) {
			continue
		}
		if best == nil || (o.Attendance == nil && best.Attendance != nil) ||
			((o.Attendance == nil) == (best.Attendance == nil) && o.End.Before(best.End)) {
			best = o
		}
	}
	return best
}

// currentOccurrences picks one occurrence per shift to show now: the active one, else the one whose
// window is open (last night's until it ends), else today's.
func currentOccurrences(occurrences []shiftOccurrence, now time.Time) []shiftOccurrence {
	today := startOfDay(now)

	var shiftIDs []uint
	byShift := make(map[uint][]shiftOccurrence)
	for _, o := range occurrences {
		id := o.Assignment.ShiftID
		if _, exists := byShift[id]; !exists {
			shiftIDs = append(shiftIDs, id)
		}
		byShift[id] = append(byShift[id], o)
	}

	var current []shiftOccurrence
	for _, id := range shiftIDs {
		chosen := pickOccurrence(byShift[id], now)
		for i := range byShift[id] {
			o := &byShift[id][i]
			// A day shift from yesterday with a forgotten check-out must not hide today's shift.
			if o.isActive() && !o.End.Before(today) {
				chosen = o
				break
			}
			if chosen == nil && o.ShiftDate.Equal(today) {
				chosen = o
			}
		}
		if chosen != nil {
			current = append(current, *chosen)
		}
	}
	return current
}

// loadShiftOccurrences returns the user's shifts and attendances dated yesterday, today and tomorrow.
func (s *Services) loadShiftOccurrences(userID uint, now time.Time) ([]shiftOccurrence, []models.Attendance, error) {
	yesterday, tomorrow := startOfDay(now).AddDate(0, 0, -1), startOfDay(now).AddDate(0, 0, 1)

	assignments, err := s.repo.UserShiftAssignment.FindAllActiveForUserDateRange(nil, userID, yesterday, tomorrow, "Shift")
	if err != nil {
		return nil, nil, err
	}
	attendances, err := s.repo.Attendance.FindByUserDateRange(nil, userID, yesterday, tomorrow, "Shift")
	if err != nil {
		return nil, nil, err
	}
	return buildShiftOccurrences(assignments, attendances, now), attendances, nil
}

// findApplicableShift finds the shift a check-in at now belongs to, see pickOccurrence.
// The result can already have an Attendance: the caller must refuse a second check-in.
func (s *Services) findApplicableShift(userID uint, now time.Time) *shiftOccurrence {
	occurrences, _, err := s.loadShiftOccurrences(userID, now)
	if err != nil {
		s.Logger.LogError("findApplicableShift", "Failed to fetch shifts and attendances: %v", err)
		return nil
	}
	return pickOccurrence(occurrences, now)
}

func toAttendanceSessionDTO(att *models.Attendance) dtos.AttendanceSessionDTO {
	return dtos.AttendanceSessionDTO{
		AttendanceDTO: dtos.ToAttendanceDTO(att),
		ShiftName:     att.Shift.Name,
	}
}

// findNearestOffice finds the nearest active office to the given coordinates.
func (s *Services) findNearestOffice(lat, lng float64) (*models.OfficeLocation, float64, error) {
	locations, err := s.repo.OfficeLocation.FindByFieldMap(nil, map[string]interface{}{
		"is_active": true,
	})
	if err != nil {
		s.Logger.LogError("findNearestOffice", "Failed to fetch office locations: %v", err)
		return nil, 0, err
	}

	if len(locations) == 0 {
		return nil, 0, &helpers.CustomError{Message: "Tidak ada lokasi kantor yang aktif"}
	}

	var nearestOffice *models.OfficeLocation
	minDistance := math.MaxFloat64

	for i := range locations {
		dist := haversineDistance(lat, lng, locations[i].Latitude, locations[i].Longitude)
		if dist < minDistance {
			minDistance = dist
			nearestOffice = &locations[i]
		}
	}

	if nearestOffice == nil {
		return nil, 0, &helpers.CustomError{Message: "Tidak dapat menemukan kantor terdekat"}
	}

	return nearestOffice, minDistance, nil
}

// validDateFilter returns s if it's a valid YYYY-MM-DD date string, otherwise nil.
// The raw string is passed straight through to the query so MySQL parses it directly
// as a DATE literal, avoiding Go's time.Time timezone conversion entirely.
func validDateFilter(s *string) *string {
	if s == nil {
		return nil
	}
	if _, err := time.Parse("2006-01-02", *s); err != nil {
		return nil
	}
	return s
}

// haversineDistance calculates the distance between two points on Earth using the Haversine formula.
// Returns distance in meters.
func haversineDistance(lat1, lng1, lat2, lng2 float64) float64 {
	const earthRadius = 6371000 // meters

	dLat := degreesToRadians(lat2 - lat1)
	dLng := degreesToRadians(lng2 - lng1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(degreesToRadians(lat1))*math.Cos(degreesToRadians(lat2))*
			math.Sin(dLng/2)*math.Sin(dLng/2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return earthRadius * c
}

// degreesToRadians converts degrees to radians.
func degreesToRadians(degrees float64) float64 {
	return degrees * math.Pi / 180
}

// AttendanceHistory returns paginated attendance history for the current user.
func (s *Services) AttendanceHistory(ctx context.Context, req dtos.AttendanceHistoryRequest) (*repositories.PagedResult[dtos.AttendanceHistoryDTO], error) {
	s.Logger.LogStart("AttendanceHistory", "Fetching attendance history")

	userID := helpers.GetCallerID(ctx)
	if userID == 0 {
		s.Logger.LogEndWithError("AttendanceHistory", "Invalid token: caller ID not found")
		return nil, helpers.ErrInvalidToken
	}

	dateFrom := validDateFilter(req.DateFrom)
	dateTo := validDateFilter(req.DateTo)

	page := req.Page
	pageSize := req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	result, err := s.repo.Attendance.FindHistory(nil, userID, dateFrom, dateTo, req.Status, page, pageSize, "User", "Shift", "Office")
	if err != nil {
		s.Logger.LogEndWithError("AttendanceHistory", "Failed to fetch history: %v", err)
		return nil, err
	}

	// Convert to DTOs with related data
	historyDTOs := make([]dtos.AttendanceHistoryDTO, len(result.Data))
	for i, att := range result.Data {
		dto := dtos.AttendanceHistoryDTO{
			AttendanceDTO: dtos.ToAttendanceDTO(&att),
		}
		if att.User.ID != 0 {
			dto.UserName = att.User.Name
		}
		if att.Shift.ID != 0 {
			dto.ShiftName = att.Shift.Name
		}
		if att.Office.ID != 0 {
			dto.OfficeName = att.Office.Name
		}
		historyDTOs[i] = dto
	}

	s.Logger.LogEnd("AttendanceHistory", "Found %d records", result.Total)

	return &repositories.PagedResult[dtos.AttendanceHistoryDTO]{
		Data:       historyDTOs,
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}, nil
}

// AttendanceHistoryAll returns paginated attendance history for all users (HR only).
func (s *Services) AttendanceHistoryAll(ctx context.Context, req dtos.AttendanceHistoryRequest) (*repositories.PagedResult[dtos.AttendanceHistoryDTO], error) {
	s.Logger.LogStart("AttendanceHistoryAll", "Fetching all attendance history")

	if !s.Access.HasPermission(ctx, "attendance.view-all") {
		s.Logger.LogEndWithError("AttendanceHistoryAll", "Caller may not view all attendances")
		return nil, helpers.ErrForbidden
	}

	dateFrom := validDateFilter(req.DateFrom)
	dateTo := validDateFilter(req.DateTo)

	page := req.Page
	pageSize := req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	result, err := s.repo.Attendance.FindHistoryAll(nil, nil, "", dateFrom, dateTo, req.Status, page, pageSize, "User", "Shift", "Office")
	if err != nil {
		s.Logger.LogEndWithError("AttendanceHistoryAll", "Failed to fetch history: %v", err)
		return nil, err
	}

	// Convert to DTOs with related data
	historyDTOs := make([]dtos.AttendanceHistoryDTO, len(result.Data))
	for i, att := range result.Data {
		dto := dtos.AttendanceHistoryDTO{
			AttendanceDTO: dtos.ToAttendanceDTO(&att),
		}
		if att.User.ID != 0 {
			dto.UserName = att.User.Name
		}
		if att.Shift.ID != 0 {
			dto.ShiftName = att.Shift.Name
		}
		if att.Office.ID != 0 {
			dto.OfficeName = att.Office.Name
		}
		historyDTOs[i] = dto
	}

	s.Logger.LogEnd("AttendanceHistoryAll", "Found %d records", result.Total)

	return &repositories.PagedResult[dtos.AttendanceHistoryDTO]{
		Data:       historyDTOs,
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}, nil
}

// AttendanceMonthlyStats returns monthly attendance statistics for the current user.
func (s *Services) AttendanceMonthlyStats(ctx context.Context, year, month int) (*dtos.MonthlyStatsResponse, error) {
	s.Logger.LogStart("AttendanceMonthlyStats", "Fetching monthly stats for %d-%d", year, month)

	userID := helpers.GetCallerID(ctx)
	if userID == 0 {
		s.Logger.LogEndWithError("AttendanceMonthlyStats", "Invalid token: caller ID not found")
		return nil, helpers.ErrInvalidToken
	}

	present, late, absent, overtime, avgDurationMins, err := s.repo.Attendance.FindMonthlyStats(nil, userID, year, month)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceMonthlyStats", "Failed to fetch stats: %v", err)
		return nil, err
	}

	avgDuration := "0h 0m"
	if avgDurationMins > 0 {
		h := int(avgDurationMins) / 60
		m := int(avgDurationMins) % 60
		avgDuration = fmt.Sprintf("%dh %dm", h, m)
	}

	response := &dtos.MonthlyStatsResponse{
		TotalPresent:  present,
		TotalLate:     late,
		TotalAbsent:   absent,
		TotalOvertime: overtime,
		AvgDuration:   avgDuration,
	}

	s.Logger.LogEnd("AttendanceMonthlyStats", "Stats: present=%d, late=%d, absent=%d, overtime=%d", present, late, absent, overtime)
	return response, nil
}

// AttendanceCorrect corrects an attendance record (HR only).
func (s *Services) AttendanceCorrect(ctx context.Context, id uint, req dtos.AttendanceCorrectRequest) (*dtos.AttendanceDTO, error) {
	s.Logger.LogStart("AttendanceCorrect", "Correcting attendance record %d", id)

	callerID := helpers.GetCallerID(ctx)
	if callerID == 0 {
		s.Logger.LogEndWithError("AttendanceCorrect", "Invalid token: caller ID not found")
		return nil, helpers.ErrInvalidToken
	}

	// Fetch existing record with shift
	existing, err := s.repo.Attendance.FindByIDWithShift(nil, id)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceCorrect", "Attendance record not found: %v", err)
		return nil, helpers.ErrNotFound
	}

	if req.TimeIn == nil || req.TimeOut == nil {
		return nil, &helpers.CustomError{Message: "time_in dan time_out wajib diisi"}
	}

	// The browser may send another UTC offset; shift hours are in server time.
	timeIn, timeOut := req.TimeIn.Local(), req.TimeOut.Local()
	if !timeOut.After(timeIn) {
		return nil, &helpers.FieldError{Field: "time_out", Message: "Jam check-out harus setelah jam check-in"}
	}

	// Same calculation as check-in and check-out, based on the date of the record
	shiftStartTime, shiftEndTime, ok := shiftWindow(attendanceShift(existing), existing.Date)
	if !ok {
		s.Logger.LogEndWithError("AttendanceCorrect", "Shift %d has invalid hours", existing.ShiftID)
		return nil, errInvalidShiftHours
	}

	// A mistyped date would save hundreds of hours of work
	if timeIn.Before(shiftStartTime.Add(-maxAfterShift)) || timeIn.After(shiftEndTime.Add(maxAfterShift)) {
		return nil, &helpers.FieldError{Field: "time_in", Message: "Jam check-in terlalu jauh dari jadwal shift tanggal " + existing.Date.Format("02/01/2006")}
	}
	if timeOut.After(shiftEndTime.Add(maxAfterShift)) {
		return nil, &helpers.FieldError{Field: "time_out", Message: "Jam check-out terlalu jauh dari jadwal shift tanggal " + existing.Date.Format("02/01/2006")}
	}
	if timeOut.After(time.Now()) {
		return nil, &helpers.FieldError{Field: "time_out", Message: "Jam check-out belum lewat"}
	}

	status := "present"
	if isLate(timeIn, shiftStartTime) {
		status = "late"
	}
	work := calculateWork(shiftStartTime, shiftEndTime, timeIn, timeOut)

	now := time.Now()
	var result *models.Attendance

	res, err := s.repo.TxManager.WithinTransactionWithResult(func(tx *gorm.DB) (interface{}, error) {
		var err error
		result, err = s.repo.Attendance.UpdateMap(tx, &models.Attendance{ID: id}, map[string]interface{}{
			"time_in":           timeIn,
			"time_out":          timeOut,
			"status":            status,
			"status_out":        work.StatusOut,
			"duration":          work.Duration,
			"duration_minutes":  work.DurationMinutes,
			"overtime_minutes":  work.OvertimeMinutes,
			"corrected_by":      callerID,
			"corrected_at":      now,
			"correction_reason": req.CorrectionReason,
		})
		if err != nil {
			return nil, err
		}

		_ = s.NotificationCreate(ctx, &NotificationCreateParams{
			UserID:  existing.UserID,
			Type:    "warning",
			Title:   "Absensi Dikoreksi",
			Message: fmt.Sprintf("Record absensi #%d telah dikoreksi oleh HR", id),
			Data: map[string]interface{}{
				"id":           id,
				"user_id":      result.UserID,
				"corrected_by": callerID,
			},
		})

		return result, nil
	})
	if err != nil {
		s.Logger.LogEndWithError("AttendanceCorrect", "Failed to correct attendance: %v", err)
		return nil, err
	}

	result = res.(*models.Attendance)
	dto := dtos.ToAttendanceDTO(result)
	s.Logger.LogEnd("AttendanceCorrect", "Attendance %d corrected by user %d, status=%s, duration=%s", id, callerID, status, work.Duration)
	return &dto, nil
}

// AttendanceReport returns attendance report with filters (HR only).
func (s *Services) AttendanceReport(ctx context.Context, req dtos.AttendanceReportRequest) (*repositories.PagedResult[dtos.AttendanceHistoryDTO], error) {
	s.Logger.LogStart("AttendanceReport", "Fetching attendance report")

	dateFrom := validDateFilter(req.DateFrom)
	dateTo := validDateFilter(req.DateTo)

	page := req.Page
	pageSize := req.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	result, err := s.repo.Attendance.FindHistoryAll(nil, req.UserID, req.Department, dateFrom, dateTo, req.Status, page, pageSize, "User", "Shift", "Office")
	if err != nil {
		s.Logger.LogEndWithError("AttendanceReport", "Failed to fetch report: %v", err)
		return nil, err
	}

	// Convert to DTOs with related data
	reportDTOs := make([]dtos.AttendanceHistoryDTO, len(result.Data))
	for i, att := range result.Data {
		dto := dtos.AttendanceHistoryDTO{
			AttendanceDTO: dtos.ToAttendanceDTO(&att),
		}
		if att.User.ID != 0 {
			dto.UserName = att.User.Name
		}
		if att.Shift.ID != 0 {
			dto.ShiftName = att.Shift.Name
		}
		if att.Office.ID != 0 {
			dto.OfficeName = att.Office.Name
		}
		reportDTOs[i] = dto
	}

	s.Logger.LogEnd("AttendanceReport", "Found %d records", result.Total)

	return &repositories.PagedResult[dtos.AttendanceHistoryDTO]{
		Data:       reportDTOs,
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}, nil
}

// maxReportExportRows caps how many rows a single Excel export may contain.
// Reports larger than this must be narrowed (e.g. by date range) instead of exported wholesale.
const maxReportExportRows = 10000

// AttendanceReportExport builds an Excel workbook for the attendance report (HR only).
func (s *Services) AttendanceReportExport(ctx context.Context, req dtos.AttendanceReportRequest) (*excelize.File, error) {
	s.Logger.LogStart("AttendanceReportExport", "Exporting attendance report to Excel")

	dateFrom := validDateFilter(req.DateFrom)
	dateTo := validDateFilter(req.DateTo)

	// Fetch up to maxReportExportRows in one page — if the true total exceeds
	// that, reject instead of silently exporting a truncated file.
	result, err := s.repo.Attendance.FindHistoryAll(nil, req.UserID, req.Department, dateFrom, dateTo, req.Status, 1, maxReportExportRows, "User", "Shift", "Office")
	if err != nil {
		s.Logger.LogEndWithError("AttendanceReportExport", "Failed to fetch report: %v", err)
		return nil, err
	}

	if result.Total > maxReportExportRows {
		s.Logger.LogEndWithError("AttendanceReportExport", "Report too large: %d rows", result.Total)
		return nil, &helpers.CustomError{Message: fmt.Sprintf("Data terlalu banyak untuk diekspor (%d baris, maks %d). Silakan persempit rentang tanggal atau filter lainnya.", result.Total, maxReportExportRows)}
	}

	f := excelize.NewFile()
	const sheet = "Laporan Absensi"
	f.SetSheetName(f.GetSheetName(0), sheet)

	headers := []string{"Tanggal", "Nama Karyawan", "Shift", "Kantor", "Check-in", "Check-out", "Durasi", "Lembur (menit)", "Status", "Status Keluar"}
	for col, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		f.SetCellValue(sheet, cell, h)
	}

	colWidths := []float64{14, 24, 16, 20, 12, 12, 12, 16, 14, 16}
	for col, w := range colWidths {
		colName, _ := excelize.ColumnNumberToName(col + 1)
		f.SetColWidth(sheet, colName, colName, w)
	}

	headerStyle, styleErr := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"4472C4"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})
	if styleErr == nil {
		lastCol, _ := excelize.ColumnNumberToName(len(headers))
		f.SetCellStyle(sheet, "A1", lastCol+"1", headerStyle)
	}

	statusLabels := map[string]string{"present": "Hadir", "late": "Terlambat", "absent": "Tidak Hadir"}
	statusOutLabels := map[string]string{"on_time": "Tepat Waktu", "early_leave": "Pulang Cepat", statusOutForgot: "Lupa Check-out"}

	for i, att := range result.Data {
		row := i + 2

		userName := ""
		if att.User.ID != 0 {
			userName = att.User.Name
		}
		shiftName := ""
		if att.Shift.ID != 0 {
			shiftName = att.Shift.Name
		}
		officeName := ""
		if att.Office.ID != 0 {
			officeName = att.Office.Name
		}
		timeIn, timeOut := "-", "-"
		if att.TimeIn != nil {
			timeIn = att.TimeIn.Format("15:04")
		}
		if att.TimeOut != nil {
			timeOut = att.TimeOut.Format("15:04")
		}
		status := statusLabels[att.Status]
		if status == "" {
			status = att.Status
		}

		values := []interface{}{
			att.Date.Format("2006-01-02"),
			userName,
			shiftName,
			officeName,
			timeIn,
			timeOut,
			att.Duration,
			att.OvertimeMinutes,
			status,
			statusOutLabels[att.StatusOut],
		}
		for col, v := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			f.SetCellValue(sheet, cell, v)
		}
	}

	s.Logger.LogEnd("AttendanceReportExport", "Exported %d rows", len(result.Data))
	return f, nil
}

// AttendanceLateStats returns late attendance statistics (HR only).
func (s *Services) AttendanceLateStats(ctx context.Context, dateFrom, dateTo *string, userID *uint, page, pageSize int) (*dtos.LateStatsResponse, error) {
	s.Logger.LogStart("AttendanceLateStats", "Fetching late statistics")

	df := validDateFilter(dateFrom)
	dt := validDateFilter(dateTo)

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}

	result, err := s.repo.Attendance.FindLateStats(nil, df, dt, userID, page, pageSize, "User", "Shift", "Office")
	if err != nil {
		s.Logger.LogEndWithError("AttendanceLateStats", "Failed to fetch late stats: %v", err)
		return nil, err
	}

	// Totals and trend cover every matching record, only the details are paged
	days, err := s.repo.Attendance.FindLateTrend(nil, df, dt, userID)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceLateStats", "Failed to fetch late trend: %v", err)
		return nil, err
	}
	totalLateDays, totalLateMinutes := 0, 0
	trend := make([]dtos.LateTrendDTO, len(days))
	for i, d := range days {
		totalLateDays += d.LateCount
		totalLateMinutes += d.TotalMinutes
		trend[i] = dtos.LateTrendDTO{
			Date:         d.Date.Format("2006-01-02"),
			LateCount:    d.LateCount,
			TotalMinutes: d.TotalMinutes,
		}
	}

	details := make([]dtos.LateDetailDTO, len(result.Data))
	for i, att := range result.Data {
		// Late minutes count from the shift start on the record's date (correct for a night shift after midnight)
		lateMinutes := 0
		if start, _, ok := shiftWindow(attendanceShift(&att), att.Date); ok && att.TimeIn != nil {
			lateMinutes = max(0, int(att.TimeIn.Sub(start).Minutes()))
		}

		// Build detail
		userName := ""
		if att.User.ID != 0 {
			userName = att.User.Name
		}
		shiftName := ""
		if att.Shift.ID != 0 {
			shiftName = att.Shift.Name
		}
		officeName := ""
		if att.Office.ID != 0 {
			officeName = att.Office.Name
		}

		timeIn := time.Time{}
		if att.TimeIn != nil {
			timeIn = *att.TimeIn
		}

		details[i] = dtos.LateDetailDTO{
			ID:          att.ID,
			UserID:      att.UserID,
			UserName:    userName,
			Date:        att.Date,
			ShiftName:   shiftName,
			TimeIn:      timeIn,
			LateMinutes: lateMinutes,
			OfficeName:  officeName,
		}
	}

	avgLateMinutes := float64(0)
	if totalLateDays > 0 {
		avgLateMinutes = float64(totalLateMinutes) / float64(totalLateDays)
	}

	response := &dtos.LateStatsResponse{
		TotalLateDays:  totalLateDays,
		TotalRecords:   result.Total,
		AvgLateMinutes: avgLateMinutes,
		Trend:          trend,
		Details:        details,
	}

	s.Logger.LogEnd("AttendanceLateStats", "Found %d late records, avg %.1f minutes", totalLateDays, avgLateMinutes)
	return response, nil
}
