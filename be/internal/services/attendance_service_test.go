package services

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/reshap0318/hadirYuk/internal/models"
)

func testTime(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func testShift(id uint, start, end string) models.Shift {
	return models.Shift{ID: id, Name: fmt.Sprint("S", id), StartTime: start, EndTime: end, FlexiMinutes: 15}
}

// testAssignment assigns the shift for 1-20 December.
func testAssignment(shift models.Shift) models.UserShiftAssignment {
	end := testTime("2026-12-20 00:00")
	return models.UserShiftAssignment{ShiftID: shift.ID, Shift: shift, StartDate: testTime("2026-12-01 00:00"), EndDate: &end}
}

// testAttendance is an attendance; empty in = absent, empty out = still active.
func testAttendance(id uint, shift models.Shift, date, in, out string) models.Attendance {
	a := models.Attendance{ID: id, ShiftID: shift.ID, Shift: shift, Date: testTime(date + " 00:00"), Status: "absent"}
	if in != "" {
		t := testTime(in)
		a.TimeIn, a.Status = &t, "present"
	}
	if out != "" {
		t := testTime(out)
		a.TimeOut = &t
	}
	return a
}

var (
	dayShift      = testShift(1, "08:00", "17:00")
	nightShift    = testShift(2, "22:00", "06:00")
	midnightShift = testShift(3, "00:00", "08:00")
	morningShift  = testShift(4, "08:00", "12:00")
	noonShift     = testShift(5, "12:00", "16:00")
	overlapShort  = testShift(6, "12:00", "18:00")
	overlapLong   = testShift(7, "12:00", "20:00")
)

func TestPickOccurrence(t *testing.T) {
	for _, c := range []struct {
		name     string
		now      string
		shifts   []models.Shift
		rows     []models.Attendance
		want     string // "<shift id> <date>", "" = none
		attended bool
	}{
		{"day: before the window", "2026-12-10 07:44", []models.Shift{dayShift}, nil, "", false},
		{"day: window opens", "2026-12-10 07:45", []models.Shift{dayShift}, nil, "1 2026-12-10", false},
		{"day: until the end", "2026-12-10 17:00", []models.Shift{dayShift}, nil, "1 2026-12-10", false},
		{"day: after the end", "2026-12-10 17:01", []models.Shift{dayShift}, nil, "", false},
		{"day: already attended is flagged", "2026-12-10 16:50", []models.Shift{dayShift},
			[]models.Attendance{testAttendance(1, dayShift, "2026-12-10", "2026-12-10 08:00", "2026-12-10 16:46")}, "1 2026-12-10", true},
		{"day: absent row is flagged too", "2026-12-10 16:50", []models.Shift{dayShift},
			[]models.Attendance{testAttendance(1, dayShift, "2026-12-10", "", "")}, "1 2026-12-10", true},
		{"day: after the assignment", "2026-12-21 09:00", []models.Shift{dayShift}, nil, "", false},
		{"night: after midnight is last night", "2026-12-10 00:30", []models.Shift{nightShift}, nil, "2 2026-12-09", false},
		{"night: evening is tonight", "2026-12-10 21:45", []models.Shift{nightShift}, nil, "2 2026-12-10", false},
		{"night: before the assignment", "2026-12-01 00:30", []models.Shift{nightShift}, nil, "", false},
		{"night: last night of the assignment", "2026-12-21 00:30", []models.Shift{nightShift}, nil, "2 2026-12-20", false},
		{"00:00: early check-in is tomorrow's", "2026-12-10 23:45", []models.Shift{midnightShift}, nil, "3 2026-12-11", false},
		{"00:00: too early", "2026-12-10 23:44", []models.Shift{midnightShift}, nil, "", false},
		{"00:00: early for the first day", "2026-11-30 23:50", []models.Shift{midnightShift}, nil, "3 2026-12-01", false},
		{"00:00: not after the last day", "2026-12-20 23:50", []models.Shift{midnightShift}, nil, "", false},
		{"back to back: first not attended", "2026-12-10 11:50", []models.Shift{morningShift, noonShift}, nil, "4 2026-12-10", false},
		{"back to back: first done", "2026-12-10 11:50", []models.Shift{morningShift, noonShift},
			[]models.Attendance{testAttendance(1, morningShift, "2026-12-10", "2026-12-10 08:00", "2026-12-10 11:46")}, "5 2026-12-10", false},
		{"overlap: earliest end", "2026-12-10 12:05", []models.Shift{overlapLong, overlapShort}, nil, "6 2026-12-10", false},
		{"overlap: other one after the first", "2026-12-10 17:50", []models.Shift{overlapShort, overlapLong},
			[]models.Attendance{testAttendance(1, overlapShort, "2026-12-10", "2026-12-10 12:00", "2026-12-10 17:46")}, "7 2026-12-10", false},
		{"deleted shift has no hours", "2026-12-10 09:00", []models.Shift{{ID: 9}}, nil, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var assignments []models.UserShiftAssignment
			for _, shift := range c.shifts {
				assignments = append(assignments, testAssignment(shift))
			}
			got, attended := "", false
			if o := pickOccurrence(buildShiftOccurrences(assignments, c.rows, testTime(c.now)), testTime(c.now)); o != nil {
				got, attended = fmt.Sprint(o.Assignment.ShiftID, " ", o.ShiftDate.Format("2006-01-02")), o.Attendance != nil
			}
			if got != c.want || attended != c.attended {
				t.Errorf("got %q attended=%v, want %q attended=%v", got, attended, c.want, c.attended)
			}
		})
	}
}

