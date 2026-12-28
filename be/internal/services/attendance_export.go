package services

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"
	"golang.org/x/text/unicode/norm"

	"github.com/reshap0318/hadirYuk/internal/dtos"
	"github.com/reshap0318/hadirYuk/internal/helpers"
	"github.com/reshap0318/hadirYuk/internal/models"
)

// maxReportExportRows caps how many rows a single export may contain.
// Reports larger than this must be narrowed (e.g. by date range) instead of exported wholesale.
const maxReportExportRows = 10000

// One export at a time: a full one takes about 100 MB and the container has 256 MB.
// A channel, not a mutex, so a client that left stops waiting.
var exportSlot = make(chan struct{}, 1)

// lockExport waits for the export slot; free it with <-exportSlot.
func lockExport(ctx context.Context) error {
	select {
	case exportSlot <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

var (
	statusLabels    = map[string]string{"present": "Hadir", "late": "Terlambat", "absent": "Tidak Hadir"}
	statusOutLabels = map[string]string{"on_time": "Tepat Waktu", "early_leave": "Pulang Cepat", statusOutForgot: "Lupa Check-out"}
	methodLabels    = map[string]string{models.MethodGPS: "GPS", models.MethodQR: "QR Code", models.MethodManual: "Koreksi HR", "": "-"}
)

// reportColumns are the columns of both export files. PDF widths are in mm and fill an A4 landscape page.
var reportColumns = []struct {
	title                string
	excelWidth, pdfWidth float64
}{
	{"Tanggal", 14, 19},
	{"Nama Karyawan", 24, 50},
	{"Shift", 16, 24},
	{"Kantor", 20, 34},
	{"Check-in", 12, 15},
	{"Check-out", 12, 17},
	{"Durasi", 12, 16},
	{"Lembur (menit)", 16, 17},
	{"Status", 14, 20},
	{"Status Keluar", 16, 25},
	{"Metode Masuk", 16, 20},
	{"Metode Keluar", 16, 20},
}

// label returns the text for a stored value, or the value itself if it is not known.
func label(labels map[string]string, value string) string {
	if l, ok := labels[value]; ok {
		return l
	}
	return value
}

// reportRow is one line of an export, in the order of reportColumns. Overtime stays a number for Excel.
func reportRow(att *models.Attendance) []interface{} {
	timeIn, timeOut := "-", "-"
	if att.TimeIn != nil {
		timeIn = att.TimeIn.Format("15:04")
	}
	if att.TimeOut != nil {
		timeOut = att.TimeOut.Format("15:04")
	}
	// A relation that was not found has empty names.
	return []interface{}{
		att.Date.Format("2006-01-02"),
		att.User.Name,
		att.Shift.Name,
		att.Office.Name,
		timeIn,
		timeOut,
		att.Duration,
		att.OvertimeMinutes,
		label(statusLabels, att.Status),
		label(statusOutLabels, att.StatusOut),
		label(methodLabels, att.MethodIn),
		label(methodLabels, att.MethodOut),
	}
}

type summaryLine struct {
	label string
	value int
}

// reportSummary counts all rows of a file. "Hadir" is on time only; late is counted separately.
func reportSummary(atts []models.Attendance) []summaryLine {
	byStatus := map[string]int{}
	overtime := 0
	for _, att := range atts {
		byStatus[att.Status]++
		overtime += att.OvertimeMinutes
	}
	return []summaryLine{
		{"Total Hadir", byStatus["present"]},
		{"Total Terlambat", byStatus["late"]},
		{"Total Tidak Hadir", byStatus["absent"]},
		{"Total Lembur (menit)", overtime},
	}
}

// exportAttendances loads every row that matches the report filters.
func (s *Services) exportAttendances(ctx context.Context, req dtos.AttendanceReportRequest) ([]models.Attendance, error) {
	// Fetch up to maxReportExportRows in one page — if the true total exceeds
	// that, reject instead of silently exporting a truncated file.
	result, err := s.repo.Attendance.FindHistoryAll(s.repo.Attendance.DB.WithContext(ctx), req.UserID, req.Department, validDateFilter(req.DateFrom), validDateFilter(req.DateTo), req.Status, 1, maxReportExportRows, "User", "Shift", "Office")
	if err != nil {
		return nil, err
	}
	if result.Total > maxReportExportRows {
		return nil, &helpers.CustomError{Message: fmt.Sprintf("Data terlalu banyak untuk diekspor (%d baris, maks %d). Silakan persempit rentang tanggal atau filter lainnya.", result.Total, maxReportExportRows)}
	}
	return result.Data, nil
}

// AttendanceReportExport builds an Excel workbook for the attendance report (HR only).
func (s *Services) AttendanceReportExport(ctx context.Context, req dtos.AttendanceReportRequest) (*excelize.File, error) {
	s.Logger.LogStart("AttendanceReportExport", "Exporting attendance report to Excel")
	if err := lockExport(ctx); err != nil {
		s.Logger.LogEnd("AttendanceReportExport", "Client left while waiting: %v", err)
		return nil, err
	}
	defer func() { <-exportSlot }()

	atts, err := s.exportAttendances(ctx, req)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceReportExport", "Failed to fetch report: %v", err)
		return nil, err
	}

	f, err := buildReportExcel(atts)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceReportExport", "Failed to build Excel: %v", err)
		return nil, err
	}

	s.Logger.LogEnd("AttendanceReportExport", "Exported %d rows", len(atts))
	return f, nil
}

