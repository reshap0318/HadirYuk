package services

import (
	"testing"
	"time"

	"github.com/reshap0318/hadirYuk/internal/models"
)

func TestParseAssignmentDates(t *testing.T) {
	start, end, err := parseAssignmentDates("2026-12-31", "2026-12-31")
	if err != nil || end == nil || !end.Equal(start) || start.Hour() != 0 || start.Location() != time.Local {
		t.Errorf("same day: start=%v end=%v err=%v", start, end, err)
	}
	if _, end, err := parseAssignmentDates("2026-12-31", ""); err != nil || end != nil {
		t.Errorf("open end: end=%v err=%v", end, err)
	}
	if _, _, err := parseAssignmentDates("2026-12-31", "2026-12-01"); err == nil {
		t.Error("end before start accepted")
	}
}

func TestDailyStatusByUser(t *testing.T) {
	got := dailyStatusByUser([]models.Attendance{
		{UserID: 1, Status: "present"}, {UserID: 1, Status: "late"}, {UserID: 1, Status: "absent"},
		{UserID: 2, Status: "absent"}, {UserID: 2, Status: "present"},
		{UserID: 3, Status: "absent"},
	})
	if len(got) != 3 || got[1] != "late" || got[2] != "present" || got[3] != "absent" {
		t.Errorf("got %v", got)
	}
}
