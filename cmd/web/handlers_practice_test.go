package main

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Zigelzi/go-tiimit/internal/file"
	"github.com/xuri/excelize/v2"
)

// Scenario numbers carry their milestone: 00 is
// spec/milestones/00-test-harness.md, 01 is
// spec/milestones/01-flexible-attendance-import.md, 05 is
// spec/milestones/05-import-summary.md, 06 is
// spec/milestones/06-setup-from-home.md.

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
		`name="attendance-list"`, // setting up a practice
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
// it as Home's file field does.
func (c *testClient) importReport(sheetName string, rows [][]string) *httptest.ResponseRecorder {
	c.t.Helper()
	return c.do(c.reportRequest(sheetName, rows))
}

// reportRequest returns the upload importReport sends, for a test that adds
// headers to it.
func (c *testClient) reportRequest(sheetName string, rows [][]string) *http.Request {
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
	return c.uploadRequest(reportFileName, excelBytes.Bytes())
}

// reportBytes returns an Excel file with one sheet holding rows.
func reportBytes(t *testing.T, rows [][]string) []byte {
	t.Helper()
	workbook := excelize.NewFile()
	defer workbook.Close()
	for i, row := range rows {
		cells := row
		if err := workbook.SetSheetRow("Sheet1", fmt.Sprintf("A%d", i+1), &cells); err != nil {
			t.Fatalf("writing report row %d failed: %v", i+1, err)
		}
	}
	excelBytes, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatalf("writing the report failed: %v", err)
	}
	return excelBytes.Bytes()
}