// buildReportExcel writes text with SetCellValue, which stores a string cell: a name such as "=1+1"
// is never read as a formula.
func buildReportExcel(atts []models.Attendance) (*excelize.File, error) {
	f := excelize.NewFile()
	const sheet = "Laporan Absensi"
	if err := f.SetSheetName(f.GetSheetName(0), sheet); err != nil {
		return nil, err
	}

	for col, c := range reportColumns {
		colName, _ := excelize.ColumnNumberToName(col + 1)
		f.SetCellValue(sheet, colName+"1", c.title)
		f.SetColWidth(sheet, colName, colName, c.excelWidth)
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
		lastCol, _ := excelize.ColumnNumberToName(len(reportColumns))
		f.SetCellStyle(sheet, "A1", lastCol+"1", headerStyle)
	}

	for i := range atts {
		row := reportRow(&atts[i])
		if err := f.SetSheetRow(sheet, fmt.Sprintf("A%d", i+2), &row); err != nil {
			return nil, err
		}
	}

	// One empty row, then the summary under the name column.
	bold, boldErr := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	for i, line := range reportSummary(atts) {
		cell := fmt.Sprintf("B%d", len(atts)+3+i)
		if err := f.SetSheetRow(sheet, cell, &[]interface{}{line.label, line.value}); err != nil {
			return nil, err
		}
		if boldErr == nil {
			f.SetCellStyle(sheet, cell, cell, bold)
		}
	}
	return f, nil
}

// AttendanceReportExportPDF builds a PDF of the attendance report (HR only).
func (s *Services) AttendanceReportExportPDF(ctx context.Context, req dtos.AttendanceReportRequest) ([]byte, error) {
	s.Logger.LogStart("AttendanceReportExportPDF", "Exporting attendance report to PDF")
	if err := lockExport(ctx); err != nil {
		s.Logger.LogEnd("AttendanceReportExportPDF", "Client left while waiting: %v", err)
		return nil, err
	}
	defer func() { <-exportSlot }()

	atts, err := s.exportAttendances(ctx, req)
	if err != nil {
		s.Logger.LogEndWithError("AttendanceReportExportPDF", "Failed to fetch report: %v", err)
		return nil, err
	}

	file, err := buildReportPDF(atts, s.reportFilters(req), time.Now())
	if err != nil {
		s.Logger.LogEndWithError("AttendanceReportExportPDF", "Failed to build PDF: %v", err)
		return nil, err
	}

	s.Logger.LogEnd("AttendanceReportExportPDF", "Exported %d rows", len(atts))
	return file, nil
}

// reportFilters describes the period and the filters in use, for the head of the PDF.
func (s *Services) reportFilters(req dtos.AttendanceReportRequest) []string {
	date := func(v *string) string {
		if v = validDateFilter(v); v == nil {
			return ""
		}
		t, _ := time.Parse("2006-01-02", *v)
		return t.Format("02/01/2006")
	}
	period := "Semua tanggal"
	switch from, to := date(req.DateFrom), date(req.DateTo); {
	case from != "" && to != "":
		period = from + " - " + to
	case from != "":
		period = "Sejak " + from
	case to != "":
		period = "Sampai " + to
	}

	lines := []string{"Periode: " + period}
	if req.UserID != nil {
		name := fmt.Sprintf("#%d", *req.UserID)
		if user, err := s.repo.User.FindByID(s.repo.Attendance.DB.Unscoped(), *req.UserID); err == nil {
			name = user.Name
		}
		lines = append(lines, "Karyawan: "+name)
	}
	if req.Department != "" {
		lines = append(lines, "Departemen: "+req.Department)
	}
	if req.Status != "" {
		lines = append(lines, "Status: "+label(statusLabels, req.Status))
	}
	return lines
}

//go:embed assets/logo.png
var reportLogo []byte

const (
	pdfMargin     = 10.0
	pdfBottom     = 14.0 // room for the page number
	pdfLineHeight = 4.0
)

