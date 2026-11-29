package main

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Zigelzi/go-tiimit/internal/file"
	"github.com/xuri/excelize/v2"
)

// Scenario numbers carry their milestone: 00 is
// spec/milestones/00-test-harness.md, 01 is
// spec/milestones/01-flexible-attendance-import.md, 05 is
// spec/milestones/05-import-summary.md.

// 00/S7: The front page shows a logged-out visitor no club data
func TestFrontPageShowsLoggedOutVisitorNoClubData(t *testing.T) {
	app := newTestApp(t)
	first := addPlayer(t, app, "Testi Pelaaja", 9001)
	addPlayer(t, app, "Keksitty Nimi", 9002)
	practiceID := addPractice(t, app, time.Date(2025, time.March, 12, 18, 0, 0, 0, time.UTC), first)
	client := newTestClient(t, app)

	rec := client.get("/")

	wantStatus(t, rec, http.StatusOK)
	wantBodyContains(t, rec, `href="/login"`)
	wantBodyLacks(t, rec,
		practiceLink(practiceID), // the practice
		"12 March",               // its date
		"active in the club",     // the player count
		`href="/practices/new"`,  // setting up a practice
		"Testi Pelaaja", "Keksitty Nimi",
	)
}

// reportFileName carries the practice date, which the import still reads
// from the file name.
const reportFileName = "testiseura-kuntofutis-2026-11-16.xlsx"

// reportRows returns the rows of an attendance report sheet: the title rows
// a real MyClub export has above the header, then the header, then players.
func reportRows(header []string, players ...[]string) [][]string {
	rows := [][]string{{"Testiseura Kuntofutis  (16.11.2026)"}, {"Kuntofutis"}, {}, header}
	return append(rows, players...)
}

// importReport builds an Excel file with one sheet holding rows and uploads
// it as the set-up page's form does.
func (c *testClient) importReport(sheetName string, rows [][]string) *httptest.ResponseRecorder {
	c.t.Helper()
	workbook := excelize.NewFile()
	defer workbook.Close()
	if err := workbook.SetSheetName("Sheet1", sheetName); err != nil {
		c.t.Fatalf("naming the report sheet failed: %v", err)
	}
	for i, row := range rows {
		cells := row
		if err := workbook.SetSheetRow(sheetName, fmt.Sprintf("A%d", i+1), &cells); err != nil {
			c.t.Fatalf("writing report row %d failed: %v", i+1, err)
		}
	}
	excelBytes, err := workbook.WriteToBuffer()
	if err != nil {
		c.t.Fatalf("writing the report failed: %v", err)
	}

	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("attendance-list", reportFileName)
	if err != nil {
		c.t.Fatalf("adding the report to the form failed: %v", err)
	}
	part.Write(excelBytes.Bytes())
	form.Close()

	req := httptest.NewRequest(http.MethodPost, "/practice", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("HX-Request", "true")
	return c.do(req)
}

// wantPracticeCreated fails the test unless rec replaces the page with a new
// practice and puts its address in the address bar, and returns that
// practice's path.
func wantPracticeCreated(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	wantStatus(t, rec, http.StatusOK)
	path := rec.Header().Get("HX-Push-Url")
	if path == "" || rec.Header().Get("HX-Retarget") != "body" {
		t.Fatalf("the import should open the new practice, but it did not.\n\nThe page showed:\n%s", visibleText(rec.Body.String()))
	}
	return path
}

// wantNoPractice fails the test when any practice exists.
func wantNoPractice(t *testing.T, app *webConfig, rec *httptest.ResponseRecorder) {
	t.Helper()
	if path := rec.Header().Get("HX-Push-Url"); path != "" {
		t.Errorf("the import should not open a practice, but it opened %s", path)
	}
	practices, err := app.queries.GetNewestPractices(context.Background(), 10)
	if err != nil {
		t.Fatalf("listing practices failed: %v", err)
	}
	if len(practices) != 0 {
		t.Errorf("no practice should exist, but %d do", len(practices))
	}
}

// 01/S1: Organizer imports a report with reordered and extra columns
func TestOrganizerImportsReportWithReorderedAndExtraColumns(t *testing.T) {
	app := newTestApp(t)
	names := []string{"Testi Pelaaja", "Keksitty Nimi", "Kuvitteellinen Henkilö", "Esimerkki Ihminen"}
	for i, name := range names {
		addPlayer(t, app, name, int64(9001+i))
	}
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Osallistuu", "Jäsennumero", "Lempiväri", "Suku- ja etunimi"},
		[]string{"Osallistuu", "9001", "Sininen", "Testi Pelaaja"},
		[]string{"Osallistuu", "9002", "Punainen", "Keksitty Nimi"},
		[]string{"Osallistuu", "9003", "Vihreä", "Kuvitteellinen Henkilö"},
		[]string{"Osallistuu", "9004", "Keltainen", "Esimerkki Ihminen"},
	))

	practicePath := wantPracticeCreated(t, rec)
	wantBodyContains(t, bothTeams(t, client, practicePath), names...)
}