// uploadRequest returns the upload of a file called fileName holding
// content, as Home's file field sends it.
func (c *testClient) uploadRequest(fileName string, content []byte) *http.Request {
	c.t.Helper()
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("attendance-list", fileName)
	if err != nil {
		c.t.Fatalf("adding the file to the form failed: %v", err)
	}
	part.Write(content)
	form.Close()

	req := httptest.NewRequest(http.MethodPost, "/practice", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	req.Header.Set("HX-Request", "true")
	return req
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
	practices, err := app.queries.GetNewestPractices(context.Background(), 10)
	if err != nil {
		t.Fatalf("listing practices failed: %v", err)
	}
	if len(practices) != 0 {
		t.Errorf("no practice should exist, but %d do", len(practices))
	}
}

// wantRefused fails the test unless rec replaces the page with "This file
// can't be used" for the uploaded file, at its own address, kept out of
// htmx's page history.
func wantRefused(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	wantRefusedFile(t, rec, reportFileName)
}

// wantRefusedFile is wantRefused for a file called fileName. An empty
// fileName skips that check, for an upload too big to read the name from.
func wantRefusedFile(t *testing.T, rec *httptest.ResponseRecorder, fileName string) {
	t.Helper()
	wantStatus(t, rec, http.StatusOK)
	if got := rec.Header().Get("HX-Push-Url"); got != "/practices/import" || rec.Header().Get("HX-Retarget") != "body" {
		t.Errorf("the import should open the page saying the file can't be used, but the address became %q.\n\nThe page showed:\n%s", got, visibleText(rec.Body.String()))
	}
	wantBodyContains(t, rec, "This file can't be used", "No teams were made.", `hx-history="false"`)
	if fileName != "" {
		wantBodyContains(t, rec, fileName)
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
	wantRefused(t, rec)
	wantBodyContains(t, rec,
		"The file has no Jäsennumero column.",
		"Select these columns in MyClub's export dialog and export again.",
		"Choose another file",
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
	wantRefused(t, rec)
	wantBodyContains(t, rec,
		"Tiumo found none of the columns it needs.",
		"Export the report from MyClub in Finnish.",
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

	wantNoPractice(t, app, rec)
	wantRefused(t, rec)
	wantBodyContains(t, rec,
		`name="attendance-list"`,
		"None of the attending players could be put in the teams.",
		"Esimerkki Ihminen",
		"Kuvitteellinen Henkilö",
		"Not in your roster.",
		"Add missing players in Players before the next practice.",
		`href="/players"`,
		"2 rows",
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

	wantNoPractice(t, app, rec)
	wantRefused(t, rec)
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

	// The unreadable row proves the date is checked before any row is listed.
	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
		[]string{"abc", "Esimerkki Ihminen", "Osallistuu"},
	))

	wantRefused(t, rec)
	practices, err := app.queries.GetNewestPractices(context.Background(), 10)
	if err != nil || len(practices) != 1 {
		t.Fatalf("only the existing practice should exist, got %d (error: %v)", len(practices), err)
	}
	wantBodyContains(t, rec,
		"A practice for this date already exists.",
		"Open practice",
		practiceLink(existingID),
		"2 rows",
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
	wantRefused(t, rec)
	wantBodyContains(t, rec, "The report has no attending players.", "Check that you exported the right practice.")
	wantBodyLacks(t, rec, "None of the attending players could be put in the teams.")
}

// 06/S1: Organizer picks an attendance file on Home
func TestOrganizerPicksAttendanceFileOnHome(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	home := client.get("/")

	wantStatus(t, home, http.StatusOK)
	wantBodyContains(t, home,
		"Upload attendance",
		"Set up teams",
		"Pick the MyClub file and the teams are made right away.",
		`name="attendance-list"`,
		`accept=".xlsx"`,
		`hx-post="/practice"`,
		`hx-trigger="change"`,
		"Uploading...",
		"No upcoming practice",
		// An upload refused before it reaches Tiumo (nginx's limit, a dropped
		// connection) shows the red banner instead of nothing.
		`hx-on::response-error=`,
		`hx-on::send-error=`,
		"/static/upload.js",
		// Home isn't saved in htmx's history: Back after an upload loads it
		// again, with the new practice, instead of the copy from before.
		`hx-history="false"`,
	)
	// The "No upcoming practice" card is plain text: the field above is the
	// only way to upload.
	wantBodyLacks(t, home, `href="/practices/new"`)
	if got := strings.Count(home.Body.String(), `name="attendance-list"`); got != 1 {
		t.Errorf("Home should have one file field, but has %d", got)
	}

	// The upload answering with the practice is 05/S1's test.
}

// 06/S1: the set-up page's old address leads to Home
func TestSetUpPageAddressLeadsHome(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	rec := client.get("/practices/new")

	wantStatus(t, rec, http.StatusSeeOther)
	if got := rec.Header().Get("Location"); got != "/" {
		t.Errorf("the old set-up page should lead to Home, but leads to %q", got)
	}
}

// 06/S8: Organizer chooses another file after a file couldn't be used
func TestOrganizerChoosesAnotherFileAfterRefusal(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	client := loggedInCoach(t, app)

	refused := client.importReport("Tapahtuma", reportRows(
		[]string{"Suku- ja etunimi", "Osallistuu"},
		[]string{"Testi Pelaaja", "Osallistuu"},
	))
	wantRefused(t, refused)
	wantBodyContains(t, refused, "Choose another file", `name="attendance-list"`, `hx-post="/practice"`)

	req := client.reportRequest("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
	))
	req.Header.Set("HX-Current-URL", "http://localhost:8080/practices/import")
	rec := client.do(req)

	wantStatus(t, rec, http.StatusOK)
	// The refusal page's history entry is replaced, so going back from the
	// practice leads to Home.
	if got := rec.Header().Get("HX-Replace-Url"); !strings.HasPrefix(got, "/practices/") || got == "/practices/import" {
		t.Errorf("the practice should replace the refusal page in the history, but HX-Replace-Url is %q", got)
	}
	if got := rec.Header().Get("HX-Push-Url"); got != "" {
		t.Errorf("the practice should not add a history entry, but HX-Push-Url is %q", got)
	}
	wantBodyContains(t, rec, "1 player in the teams")
}

// 06/S9: Organizer reloads the page saying a file couldn't be used
func TestOrganizerReloadsRefusalPage(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	client := loggedInCoach(t, app)

	refused := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9101", "Esimerkki Ihminen", "Osallistuu"},
	))
	wantRefused(t, refused)
	wantBodyContains(t, refused, "Esimerkki Ihminen")

	reload := client.get("/practices/import")
	restore := httptest.NewRequest(http.MethodGet, "/practices/import", nil)
	restore.Header.Set("HX-Request", "true")
	restore.Header.Set("HX-History-Restore-Request", "true")
	restored := client.do(restore)

	for _, rec := range []*httptest.ResponseRecorder{reload, restored} {
		wantStatus(t, rec, http.StatusSeeOther)
		if got := rec.Header().Get("Location"); got != "/" {
			t.Errorf("reloading the refusal page should lead to Home, but leads to %q", got)
		}
		wantBodyLacks(t, rec, "Esimerkki Ihminen")
	}
	wantBodyLacks(t, client.get("/"), "Esimerkki Ihminen")
}

// 06/S3: Organizer picks a report without a required column
func TestOrganizerPicksReportWithoutRequiredColumn(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Suku- ja etunimi", "Osallistuu", "Sähköposti"},
		[]string{"Testi Pelaaja", "Osallistuu", "testi@example.com"},
		[]string{"Keksitty Nimi", "Osallistuu", "keksitty@example.com"},
		[]string{"Esimerkki Ihminen", "Ei osallistu", "esimerkki@example.com"},
		[]string{"Kuvitteellinen Henkilö", "Ei vastausta", "kuvitteellinen@example.com"},
		[]string{"Mallikas Matti", "Osallistuu", "matti@example.com"},
	))

	wantNoPractice(t, app, rec)
	wantRefused(t, rec)
	wantBodyContains(t, rec,
		"The file has no Jäsennumero column.",
		"5 rows",
		"Columns in this file",
		"Suku- ja etunimi", "Osallistuu", "Sähköposti",
		"Missing",
		"Select these columns in MyClub's export dialog and export again.",
	)
	wantBodyLacks(t, rec, "Testi Pelaaja", "testi@example.com")
}

