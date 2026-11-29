package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Tests for the red banner at the top of the page (milestone 07). A failure
// here is a real one: the test drops the table the action needs, so the
// query fails the way it would on a broken database. Closing the whole
// database would not do, since the login check reads it too (07/R11).

// htmxSend sends a form with method the way the app's htmx requests do.
func (c *testClient) htmxSend(method, path string, form url.Values) *httptest.ResponseRecorder {
	c.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("HX-Request", "true")
	return c.do(req)
}

// dropTable removes table from the test database, so the next query on it
// fails.
func dropTable(t *testing.T, app *webConfig, table string) {
	t.Helper()
	if _, err := app.db.Exec("DROP TABLE " + table); err != nil {
		t.Fatalf("dropping %s failed: %v", table, err)
	}
}

// wantCount fails the test when text does not appear exactly want times in
// the response body.
func wantCount(t *testing.T, rec *httptest.ResponseRecorder, text string, want int) {
	t.Helper()
	if got := strings.Count(rec.Body.String(), text); got != want {
		t.Errorf("the reply should hold %q %d time(s), but holds it %d time(s).\n\nThe reply was:\n%s",
			text, want, got, rec.Body.String())
	}
}

const (
	bannerSlot   = `id="app-error"`
	bannerOOB    = `hx-swap-oob="true"`
	bannerAlert  = `role="alert"`
	bannerClose  = `aria-label="Close"`
	inactivePath = "/players/%d/inactivate"
)

// S1: Organizer sets a player inactive and it fails
func TestOrganizerSetsPlayerInactiveAndItFails(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)
	playerID := addPlayer(t, app, "Testinen Teppo", 9001)
	dropTable(t, app, "players")

	rec := client.htmxSend(http.MethodPut, fmt.Sprintf(inactivePath, playerID), url.Values{"inactive": {"true"}})

	wantStatus(t, rec, http.StatusOK)
	if got := rec.Header().Get("HX-Reswap"); got != "none" {
		t.Errorf("the list of players should be left as it is (HX-Reswap none), but HX-Reswap is %q", got)
	}
	wantBodyContains(t, rec, bannerSlot, bannerOOB, bannerAlert,
		"Player wasn't set inactive", "Try again in a moment.", bannerClose)
}

// S2: Organizer does something that works after a failure
func TestOrganizerDoesSomethingThatWorksAfterAFailure(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)
	playerID := addPlayer(t, app, "Testinen Teppo", 9001)

	rec := client.get(fmt.Sprintf("/players/%d/edit", playerID))

	wantStatus(t, rec, http.StatusOK)
	// The empty slot, sent out of band, takes the place of any banner shown.
	wantBodyContains(t, rec, bannerSlot, bannerOOB)
	wantBodyLacks(t, rec, bannerAlert)
}

// S3: Organizer's second action also fails
func TestOrganizersSecondActionAlsoFails(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)
	playerID := addPlayer(t, app, "Testinen Teppo", 9001)
	dropTable(t, app, "players")
	path := fmt.Sprintf(inactivePath, playerID)
	client.htmxSend(http.MethodPut, path, url.Values{"inactive": {"true"}})

	rec := client.htmxSend(http.MethodPut, path, url.Values{"inactive": {"false"}})

	// The out-of-band swap replaces the whole slot, so the browser holds one.
	wantCount(t, rec, bannerSlot, 1)
	wantCount(t, rec, bannerAlert, 1)
	wantBodyContains(t, rec, "Player wasn't set active")
	wantBodyLacks(t, rec, "Player wasn't set inactive")
}

// S9: Organizer opens the other team's tab and it fails
func TestOrganizerOpensOtherTeamsTabAndItFails(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)
	playerID := addPlayer(t, app, "Testinen Teppo", 9001)
	practiceID := addPractice(t, app, time.Date(2026, 11, 30, 0, 0, 0, 0, time.UTC), playerID)
	dropTable(t, app, "practice_players")

	rec := client.get(fmt.Sprintf("/practices/%d/teams/2", practiceID))

	wantStatus(t, rec, http.StatusOK)
	wantBodyContains(t, rec, bannerSlot, bannerOOB, bannerAlert,
		"Team couldn't be shown", "Try again in a moment.")
	wantBodyLacks(t, rec, bannerClose)
}

// S7 (red): a red banner is read out straight away. Covered by the
// role="alert" checks in S1, S3 and S9.

// Every page that can show the red banner has the empty slot for it, and the
// slot itself is not swapped out of band, so a whole page sent to an htmx
// request keeps it (07/R2: closing empties it, never removes it).
func TestPagesHaveAnEmptyBannerSlot(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	for _, path := range []string{"/", "/players"} {
		rec := client.get(path)
		wantStatus(t, rec, http.StatusOK)
		wantCount(t, rec, bannerSlot, 1)
		// Empty: Home's upload banners wait in <template>s, which a browser
		// neither shows nor reads out.
		wantBodyContains(t, rec, `id="app-error" class="mx-auto max-w-3xl px-gutter"></div>`)
		wantBodyLacks(t, rec, bannerOOB)
	}
}