// bothTeams returns both teams' views of a practice in one reply, since the
// practice page shows one team at a time.
func bothTeams(t *testing.T, client *testClient, practicePath string) *httptest.ResponseRecorder {
	t.Helper()
	both := httptest.NewRecorder()
	for _, team := range []string{"1", "2"} {
		rec := client.get(practicePath + "/teams/" + team)
		wantStatus(t, rec, http.StatusOK)
		both.Body.Write(rec.Body.Bytes())
	}
	return both
}

// 01/S2: Organizer imports a report with a missing column
func TestOrganizerImportsReportWithMissingColumn(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Suku- ja etunimi", "Sukupuoli", "Osallistuu"},
		[]string{"Testi Pelaaja", "Mies", "Osallistuu"},
	))

	wantNoPractice(t, app, rec)
	wantBodyContains(t, rec,
		"missing the column Jäsennumero",
		"Jäsennumero, Suku- ja etunimi and Osallistuu",
	)
}

// 01/S3: Organizer imports a report exported in English
func TestOrganizerImportsReportExportedInEnglish(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	client := loggedInCoach(t, app)

	rec := client.importReport("Event", reportRows(
		[]string{"Member number", "Last and first name", "Gender", "Coming"},
		[]string{"9001", "Testi Pelaaja", "Male", "Coming"},
	))

	wantNoPractice(t, app, rec)
	wantBodyContains(t, rec,
		"in Finnish",
		"Jäsennumero, Suku- ja etunimi and Osallistuu",
	)
}

// 01/S4: Organizer imports a report with an unreadable attending player
func TestOrganizerImportsReportWithUnreadableAttendingPlayer(t *testing.T) {
	app := newTestApp(t)
	names := []string{"Testi Pelaaja", "Keksitty Nimi", "Kuvitteellinen Henkilö", "Esimerkki Ihminen"}
	for i, name := range names {
		addPlayer(t, app, name, int64(9001+i))
	}
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Sukupuoli", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Mies", "Osallistuu"},
		[]string{"9002", "Keksitty Nimi", "Nainen", "Osallistuu"},
		[]string{"9003", "Kuvitteellinen Henkilö", "Mies", "Osallistuu"},
		[]string{"", "Esimerkki Ihminen", "Mies", "Osallistuu"},
	))

	practicePath := wantPracticeCreated(t, rec)
	wantBodyContains(t, rec, "Esimerkki Ihminen", "No MyClub ID")
	teams := bothTeams(t, client, practicePath)
	wantBodyContains(t, teams, names[:3]...)
	wantBodyLacks(t, teams, names[3])
}

// 05/S1: Organizer imports a report where every attending player is in the roster
func TestOrganizerImportsReportWhereEveryAttendingPlayerIsInRoster(t *testing.T) {
	app := newTestApp(t)
	names := []string{"Testi Pelaaja", "Keksitty Nimi", "Kuvitteellinen Henkilö", "Esimerkki Ihminen"}
	for i, name := range names {
		addPlayer(t, app, name, int64(9001+i))
	}
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
		[]string{"9002", "Keksitty Nimi", "Osallistuu"},
		[]string{"9003", "Kuvitteellinen Henkilö", "Osallistuu"},
		[]string{"9004", "Esimerkki Ihminen", "Osallistuu"},
		[]string{"9005", "Poissa Oleva", "Ei osallistu"},
		[]string{"9006", "Vastaamaton Henkilö", ""},
	))

	practicePath := wantPracticeCreated(t, rec)
	wantBodyContains(t, rec, "4 players in", "All 4 players in the teams")
	wantBodyLacks(t, rec, "left out", "Poissa Oleva", "Vastaamaton Henkilö")
	wantBodyContains(t, bothTeams(t, client, practicePath), names...)
}