// 06/S4: Organizer picks a report without two required columns
func TestOrganizerPicksReportWithoutTwoRequiredColumns(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Suku- ja etunimi", "Sukupuoli"},
		[]string{"Testi Pelaaja", "Mies"},
	))

	wantNoPractice(t, app, rec)
	wantRefused(t, rec)
	wantBodyContains(t, rec,
		"The file has no Jäsennumero and Osallistuu columns.",
		"Select these columns in MyClub's export dialog and export again.",
	)
}

// 06/S5: Organizer picks a report exported in English
func TestOrganizerPicksReportExportedInEnglish(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	// "Osallistuu" is also the answer of a player who is coming, so a player
	// row could be taken for the header and its cells listed as columns.
	rec := client.importReport("Event", reportRows(
		[]string{"Member number", "Last and first name", "Attendance"},
		[]string{"9101", "Esimerkki Ihminen", "Osallistuu"},
		[]string{"9102", "Kuvitteellinen Henkilö", "Osallistuu"},
	))

	wantNoPractice(t, app, rec)
	wantRefused(t, rec)
	wantBodyContains(t, rec,
		"Tiumo found none of the columns it needs.",
		"Export the report from MyClub in Finnish.",
		"Missing",
		"Jäsennumero",
	)
	wantBodyLacks(t, rec,
		"Esimerkki Ihminen", "Kuvitteellinen Henkilö", "9101",
		" rows", "1 row",
		"Columns in this file",
		"Member number", "Last and first name",
	)
}