func TestBuildTodayStatus(t *testing.T) {
	lastNightDone := testAttendance(1, nightShift, "2026-12-09", "2026-12-09 22:00", "2026-12-10 05:50")
	lastNightActive := testAttendance(1, nightShift, "2026-12-09", "2026-12-09 22:00", "")
	yesterdayForgotten := testAttendance(1, dayShift, "2026-12-09", "2026-12-09 08:00", "")
	oldForgotten := testAttendance(1, dayShift, "2026-12-05", "2026-12-05 08:00", "")
	midnightDone := testAttendance(1, midnightShift, "2026-12-10", "2026-12-10 00:00", "2026-12-10 08:00")
	midnightEarly := testAttendance(2, midnightShift, "2026-12-11", "2026-12-10 23:50", "")

	for _, c := range []struct {
		name     string
		now      string
		shifts   []models.Shift
		rows     []models.Attendance
		active   *models.Attendance
		cards    string // "<shift id>:<status>" per card
		action   string // "<action> <shift id>"
		sessions int
		crossDay bool
	}{
		{"day: before the shift", "2026-12-10 07:00", []models.Shift{dayShift}, nil, nil, "1:not_started", "waiting", 0, false},
		{"day: missed", "2026-12-10 17:01", []models.Shift{dayShift}, nil, nil, "1:missed", "waiting", 0, false},
		{"day: marked absent", "2026-12-10 18:00", []models.Shift{dayShift},
			[]models.Attendance{testAttendance(1, dayShift, "2026-12-10", "", "")}, nil, "1:missed", "waiting", 0, false},
		{"day: open", "2026-12-10 07:50", []models.Shift{dayShift}, nil, nil, "1:not_started", "checkin 1", 0, false},
		{"day: done inside the window", "2026-12-10 16:50", []models.Shift{dayShift},
			[]models.Attendance{testAttendance(1, dayShift, "2026-12-10", "2026-12-10 08:00", "2026-12-10 16:46")}, nil, "1:completed", "done", 1, false},
		{"day: yesterday forgotten does not touch today's card", "2026-12-10 09:00", []models.Shift{dayShift},
			[]models.Attendance{yesterdayForgotten}, &yesterdayForgotten, "1:not_started", "checkout 1", 1, true},
		{"day: forgotten days ago is still listed", "2026-12-10 09:00", []models.Shift{dayShift},
			nil, &oldForgotten, "1:not_started", "checkout 1", 1, true},
		{"day: yesterday's finished session is gone", "2026-12-10 07:00", []models.Shift{dayShift},
			[]models.Attendance{testAttendance(1, dayShift, "2026-12-09", "2026-12-09 08:00", "2026-12-09 17:00")}, nil, "1:not_started", "waiting", 0, false},
		{"night: running after midnight is normal", "2026-12-10 03:00", []models.Shift{nightShift},
			[]models.Attendance{lastNightActive}, &lastNightActive, "2:active", "checkout 2", 1, false},
		{"night: not checked in yet after midnight", "2026-12-10 00:30", []models.Shift{nightShift}, nil, nil, "2:not_started", "checkin 2", 0, false},
		{"night: forgotten", "2026-12-10 15:00", []models.Shift{nightShift},
			[]models.Attendance{lastNightActive}, &lastNightActive, "2:active", "checkout 2", 1, true},
		{"night: left just before the end", "2026-12-10 05:55", []models.Shift{nightShift},
			[]models.Attendance{lastNightDone}, nil, "2:completed", "done", 1, false},
		{"night: tonight after last night", "2026-12-10 15:00", []models.Shift{nightShift},
			[]models.Attendance{lastNightDone}, nil, "2:not_started", "waiting", 1, false},
		{"night: tonight opens", "2026-12-10 21:50", []models.Shift{nightShift},
			[]models.Attendance{lastNightDone}, nil, "2:not_started", "checkin 2", 1, false},
		{"night: absent last night", "2026-12-10 15:00", []models.Shift{nightShift},
			[]models.Attendance{testAttendance(1, nightShift, "2026-12-09", "", "")}, nil, "2:not_started", "waiting", 0, false},
		{"00:00: today done, tomorrow opens", "2026-12-10 23:50", []models.Shift{midnightShift},
			[]models.Attendance{midnightDone}, nil, "3:not_started", "checkin 3", 1, false},
		{"00:00: checked in early for tomorrow", "2026-12-10 23:55", []models.Shift{midnightShift},
			[]models.Attendance{midnightDone, midnightEarly}, &midnightEarly, "3:active", "checkout 3", 2, false},
		{"two shifts: second is next", "2026-12-10 11:50", []models.Shift{morningShift, noonShift},
			[]models.Attendance{testAttendance(1, morningShift, "2026-12-10", "2026-12-10 08:00", "2026-12-10 11:46")}, nil,
			"4:completed 5:not_started", "checkin 5", 1, false},
		{"same shift assigned twice is one card", "2026-12-10 09:00", []models.Shift{dayShift, dayShift}, nil, nil, "1:not_started", "checkin 1", 0, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var assignments []models.UserShiftAssignment
			for _, shift := range c.shifts {
				assignments = append(assignments, testAssignment(shift))
			}
			r := buildTodayStatus(testTime(c.now), c.active, buildShiftOccurrences(assignments, c.rows, testTime(c.now)), c.rows)

			var cards []string
			for _, shift := range r.TodaysShifts {
				cards = append(cards, fmt.Sprintf("%d:%s", shift.ID, shift.Status))
			}
			action := r.CurrentAction.Action
			if r.CurrentAction.Shift != nil {
				action += fmt.Sprint(" ", r.CurrentAction.Shift.ID)
			}
			if got := strings.Join(cards, " "); got != c.cards || action != c.action {
				t.Errorf("got cards=%q action=%q, want %q %q", got, action, c.cards, c.action)
			}
			if len(r.Sessions) != c.sessions || (r.CurrentAction.CrossDaySession != nil) != c.crossDay {
				t.Errorf("got %d sessions, cross day %v, want %d %v", len(r.Sessions), r.CurrentAction.CrossDaySession, c.sessions, c.crossDay)
			}
			activeListed := false
			for _, session := range r.Sessions {
				activeListed = activeListed || (session.TimeIn != nil && session.TimeOut == nil)
			}
			if activeListed != (c.active != nil) {
				t.Errorf("active session in sessions: %v, want %v", activeListed, c.active != nil)
			}
		})
	}
}

