package file

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// The headers of the columns the import needs in a Finnish MyClub attendance
// report. They match the labels the organizer ticks in MyClub's export
// dialog, so error messages can name them as they are.
const (
	ColumnMyClubID   = "Jäsennumero"
	ColumnName       = "Suku- ja etunimi"
	ColumnAttendance = "Osallistuu"
)

// RequiredColumns returns the headers the import needs, in the order
// messages list them.
func RequiredColumns() []string {
	return []string{ColumnMyClubID, ColumnName, ColumnAttendance}
}

// ErrNoPlayers is returned when a report has no attending player that can be
// read, such as when nobody is attending or every attending row was skipped.
var ErrNoPlayers = errors.New("the report has no readable player rows")

// ErrNotExcel is returned when a file can't be opened as an Excel workbook.
var ErrNotExcel = errors.New("the file is not an Excel workbook")

// Report is what an attendance report holds: its readable rows, the rows
// skipped as unreadable, whether a header row was recognised, and how many
// non-empty rows are below it.
type Report struct {
	Rows        []AttendancePlayerRow
	Skipped     []SkippedRow
	HeaderFound bool
	RowCount    int
}

// SkipReason says why a player row was skipped.
type SkipReason int

const (
	SkipUnknownAttendance SkipReason = iota
	SkipMissingMemberNumber
	SkipInvalidMemberNumber
)

// String returns the reason as a short phrase for logs.
func (r SkipReason) String() string {
	switch r {
	case SkipMissingMemberNumber:
		return "missing MyClub ID"
	case SkipInvalidMemberNumber:
		return "MyClub ID is not a number"
	default:
		return "unknown attendance answer"
	}
}

// SkippedRow is a player row the import left out because it could belong to
// an attending player but can't be read. Row is the row number a spreadsheet
// shows, starting from 1. MyClubID holds the cell as it was in the report.
type SkippedRow struct {
	Row      int
	MyClubID string
	Name     string
	Reason   SkipReason
}

// Attending reports whether the row says the person is coming. A row skipped
// for an unrecognised attendance answer can't say, so it reports false.
func (r SkippedRow) Attending() bool {
	return r.Reason != SkipUnknownAttendance
}

// MissingColumnsError is returned when a report lacks required columns.
// Columns lists them in the order of RequiredColumns. Found lists the header
// row's non-empty cells in order, and is empty when no row was recognised as
// the header.
type MissingColumnsError struct {
	Columns []string
	Found   []string
}

// Error names only the missing columns, since the error is logged and the
// file's other cells may hold personal data.
func (e *MissingColumnsError) Error() string {
	return fmt.Sprintf("the report is missing the columns %s", strings.Join(e.Columns, ", "))
}

// ImportAttendanceReport reads an attendance report from an Excel file, or
// returns ErrNotExcel when the file can't be opened as one. An .xlsx file is
// a zip, so the unzipped size is limited too: a small file could otherwise
// unzip into gigabytes. A MyClub report unzips to well under a megabyte.
func ImportAttendanceReport(reader io.Reader) (Report, error) {
	excelFile, err := excelize.OpenReader(reader, excelize.Options{
		UnzipSizeLimit:    20 << 20,
		UnzipXMLSizeLimit: 10 << 20,
	})
	if err != nil {
		return Report{}, fmt.Errorf("%w: %w", ErrNotExcel, err)
	}
	defer excelFile.Close()
	return importAttendanceWorkbook(excelFile)
}

// importAttendanceWorkbook reads the report from the first sheet of file,
// whatever its name, since a MyClub export has only one sheet.
func importAttendanceWorkbook(file *excelize.File) (Report, error) {
	sheets := file.GetSheetList()
	if len(sheets) == 0 {
		return Report{}, &MissingColumnsError{Columns: RequiredColumns()}
	}
	rows, err := file.GetRows(sheets[0])
	if err != nil {
		return Report{}, fmt.Errorf("unable to read rows to import attendees from a file: %w", err)
	}
	return parseAttendanceSheet(rows)
}

// columnPositions holds where each required column is in a row.
type columnPositions struct {
	myClubID, name, attendance int
}