// 06/S6: Organizer picks a file that isn't an Excel file
func TestOrganizerPicksFileThatIsNotExcel(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	rec := client.do(client.uploadRequest("osallistujat-2026-11-30.pdf", []byte("%PDF-1.4 not a spreadsheet")))

	wantNoPractice(t, app, rec)
	wantRefusedFile(t, rec, "osallistujat-2026-11-30.pdf")
	wantBodyContains(t, rec,
		"The file isn't an .xlsx file.",
		"Export the practice's participants from MyClub as .xlsx.",
		"Choose another file",
	)
	wantBodyLacks(t, rec, "Columns in this file", "Missing", " rows")

	// A file name without a date adds nothing: the file has to be replaced anyway.
	noDate := client.do(client.uploadRequest("kuva.jpg", []byte("not a spreadsheet")))
	wantRefusedFile(t, noDate, "kuva.jpg")
	wantBodyContains(t, noDate, "The file isn't an .xlsx file.")
	wantBodyLacks(t, noDate, "The file name has no date")
}

// 06/S6: a file too big to be a MyClub report
func TestOrganizerPicksFileTooBigToBeReport(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	rec := client.do(client.uploadRequest("video-2026-11-30.mp4", bytes.Repeat([]byte("x"), 1<<20+1)))

	wantNoPractice(t, app, rec)
	wantRefusedFile(t, rec, "")
	wantBodyContains(t, rec,
		"The file is too big to be a MyClub report.",
		"Export the practice's participants from MyClub as .xlsx.",
	)
}

// 06/S7: Organizer picks a report whose file name has no date
func TestOrganizerPicksReportWhoseFileNameHasNoDate(t *testing.T) {
	app := newTestApp(t)
	addPlayer(t, app, "Testi Pelaaja", 9001)
	client := loggedInCoach(t, app)

	rec := client.do(client.uploadRequest("osallistujat.xlsx", reportBytes(t, reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", "Testi Pelaaja", "Osallistuu"},
	))))

	wantNoPractice(t, app, rec)
	wantRefusedFile(t, rec, "osallistujat.xlsx")
	wantBodyContains(t, rec,
		"The file name has no date, so Tiumo can't tell which practice it is for.",
		"Pick the file with the name MyClub gave it.",
		"Choose another file",
	)
}

// 06/S7, with a column missing as well: both reasons on one page (R1)
func TestOrganizerPicksReportWithNoDateAndMissingColumn(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	rec := client.do(client.uploadRequest("osallistujat.xlsx", reportBytes(t, reportRows(
		[]string{"Suku- ja etunimi", "Osallistuu"},
		[]string{"Testi Pelaaja", "Osallistuu"},
	))))

	wantNoPractice(t, app, rec)
	wantRefusedFile(t, rec, "osallistujat.xlsx")
	wantBodyContains(t, rec,
		"The file has no Jäsennumero column.",
		"Select these columns in MyClub's export dialog and export again.",
		"The file name has no date, so Tiumo can't tell which practice it is for.",
		"Pick the file with the name MyClub gave it.",
	)
	page := html.UnescapeString(rec.Body.String())
	if strings.Index(page, "The file has no Jäsennumero column.") > strings.Index(page, "The file name has no date") {
		t.Errorf("the column reason should come before the date reason")
	}
}

// 06/S2: Organizer opens the column help on Home
func TestOrganizerOpensColumnHelpOnHome(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	home := client.get("/")

	wantStatus(t, home, http.StatusOK)
	wantBodyContains(t, home,
		"What should the file include?",
		`data-sheet-open="attendance-help"`,
		`<dialog id="attendance-help"`,
		`/static/sheet.js`,
		"The attendance file",
		"The practice event's participant export from MyClub, as",
		"Jäsennumero", "Matches each row to a player in your roster. Must be a number.",
		"Suku- ja etunimi", "Names the rows that get left out.",
		"Osallistuu", "Who's coming.",
		"Select these three columns in the export dialog:",
		"Column order and any extra columns don't matter.",
		`aria-label="Close"`,
	)
}