func TestIsLate(t *testing.T) {
	start := testTime("2026-12-10 08:00")
	for offset, want := range map[time.Duration]bool{-time.Minute: false, 0: false, 59 * time.Second: false, time.Minute: true} {
		if got := isLate(start.Add(offset), start); got != want {
			t.Errorf("start %+v: late=%v, want %v", offset, got, want)
		}
	}
}

func TestCalculateWork(t *testing.T) {
	for _, c := range []struct {
		name    string
		shift   models.Shift
		in, out string
		want    workResult
	}{
		{"day: exact", dayShift, "2026-12-10 08:00", "2026-12-10 17:00", workResult{"on_time", "9h 0m", 540, 0}},
		{"day: early check-in is not counted", dayShift, "2026-12-10 07:50", "2026-12-10 16:50", workResult{"early_leave", "8h 50m", 530, 0}},
		{"day: overtime past midnight", dayShift, "2026-12-10 08:00", "2026-12-11 00:30", workResult{"on_time", "16h 30m", 990, 450}},
		{"day: left before the start", dayShift, "2026-12-10 07:00", "2026-12-10 07:30", workResult{"early_leave", "0h 0m", 0, 0}},
		{"day: came after the end", dayShift, "2026-12-10 18:00", "2026-12-10 19:00", workResult{"on_time", "1h 0m", 60, 60}},
		{"night: overtime", nightShift, "2026-12-10 22:00", "2026-12-11 06:30", workResult{"on_time", "8h 30m", 510, 30}},
		{"night: left before midnight", nightShift, "2026-12-10 22:00", "2026-12-10 23:00", workResult{"early_leave", "1h 0m", 60, 0}},
	} {
		t.Run(c.name, func(t *testing.T) {
			start, end, ok := shiftWindow(c.shift, testTime("2026-12-10 00:00"))
			if !ok {
				t.Fatal("shift hours not read")
			}
			if got := calculateWork(start, end, testTime(c.in), testTime(c.out)); got != c.want {
				t.Errorf("got %+v, want %+v", got, c.want)
			}
		})
	}
}