// 05/S3: Organizer imports a report with an unreadable MyClub ID
func TestOrganizerImportsReportWithUnreadableMyClubID(t *testing.T) {
	app := newTestApp(t)
	names := []string{"Testi Pelaaja", "Keksitty Nimi", "Kuvitteellinen Henkilö", "Esimerkki Ihminen"}
	for i, name := range names {
		addPlayer(t, app, name, int64(9001+i))
	}
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
		[]string{"9002", "Keksitty Nimi", "Osallistuu"},
		[]string{"9003", "Kuvitteellinen Henkilö", "Osallistuu"},
		[]string{"abc", "Esimerkki Ihminen", "Osallistuu"},
	))

	practicePath := wantPracticeCreated(t, rec)
	wantBodyContains(t, rec,
		"3/4 attending players in the teams",
		"1 player left out",
		"Esimerkki Ihminen",
		"is not a number.",
		"Row 8 in the file",
		"Add missing players in Players before the next practice.",
	)
	teams := bothTeams(t, client, practicePath)
	wantBodyContains(t, teams, names[:3]...)
	wantBodyLacks(t, teams, names[3])
}

// 05/S8: Organizer reloads or reopens the practice
func TestOrganizerReloadsOrReopensPractice(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
		[]string{"", "Esimerkki Ihminen", "Osallistuu"},
	))
	practicePath := wantPracticeCreated(t, rec)
	wantBodyContains(t, rec, "1 player left out")

	// A reload of the pushed address and a later visit are the same request.
	page := client.get(practicePath)
	wantStatus(t, page, http.StatusOK)
	wantBodyContains(t, page, "1 players in")
	wantBodyLacks(t, page, "in the teams", "left out", "Esimerkki Ihminen")
}

