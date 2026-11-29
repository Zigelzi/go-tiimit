package file

type AttendanceStatus int

const (
	AttendanceIn AttendanceStatus = iota
	AttendanceOut
	AttendanceUnknown
	AttendanceInvalid
)

var attendanceName = map[AttendanceStatus]string{
	AttendanceIn:      "in",
	AttendanceOut:     "out",
	AttendanceUnknown: "unknown",
	AttendanceInvalid: "invalid",
}

func determineStatus(status string) AttendanceStatus {
	var attendanceMap = map[string]AttendanceStatus{
		"Osallistuu":   AttendanceIn,
		"Ei osallistu": AttendanceOut,
		"Ei vastausta": AttendanceUnknown,
	}

	result, exists := attendanceMap[status]
	if !exists {
		return AttendanceInvalid
	}
	return result
}

func GetAttendanceRowsByStatus(rows []AttendancePlayerRow, desired AttendanceStatus) ([]AttendancePlayerRow, error) {
	filteredRows := []AttendancePlayerRow{}
	for _, row := range rows {
		if row.Attendance == desired {
			filteredRows = append(filteredRows, row)
		}
	}
	return filteredRows, nil
}

// RemoveDuplicates returns rows without the rows whose MyClub ID appeared in
// an earlier row, keeping the order. A player listed twice would otherwise be
// put in the practice twice.
func RemoveDuplicates(rows []AttendancePlayerRow) []AttendancePlayerRow {
	seen := map[int]bool{}
	unique := []AttendancePlayerRow{}
	for _, row := range rows {
		if seen[row.PlayerRow.MyclubID] {
			continue
		}
		seen[row.PlayerRow.MyclubID] = true
		unique = append(unique, row)
	}
	return unique
}