// parseAttendanceSheet finds the header row, locates the required columns in
// it by name, and parses every row below it as a player. A row that could
// belong to an attending player but can't be read is skipped and returned
// with the reason; the other rows are read. The header and the row count are
// returned with the errors too, since they describe the file.
func parseAttendanceSheet(rows [][]string) (Report, error) {
	headerIndex := findHeaderRow(rows)
	if headerIndex == -1 {
		return Report{}, &MissingColumnsError{Columns: RequiredColumns()}
	}
	playerRows := rows[headerIndex+1:]
	report := Report{HeaderFound: true, RowCount: countNonEmptyRows(playerRows)}
	columns, err := findColumns(rows[headerIndex])
	var missingErr *MissingColumnsError
	if errors.As(err, &missingErr) {
		missingErr.Found = nonEmptyCells(rows[headerIndex])
	}
	if err != nil {
		return report, err
	}
	if len(playerRows) == 0 {
		return report, ErrNoPlayers
	}

	attendancePlayerRows := []AttendancePlayerRow{}
	skippedRows := []SkippedRow{}
	for i, row := range playerRows {
		myClubID := cell(row, columns.myClubID)
		name := cell(row, columns.name)
		answer := cell(row, columns.attendance)
		skip := func(reason SkipReason) {
			// Rows are numbered as a spreadsheet shows them, starting from 1.
			skippedRows = append(skippedRows, SkippedRow{Row: headerIndex + i + 2, MyClubID: myClubID, Name: name, Reason: reason})
		}

		// An empty answer means the player isn't attending. Only attending
		// players are distributed, so the row is left out without a report.
		if answer == "" {
			continue
		}
		status := determineStatus(answer)
		if status == AttendanceInvalid {
			skip(SkipUnknownAttendance)
			continue
		}
		id, err := strconv.Atoi(myClubID)
		if err != nil {
			if status == AttendanceIn {
				if myClubID == "" {
					skip(SkipMissingMemberNumber)
				} else {
					skip(SkipInvalidMemberNumber)
				}
			}
			continue
		}
		attendancePlayerRows = append(attendancePlayerRows, AttendancePlayerRow{
			PlayerRow:  PlayerRow{MyclubID: id, Name: name},
			Attendance: status,
		})
	}
	if !slices.ContainsFunc(attendancePlayerRows, func(row AttendancePlayerRow) bool { return row.Attendance == AttendanceIn }) {
		report.Skipped = skippedRows
		return report, ErrNoPlayers
	}
	report.Rows, report.Skipped = attendancePlayerRows, skippedRows
	return report, nil
}

// findHeaderRow returns the index of the first row holding the MyClub ID or
// the name header, or -1 if there is none. Either one is enough, so a report
// missing a column still has a header row and the missing column can be
// named. The attendance header doesn't count: "Osallistuu" is also the
// answer of a player who is coming, and their row must not be taken for the
// header.
func findHeaderRow(rows [][]string) int {
	for i, row := range rows {
		for _, value := range row {
			value = strings.TrimSpace(value)
			if value == ColumnMyClubID || value == ColumnName {
				return i
			}
		}
	}
	return -1
}

// nonEmptyCells returns row's trimmed cells that aren't empty, in order.
func nonEmptyCells(row []string) []string {
	cells := []string{}
	for _, value := range row {
		if value = strings.TrimSpace(value); value != "" {
			cells = append(cells, value)
		}
	}
	return cells
}

// countNonEmptyRows returns how many of rows have at least one non-empty cell.
func countNonEmptyRows(rows [][]string) int {
	count := 0
	for _, row := range rows {
		if len(nonEmptyCells(row)) > 0 {
			count++
		}
	}
	return count
}

// findColumns returns where each required column is in header, or a
// MissingColumnsError naming those it lacks.
func findColumns(header []string) (columnPositions, error) {
	positions := map[string]int{}
	for i, value := range header {
		value = strings.TrimSpace(value)
		if _, seen := positions[value]; !seen {
			positions[value] = i
		}
	}

	var missing []string
	for _, column := range RequiredColumns() {
		if _, found := positions[column]; !found {
			missing = append(missing, column)
		}
	}
	if len(missing) > 0 {
		return columnPositions{}, &MissingColumnsError{Columns: missing}
	}
	return columnPositions{
		myClubID:   positions[ColumnMyClubID],
		name:       positions[ColumnName],
		attendance: positions[ColumnAttendance],
	}, nil
}

// cell returns the trimmed value at index in row, or "" when the row is
// shorter. Excel readers drop empty cells from the end of a row, so a short
// row is normal and means the cells past its end are empty.
func cell(row []string, index int) string {
	if index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}