// TestImportSummaryView checks the count and the left-out list the organizer
// sees after an import.
func TestImportSummaryView(t *testing.T) {
	invalidID := file.SkippedRow{Row: 9, MyClubID: "abc", Name: "Testi Pelaaja", Reason: file.SkipInvalidMemberNumber}
	missingID := file.SkippedRow{Row: 7, Name: "Keksitty Nimi", Reason: file.SkipMissingMemberNumber}
	unknownAnswer := file.SkippedRow{Row: 6, MyClubID: "9005", Name: "Esimerkki Ihminen", Reason: file.SkipUnknownAttendance}
	noName := file.SkippedRow{Row: 5, Reason: file.SkipMissingMemberNumber}

	tests := []struct {
		name        string
		placed      int
		readable    int
		skipped     []file.SkippedRow
		notInRoster []file.PlayerRow
		wantCount   string
		wantLeftOut string
		wantWhere   []string
		wantIDs     []string
		wantLabels  []string
	}{
		{name: "everyone in", placed: 4, readable: 4, wantCount: "All 4 players in the teams"},
		{name: "one unreadable ID", placed: 3, readable: 3, skipped: []file.SkippedRow{invalidID},
			wantCount: "3/4 attending players in the teams", wantLeftOut: "1 player left out",
			wantWhere: []string{"Row 9 in the file"}, wantLabels: []string{"Testi Pelaaja"}},
		{name: "two left out", placed: 2, readable: 2, skipped: []file.SkippedRow{invalidID, missingID},
			wantCount: "2/4 attending players in the teams", wantLeftOut: "2 players left out",
			wantWhere: []string{"Row 9 in the file", "Row 7 in the file"}},
		{name: "unrecognised answer is listed but not counted", placed: 4, readable: 4, skipped: []file.SkippedRow{unknownAnswer},
			wantCount: "All 4 players in the teams", wantLeftOut: "1 player left out",
			wantWhere: []string{""}, wantIDs: []string{"9005"}},
		{name: "a row without a name is labelled by its row", placed: 1, readable: 1, skipped: []file.SkippedRow{noName},
			wantCount: "1/2 attending players in the teams", wantLeftOut: "1 player left out",
			wantLabels: []string{"Row 5"}},
		{name: "a single attending player in the teams", placed: 1, readable: 1, wantCount: "1 player in the teams"},
		{name: "every attending row unreadable", placed: 0, readable: 0, skipped: []file.SkippedRow{invalidID, missingID},
			wantCount: "0/2 attending players in the teams", wantLeftOut: "2 players left out",
			wantWhere: []string{"Row 9 in the file", "Row 7 in the file"}},
		{name: "no attending rows, only an unrecognised answer", placed: 0, readable: 0, skipped: []file.SkippedRow{unknownAnswer},
			wantCount: "All 0 players in the teams", wantLeftOut: "1 player left out",
			wantWhere: []string{""}, wantIDs: []string{"9005"}},
		{name: "not in the roster is counted and listed after unreadable rows", placed: 2, readable: 3,
			skipped:     []file.SkippedRow{invalidID},
			notInRoster: []file.PlayerRow{{MyclubID: 9004, Name: "Kuvitteellinen Henkilö"}},
			wantCount:   "2/4 attending players in the teams", wantLeftOut: "2 players left out",
			wantWhere: []string{"Row 9 in the file", ""}, wantIDs: []string{"", "9004"}, wantLabels: []string{"Testi Pelaaja", "Kuvitteellinen Henkilö"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := importSummaryView(tt.placed, tt.readable, tt.skipped, tt.notInRoster)
			if got.CountLine() != tt.wantCount {
				t.Errorf("count line is %q, want %q", got.CountLine(), tt.wantCount)
			}
			if got.LeftOutLine() != tt.wantLeftOut {
				t.Errorf("left-out line is %q, want %q", got.LeftOutLine(), tt.wantLeftOut)
			}
			if want := len(tt.skipped) + len(tt.notInRoster); len(got.LeftOut) != want {
				t.Fatalf("%d players listed, want %d", len(got.LeftOut), want)
			}
			for i, where := range tt.wantWhere {
				if got.LeftOut[i].Where != where {
					t.Errorf("player %d is found at %q, want %q", i, got.LeftOut[i].Where, where)
				}
			}
			for i, id := range tt.wantIDs {
				if got.LeftOut[i].MyClubID != id {
					t.Errorf("player %d shows MyClub ID %q, want %q", i, got.LeftOut[i].MyClubID, id)
				}
			}
			for i, label := range tt.wantLabels {
				if got.LeftOut[i].Label != label {
					t.Errorf("player %d is labelled %q, want %q", i, got.LeftOut[i].Label, label)
				}
			}
		})
	}
}

// 05/S2: Organizer imports a report with an attending player who isn't in the roster
func TestOrganizerImportsReportWithAttendingPlayerNotInRoster(t *testing.T) {
	app := newTestApp(t)
	names := []string{"Testi Pelaaja", "Keksitty Nimi", "Kuvitteellinen Henkilö"}
	for i, name := range names {
		addPlayer(t, app, name, int64(9001+i))
	}
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
		[]string{"9002", "Keksitty Nimi", "Osallistuu"},
		[]string{"9003", "Kuvitteellinen Henkilö", "Osallistuu"},
		[]string{"9004", "Esimerkki Ihminen", "Osallistuu"},
	))

	practicePath := wantPracticeCreated(t, rec)
	wantBodyContains(t, rec,
		"3/4 attending players in the teams",
		"1 player left out",
		"Esimerkki Ihminen",
		"Not in your roster.",
		"#9004",
	)
	wantBodyContains(t, bothTeams(t, client, practicePath), names...)
}

// 05/S4: Organizer imports a report where no attending player is in the roster
func TestOrganizerImportsReportWhereNoAttendingPlayerIsInRoster(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	addPlayer(t, app, "Keksitty Nimi", 9002)
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9101", "Esimerkki Ihminen", "Osallistuu"},
		[]string{"9102", "Kuvitteellinen Henkilö", "Osallistuu"},
	))

	wantStatus(t, rec, http.StatusOK)
	wantNoPractice(t, app, rec)
	wantBodyContains(t, rec,
		`name="attendance-list"`,
		"None of the attending players could be put in the teams.",
		"Esimerkki Ihminen",
		"Kuvitteellinen Henkilö",
		"Not in your roster.",
	)
}