func TestCloseWork(t *testing.T) {
	start, end, _ := shiftWindow(dayShift, testTime("2026-12-10 00:00"))
	forgot := workResult{"forgot", "9h 0m", 540, 0}
	for _, c := range []struct {
		name, out, reason string
		want              workResult
		ask               bool
	}{
		{"six hours later is not asked", "2026-12-10 23:00", "", workResult{"on_time", "15h 0m", 900, 360}, false},
		{"later is asked", "2026-12-11 08:00", "", workResult{}, true},
		{"overtime", "2026-12-11 08:00", "overtime", workResult{"on_time", "24h 0m", 1440, 900}, false},
		{"forgot", "2026-12-11 08:00", "forgot", forgot, false},
		{"after more than a day it was forgotten", "2026-12-11 17:01", "overtime", forgot, false},
		{"an answer nobody asked for is ignored", "2026-12-10 18:00", "forgot", workResult{"on_time", "10h 0m", 600, 60}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := closeWork(start, end, testTime("2026-12-10 08:00"), testTime(c.out), c.reason)
			if (err != nil) != c.ask || got != c.want {
				t.Errorf("got %+v, %v", got, err)
			}
		})
	}
}

// The hours recorded at check-in stay valid when HR edits the shift afterwards.
func TestEditedShiftKeepsRecordedHours(t *testing.T) {
	edited := testShift(1, "09:00", "18:00")
	att := testAttendance(1, edited, "2026-12-10", "2026-12-10 08:30", "")
	att.ShiftStart, att.ShiftEnd = "08:00", "17:00"
	now := testTime("2026-12-10 12:00")
	rows := []models.Attendance{att}
	r := buildTodayStatus(now, &att, buildShiftOccurrences([]models.UserShiftAssignment{testAssignment(edited)}, rows, now), rows)
	if r.TodaysShifts[0].StartTime != "08:00" || r.CurrentAction.Shift.EndTime != "17:00" {
		t.Errorf("card %s, action until %s", r.TodaysShifts[0].StartTime, r.CurrentAction.Shift.EndTime)
	}
}