// The import banner (slice 3): the import summary as a green or amber banner
// in its place on the practice page, outside the red banner's slot (07/R1).

const (
	importBanner   = `id="import-summary"`
	successTone    = "border-success-500"
	warningTone    = "border-warning-500"
	noHistory      = `hx-history="false"`
	dismissSummary = `aria-label="Close summary"`
)

// importThreeAttending imports a report where three players attend and
// inRoster of them, the first ones, are in the roster. It returns the reply
// and the roster's player IDs.
func importThreeAttending(t *testing.T, app *webConfig, client *testClient, inRoster int) (*httptest.ResponseRecorder, []int64) {
	t.Helper()
	names := []string{"Testi Pelaaja", "Keksitty Nimi", "Kuvitteellinen Henkilö"}
	var ids []int64
	for i := 0; i < inRoster; i++ {
		ids = append(ids, addPlayer(t, app, names[i], int64(9001+i)))
	}
	rec := client.importReport("Tapahtuma", reportRows(
		[]string{"Jäsennumero", "Suku- ja etunimi", "Osallistuu"},
		[]string{"9001", names[0], "Osallistuu"},
		[]string{"9002", names[1], "Osallistuu"},
		[]string{"9003", names[2], "Osallistuu"},
	))
	return rec, ids
}

// S4: Organizer imports a report where every attending player is in the roster
func TestOrganizerImportsReportWithEveryoneInRosterSeesGreenBanner(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	rec, _ := importThreeAttending(t, app, client, 3)

	wantPracticeCreated(t, rec)
	wantBodyContains(t, rec, importBanner, successTone, "All 3 players in the teams", dismissSummary)
	wantBodyLacks(t, rec, warningTone, "left out")
	// 07/R4: a success that comes with a whole new page is not announced.
	wantCount(t, rec, bannerAlert, 0)
	wantBodyLacks(t, rec, `role="status"`)
}

// S5: Organizer imports a report with players left out
// S7 (amber): the warning is read out straight away.
func TestOrganizerImportsReportWithPlayersLeftOutSeesAmberBanner(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	rec, _ := importThreeAttending(t, app, client, 1)

	wantPracticeCreated(t, rec)
	wantBodyContains(t, rec, importBanner, warningTone, bannerAlert,
		"1 of 3 in the teams", "2 players left out.", "Show who", dismissSummary,
		// The names are in the reply, inside a closed <details>, so they stay
		// hidden until tapped; and they are kept out of the browser's
		// history storage (07/R9).
		"<details", "Keksitty Nimi", noHistory)
	wantBodyLacks(t, rec, successTone, "<details open")
}

// S8: Organizer ticks a vest while the import banner shows
func TestOrganizerTicksVestWhileImportBannerShows(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)
	rec, ids := importThreeAttending(t, app, client, 1)
	practicePath := wantPracticeCreated(t, rec)

	vest := client.htmxPost(fmt.Sprintf("%s/players/%d/vest", practicePath, ids[0]), url.Values{})

	wantStatus(t, vest, http.StatusOK)
	// The reply empties only the red banner's slot; the import banner sits
	// outside it, so it stays.
	wantBodyContains(t, vest, bannerSlot, bannerOOB)
	wantBodyLacks(t, vest, importBanner, bannerAlert)
}

// S6: Organizer's action fails further down a long page
// htmx 2 doesn't scroll for an out-of-band swap, so a small script does it
// when a red banner lands in its slot (07/R3). The scrolling itself is
// checked by hand; this checks every page loads the script and it is served.
func TestRedBannerScrollsIntoView(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	for _, path := range []string{"/", "/players"} {
		wantBodyContains(t, client.get(path), `src="/static/banner.js"`)
	}
	script := client.get("/static/banner.js")
	wantStatus(t, script, http.StatusOK)
	wantBodyContains(t, script, "htmx:oobAfterSwap", "app-error")
}

// An upload that fails before Tiumo answers (nginx refuses its size, or the
// connection drops) shows the same red banner, from markup Home carries in
// <template>s, so the look and the words stay in one place (07 code review).
func TestHomeCarriesTheUploadErrorBanners(t *testing.T) {
	app := newTestApp(t)
	client := loggedInCoach(t, app)

	home := client.get("/")

	wantBodyContains(t, home,
		`<template id="upload-error-too-big">`, msgUploadTooBig.Title, msgUploadTooBig.Description,
		`<template id="upload-error-not-sent">`, msgFileNotReceived.Title, msgFileNotReceived.Description,
		bannerAlert, bannerClose)
	script := client.get("/static/upload.js")
	wantBodyContains(t, script, "upload-error-too-big", "upload-error-not-sent", "htmx.process", "scrollToBanner")
}