// 05/S4, the other route: every attending row is unreadable
func TestOrganizerImportsReportWhereEveryAttendingRowIsUnreadable(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"", "Esimerkki Ihminen", "Osallistuu"},
		[]string{"abc", "Kuvitteellinen Henkilö", "Osallistuu"},
	))

	wantStatus(t, rec, http.StatusOK)
	wantNoPractice(t, app, rec)
	wantBodyContains(t, rec,
		`name="attendance-list"`,
		"None of the attending players could be put in the teams.",
		"Esimerkki Ihminen",
		"No MyClub ID",
		"Kuvitteellinen Henkilö",
		"is not a number.",
	)
}

// 05/S5: Organizer imports a report that lists the same player twice
func TestOrganizerImportsReportListingSamePlayerTwice(t *testing.T) {
	app := newTestApp(t)
	names := []string{"Testi Pelaaja", "Keksitty Nimi", "Kuvitteellinen Henkilö", "Esimerkki Ihminen"}
	for i, name := range names {
		addPlayer(t, app, name, int64(9001+i))
	}
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
		[]string{"9002", "Keksitty Nimi", "Osallistuu"},
		[]string{"9002", "Keksitty Nimi", "Osallistuu"},
		[]string{"9003", "Kuvitteellinen Henkilö", "Osallistuu"},
		[]string{"9004", "Esimerkki Ihminen", "Osallistuu"},
	))

	practicePath := wantPracticeCreated(t, rec)
	wantBodyContains(t, rec, "4 players in", "All 4 players in the teams")
	wantBodyLacks(t, rec, "left out")
	wantBodyContains(t, bothTeams(t, client, practicePath), names...)
}

// 05/S6: Organizer imports a report for a date that already has a practice
func TestOrganizerImportsReportForDateThatAlreadyHasPractice(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	existingID := addPractice(t, app, time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC))
	client := loggedInCoach(t, app)

	// The unreadable row proves the date is checked before the report is read.
	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
		[]string{"abc", "Esimerkki Ihminen", "Osallistuu"},
	))

	wantStatus(t, rec, http.StatusOK)
	if path := rec.Header().Get("HX-Push-Url"); path != "" {
		t.Errorf("the import should not open a new practice, but it opened %s", path)
	}
	practices, err := app.queries.GetNewestPractices(context.Background(), 10)
	if err != nil || len(practices) != 1 {
		t.Fatalf("only the existing practice should exist, got %d (error: %v)", len(practices), err)
	}
	wantBodyContains(t, rec,
		`name="attendance-list"`,
		"A practice for this date already exists.",
		"Open practice",
		practiceLink(existingID),
	)
	wantBodyLacks(t, rec, "left out", "Esimerkki Ihminen")
}

// A practice on another date doesn't stop a new one being set up.
func TestOrganizerImportsReportNextToPracticeOnAnotherDate(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	addPractice(t, app, time.Date(2026, 11, 15, 0, 0, 0, 0, time.UTC))
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
	))

	wantPracticeCreated(t, rec)
}

// 05/S5, with a player who isn't in the roster listed twice.
func TestOrganizerImportsReportListingPlayerNotInRosterTwice(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
		[]string{"9004", "Esimerkki Ihminen", "Osallistuu"},
		[]string{"9004", "Esimerkki Ihminen", "Osallistuu"},
	))

	wantPracticeCreated(t, rec)
	wantBodyContains(t, rec, "1/2 attending players in the teams", "1 player left out")
}

// A report where nobody is attending gets the plain message, even when a row
// has an answer Tiimit doesn't recognise.
func TestOrganizerImportsReportWithNobodyAttendingAndAnUnknownAnswer(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Ei osallistu"},
		[]string{"9002", "Esimerkki Ihminen", "Ehkä"},
	))

	wantNoPractice(t, app, rec)
	wantBodyContains(t, rec, "The report has no attending players Tiimit can read.")
	wantBodyLacks(t, rec, "None of the attending players could be put in the teams.")
}