// buildReportPDF lays out the report on A4 landscape, with the table header on every page.
func buildReportPDF(atts []models.Attendance, filters []string, printedAt time.Time) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A4", "")
	pdf.SetMargins(pdfMargin, pdfMargin, pdfMargin)
	pdf.SetAutoPageBreak(false, pdfBottom)
	const pageCount = "\x01\x01" // replaced by the number of pages; not text a name can contain
	pdf.AliasNbPages(pageCount)
	// shortcut: the built-in PDF fonts only have the Windows-1252 characters (other ones print as "."),
	// embed a Unicode font if names in other scripts must be readable.
	translate := pdf.UnicodeTranslatorFromDescriptor("")
	// Newlines and runs of spaces are collapsed: they could make one row higher than the page.
	text := func(v interface{}) string {
		return translate(norm.NFC.String(strings.Join(strings.Fields(fmt.Sprint(v)), " ")))
	}
	_, pageHeight := pdf.GetPageSize()

	// wrap splits each value into the lines of its column and returns the height of the row.
	wrap := func(values []interface{}) ([][][]byte, float64) {
		cells := make([][][]byte, len(values))
		lines := 1
		for i, v := range values {
			// SplitLines breaks on spaces and, for a single long word, between characters.
			cells[i] = pdf.SplitLines([]byte(text(v)), reportColumns[i].pdfWidth)
			lines = max(lines, len(cells[i]))
		}
		return cells, float64(lines)*pdfLineHeight + 1
	}

	// row draws one table row; long text wraps inside its column and makes the row higher.
	row := func(values []interface{}, header bool) {
		style, align := "", "L"
		if header {
			style, align = "B", "C"
		}
		pdf.SetFont("Helvetica", style, 8)
		cells, height := wrap(values)
		x, y := pdfMargin, pdf.GetY()
		for i, cell := range cells {
			w := reportColumns[i].pdfWidth
			mode := "D"
			if header {
				mode = "FD"
			}
			pdf.Rect(x, y, w, height, mode)
			for n, line := range cell {
				pdf.SetXY(x, y+0.5+float64(n)*pdfLineHeight)
				pdf.CellFormat(w, pdfLineHeight, string(line), "", 0, align, false, 0, "")
			}
			x += w
		}
		pdf.SetXY(pdfMargin, y+height)
	}

	titles := make([]interface{}, len(reportColumns))
	for i, c := range reportColumns {
		titles[i] = c.title
	}
	tableHeader := func() {
		pdf.SetFillColor(217, 226, 243)
		row(titles, true)
		pdf.SetFont("Helvetica", "", 8)
	}

	pdf.SetFooterFunc(func() {
		pdf.SetY(-10)
		pdf.SetFont("Helvetica", "", 8)
		pdf.CellFormat(0, 5, "Dicetak "+printedAt.Format("02/01/2006 15:04"), "", 0, "L", false, 0, "")
		pdf.SetX(pdfMargin)
		pdf.CellFormat(0, 5, fmt.Sprintf("Halaman %d dari %s", pdf.PageNo(), pageCount), "", 0, "R", false, 0, "")
	})

	pdf.AddPage()
	pdf.RegisterImageOptionsReader("logo", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(reportLogo))
	pdf.ImageOptions("logo", pdfMargin, pdfMargin, 14, 14, false, fpdf.ImageOptions{}, 0, "")
	pdf.SetXY(pdfMargin+17, pdfMargin)
	pdf.SetFont("Helvetica", "B", 16)
	pdf.CellFormat(0, 7, "HadirYuk", "", 2, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 11)
	pdf.CellFormat(0, 6, "Laporan Absensi", "", 2, "L", false, 0, "")
	pdf.SetXY(pdfMargin, pdfMargin+17)
	pdf.SetFont("Helvetica", "", 9)
	for _, line := range filters {
		pdf.MultiCell(0, 4.5, text(line), "", "L", false)
	}
	pdf.Ln(2)
	tableHeader()

	// breakIfNeeded starts a new page if the next block does not fit on this one.
	breakIfNeeded := func(height float64) bool {
		if pdf.GetY()+height <= pageHeight-pdfBottom {
			return false
		}
		pdf.AddPage()
		return true
	}
	for i := range atts {
		values := reportRow(&atts[i])
		if _, height := wrap(values); breakIfNeeded(height) {
			tableHeader()
		}
		row(values, false)
	}
	if len(atts) == 0 {
		pdf.CellFormat(0, 8, "Tidak ada data untuk filter ini", "", 1, "C", false, 0, "")
	}

	summary := reportSummary(atts)
	breakIfNeeded(float64(len(summary))*5 + 4)
	pdf.Ln(4)
	pdf.SetFont("Helvetica", "B", 9)
	for _, line := range summary {
		pdf.CellFormat(45, 5, line.label, "", 0, "L", false, 0, "")
		pdf.CellFormat(25, 5, fmt.Sprint(line.value), "", 1, "R", false, 0, "")
	}

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
