package services

import (
	"bytes"
	"context"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"

	"github.com/reshap0318/hadirYuk/internal/models"
)

func exportFixture(name string) models.Attendance {
	in := time.Date(2026, 12, 1, 8, 5, 0, 0, time.Local)
	return models.Attendance{
		Date: in, TimeIn: &in, Status: "late", OvertimeMinutes: 7, MethodIn: models.MethodQR,
		User:   models.User{Name: name},
		Shift:  models.Shift{Name: "Pagi"},
		Office: models.OfficeLocation{Name: "Kantor Pusat"},
	}
}

func TestReportRowAndSummary(t *testing.T) {
	att := exportFixture("Budi")
	want := []interface{}{"2026-12-01", "Budi", "Pagi", "Kantor Pusat", "08:05", "-", "", 7, "Terlambat", "", "QR Code", "-"}
	if got := reportRow(&att); !reflect.DeepEqual(got, want) || len(got) != len(reportColumns) {
		t.Errorf("row = %#v", got)
	}
	for method, l := range map[string]string{"gps": "GPS", "qr": "QR Code", "manual": "Koreksi HR", "": "-"} {
		if got := label(methodLabels, method); got != l {
			t.Errorf("label(%q) = %q, want %q", method, got, l)
		}
	}

	atts := []models.Attendance{{Status: "present", OvertimeMinutes: 30}, att, {Status: "absent"}, {Status: "absent"}}
	wantSum := []summaryLine{{"Total Hadir", 1}, {"Total Terlambat", 1}, {"Total Tidak Hadir", 2}, {"Total Lembur (menit)", 37}}
	if got := reportSummary(atts); !reflect.DeepEqual(got, wantSum) {
		t.Errorf("summary = %v", got)
	}
}

// A name that looks like a formula stays text, and the summary stays numeric.
func TestReportExcel(t *testing.T) {
	names := []string{`=HYPERLINK("http://x","y")`, "+1+1", "-2+3", "@SUM(A1)"}
	var atts []models.Attendance
	for _, n := range names {
		atts = append(atts, exportFixture(n))
	}
	built, err := buildReportExcel(atts)
	if err != nil {
		t.Fatal(err)
	}
	buf, err := built.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(buf)
	if err != nil {
		t.Fatal(err)
	}
	const sheet = "Laporan Absensi"
	for i, n := range names {
		cell, _ := excelize.CoordinatesToCellName(2, i+2)
		formula, _ := f.GetCellFormula(sheet, cell)
		kind, _ := f.GetCellType(sheet, cell)
		value, _ := f.GetCellValue(sheet, cell)
		if formula != "" || kind != excelize.CellTypeSharedString || value != n {
			t.Errorf("%s: value %q, formula %q, type %v", cell, value, formula, kind)
		}
	}
	// 4 rows end at row 5, row 6 is empty, the summary is in rows 7-10.
	for cell, want := range map[string]string{"B7": "Total Hadir", "C8": "4", "C10": "28", "B6": ""} {
		if got, _ := f.GetCellValue(sheet, cell); got != want {
			t.Errorf("%s = %q, want %q", cell, got, want)
		}
	}
	for _, cell := range []string{"H2", "C7", "C10"} {
		if kind, _ := f.GetCellType(sheet, cell); kind == excelize.CellTypeSharedString || kind == excelize.CellTypeInlineString {
			t.Errorf("%s is text, want a number", cell)
		}
	}
}

func TestReportPDF(t *testing.T) {
	pages := func(atts []models.Attendance) int {
		t.Helper()
		out, err := buildReportPDF(atts, []string{"Periode: Semua tanggal", "Departemen: Café – R&D"}, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("%%EOF")) {
			t.Fatal("not a PDF file")
		}
		return len(regexp.MustCompile(`/Type /Page\n`).FindAll(out, -1))
	}
	odd := []models.Attendance{exportFixture("José – Ñandú 王伟 Đặng"), exportFixture(strings.Repeat("Panjang", 36)), exportFixture("")}
	if got := pages(odd); got != 1 {
		t.Errorf("3 rows: %d pages", got)
	}
	if got := pages(nil); got != 1 {
		t.Errorf("no rows: %d pages", got)
	}
	many := make([]models.Attendance, 200)
	for i := range many {
		many[i] = exportFixture("Budi")
	}
	if got := pages(many); got < 6 {
		t.Errorf("200 rows: %d pages", got)
	}
}

// A client that left must not wait for the export slot.
func TestLockExportCancelled(t *testing.T) {
	exportSlot <- struct{}{}
	defer func() { <-exportSlot }()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := lockExport(ctx); err != context.Canceled {
		t.Errorf("err = %v", err)
	}
}
