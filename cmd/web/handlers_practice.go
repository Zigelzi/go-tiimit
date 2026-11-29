package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zigelzi/go-tiimit/cmd/web/components"
	"github.com/Zigelzi/go-tiimit/cmd/web/view"
	"github.com/Zigelzi/go-tiimit/internal/db"
	"github.com/Zigelzi/go-tiimit/internal/file"
	"github.com/Zigelzi/go-tiimit/internal/player"
	"github.com/Zigelzi/go-tiimit/internal/practice"
)

func (cfg *webConfig) handleIndexPage(w http.ResponseWriter, r *http.Request) {
	dbPracticeSummaries, err := cfg.queries.GetNewestPractices(r.Context(), 5)
	if err != nil {
		log.Printf("failed to get practices: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	dbPlayers, err := cfg.queries.GetActivePlayers(r.Context())
	if err != nil {
		log.Printf("failed to get all players: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	userCount, err := cfg.queries.CountUsers(r.Context())
	if err != nil {
		log.Printf("failed to count users: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	practiceSummaries := []view.PracticeSummary{}
	for _, dbPracticeSummary := range dbPracticeSummaries {
		practiceSummaries = append(practiceSummaries, view.PracticeSummary{
			ID:          dbPracticeSummary.ID,
			Date:        dbPracticeSummary.Date,
			PlayerCount: dbPracticeSummary.PlayerCount,
		})
	}

	components.IndexPage(practiceSummaries, len(dbPlayers), int(userCount)).Render(r.Context(), w)
}

// handleRedirectHome sends the organizer to Home. It answers the old set-up
// page's address, and the refusal page's address, which only exists as the
// reply to an upload: nothing about the file is stored to show again.
func handleRedirectHome(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// maxUploadBytes is the largest attendance report the upload accepts. A
// MyClub export of a practice is tens of kilobytes; the limit stops a file
// picked by mistake, such as a video, from being read into memory. It
// matches nginx's default limit in front of the app on the Pi.
const maxUploadBytes = 1 << 20

func (cfg *webConfig) handleCreatePractice(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	formFile, header, err := r.FormFile("attendance-list")
	var tooBig *http.MaxBytesError
	if errors.As(err, &tooBig) {
		log.Printf("refused an upload over %d bytes", maxUploadBytes)
		renderImportRefusal(w, r, view.ImportRefusal{Reasons: []view.RefusalReason{{
			Text: "The file is too big to be a MyClub report.",
			Hint: hintExportAsExcel,
		}}})
		return
	}
	if err != nil {
		log.Printf("Error parsing file from form: %v", err)
		renderError(w, r, "Couldn't set up new practice. Contact administrator.")
		return
	}
	defer formFile.Close()

	// The checks run in this order: the file opens, its columns, the date in
	// its name, an existing practice on that date, then its rows. The date
	// checks come before any row is listed, so a refused duplicate shows no
	// names.
	report, err := file.ImportAttendanceReport(formFile)
	if errors.Is(err, file.ErrNotExcel) {
		log.Printf("refused a file that isn't an Excel workbook: %v", err)
		renderImportRefusal(w, r, view.ImportRefusal{FileName: header.Filename, Reasons: []view.RefusalReason{{
			Text: "The file isn't an .xlsx file.",
			Hint: hintExportAsExcel,
		}}})
		return
	}
	refusal := view.ImportRefusal{FileName: header.Filename, Rows: report.RowCount, RowsKnown: report.HeaderFound}
	var missingErr *file.MissingColumnsError
	if errors.As(err, &missingErr) {
		log.Printf("refused a report: %v", err)
		refusal = withMissingColumns(refusal, missingErr, report.HeaderFound)
	}
	practiceDate, dateErr := file.ParseDate(header.Filename)
	if dateErr != nil {
		log.Printf("failed to parse date from the file name: %v", dateErr)
		refusal.Reasons = append(refusal.Reasons, view.RefusalReason{
			Text: "The file name has no date, so Tiumo can't tell which practice it is for.",
			Hint: "Pick the file with the name MyClub gave it.",
		})
	}
	if len(refusal.Reasons) > 0 {
		renderImportRefusal(w, r, refusal)
		return
	}
	if err != nil && !errors.Is(err, file.ErrNoPlayers) {
		log.Printf("failed to parse the attendance rows in handler: %v", err)
		renderError(w, r, "Couldn't process file to set up a new practice right now. Check that the file is formatted correctly and try again.")
		return
	}

	existingID, existingErr := cfg.queries.GetPracticeIDByDay(r.Context(), practiceDate.Format(time.DateOnly))
	if existingErr == nil {
		log.Printf("refused a second practice on [%s], practice [%d] exists", practiceDate.Format(time.DateOnly), existingID)
		refusal.Reasons = []view.RefusalReason{{Text: "A practice for this date already exists."}}
		refusal.ExistingPracticeURL = fmt.Sprintf("/practices/%d", existingID)
		renderImportRefusal(w, r, refusal)
		return
	}
	if !errors.Is(existingErr, sql.ErrNoRows) {
		log.Printf("failed to look for a practice on [%s]: %v", practiceDate.Format(time.DateOnly), existingErr)
		renderError(w, r, "Couldn't set up new practice right now. Try again later.")
		return
	}

	attendanceRows, skippedRows := report.Rows, report.Skipped
	// Logs carry row numbers and MyClub IDs only: player names are personal data.
	for _, skipped := range skippedRows {
		// An ID cell that isn't a number is free text and may hold a name.
		myClubID := "not logged"
		if isNumeric(skipped.MyClubID) {
			myClubID = skipped.MyClubID
		}
		log.Printf("skipped attendance row %d with MyClub ID [%s]: %s", skipped.Row, myClubID, skipped.Reason)
	}
	if errors.Is(err, file.ErrNoPlayers) && slices.ContainsFunc(skippedRows, file.SkippedRow.Attending) {
		log.Printf("none of the attending rows could be read")
		renderImportRefusal(w, r, withNoneInTeams(refusal, importSummaryView(0, 0, skippedRows, nil).LeftOut))
		return
	}
	if errors.Is(err, file.ErrNoPlayers) {
		log.Printf("the report has no attending players")
		refusal.Reasons = []view.RefusalReason{{
			Text: "The report has no attending players.",
			Hint: "Check that you exported the right practice.",
		}}
		renderImportRefusal(w, r, refusal)
		return
	}
	log.Printf("parsed %d rows from attendance excel\n", len(attendanceRows))

	confirmedRows, err := file.GetAttendanceRowsByStatus(attendanceRows, file.AttendanceIn)
	if err != nil {
		log.Printf("failed to get the confirmed rows in handler: %v", err)
		renderError(w, r, "Couldn't get the confirmed players from the file to set up a new practice right now. Check that the file is formatted correctly and try again.")
		return
	}
	confirmedRows = file.RemoveDuplicates(confirmedRows)

	dbConfirmedPlayers := []db.Player{}
	notInRoster := []file.PlayerRow{}
	for _, row := range confirmedRows {
		confirmedDbPlayer, err := cfg.queries.GetPlayerByMyclubID(r.Context(), int64(row.PlayerRow.MyclubID))
		if err != nil && errors.Is(err, sql.ErrNoRows) == false {
			// Skipping the row would leave the player out without saying so.
			log.Printf("failed to get confirmed player with myclub_id [%d]: %v", row.PlayerRow.MyclubID, err)
			renderError(w, r, "Couldn't set up new practice right now. Try again later.")
			return
		} else if errors.Is(err, sql.ErrNoRows) {
			log.Printf("tried to add player that doesn't exist with myclub_id [%d]", row.PlayerRow.MyclubID)
			notInRoster = append(notInRoster, row.PlayerRow)
			continue
		}
		dbConfirmedPlayers = append(dbConfirmedPlayers, confirmedDbPlayer)
	}

	confirmedPlayers := []player.Player{}
	for _, dbConfirmedPlayer := range dbConfirmedPlayers {
		confirmedPlayers = append(confirmedPlayers, player.FromDB(dbConfirmedPlayer))
	}

	/*
		TODO: Add unknown players to practice and display them when viewing a practice.
		Commented out now as nothing is done for these at the moment.


		unknownRows, err := file.GetAttendanceRowsByStatus(attendanceRows, file.AttendanceUnknown)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			log.Printf("unable to get the possibly attending player rows in handler: %v", err)
			return
		}

		dbUnknownPlayers := []db.Player{}
		for _, row := range unknownRows {
			unknownDbPlayer, err := cfg.queries.GetPlayerByMyclubID(r.Context(), int64(row.PlayerRow.MyclubID))
			if err != nil {
				log.Println(err)
				continue
			}
			dbUnknownPlayers = append(dbUnknownPlayers, unknownDbPlayer)
		}

		unknownPlayers := []player.Player{}
		for _, dbUnknownPlayer := range dbUnknownPlayers {
			unknownPlayers = append(unknownPlayers, player.FromDB(dbUnknownPlayer))
		}

	*/

	if len(confirmedPlayers) == 0 {
		log.Printf("none of the %d attending rows matched a player in the roster", len(confirmedRows))
		renderImportRefusal(w, r, withNoneInTeams(refusal, importSummaryView(0, len(confirmedRows), skippedRows, notInRoster).LeftOut))
		return
	}

	goalies, fieldPlayers := player.GetPreferences(confirmedPlayers)
	team1, team2, err := practice.Distribute(fieldPlayers, goalies)

	if err != nil {
		log.Printf("unable to distribute the players in handler. (team 1: %d players, team 2: %d players): %v", len(team1), len(team2), err)
		renderError(w, r, "Couldn't distribute players to the practice right now. Try again later.")
		return
	}

	newPractice := practice.Practice{
		TeamOnePlayers: practice.FromPlayer(team1),
		TeamTwoPlayers: practice.FromPlayer(team2),
		// UnknownPlayers: unknownPlayers,
		Date: practiceDate,
	}

	// REPO START - Storing the data.
	tx, err := cfg.db.BeginTx(r.Context(), nil)
	if err != nil {
		log.Printf("failed to begin a transaction on practice with date [%v]: %v", newPractice.Date, err)
		renderError(w, r, "Couldn't set up new practice right now. Try again later.")
		return
	}
	defer tx.Rollback()

	queryTx := cfg.queries.WithTx(tx)
	dbPracticeId, err := queryTx.CreatePractice(r.Context(), newPractice.Date)
	if err != nil {
		log.Printf("failed to create the practice with date [%v]: %v", newPractice.Date, err)
		renderError(w, r, "Couldn't set up new practice right now. Try again later.")
		return
	}
	for _, teamOnePlayer := range newPractice.TeamOnePlayers {
		err = queryTx.AddPlayerToPractice(r.Context(), db.AddPlayerToPracticeParams{
			PracticeID: dbPracticeId,
			PlayerID:   teamOnePlayer.Player.ID,
			TeamNumber: 1,
		})
		if err != nil {
			log.Printf("failed to add player [%d] to practice [%d] in team 1: %v", teamOnePlayer.Player.ID, dbPracticeId, err)
			renderError(w, r, "Couldn't set up new practice right now. Try again later.")
			return
		}
	}

	for _, teamTwoPlayer := range newPractice.TeamTwoPlayers {
		err = queryTx.AddPlayerToPractice(r.Context(), db.AddPlayerToPracticeParams{
			PracticeID: dbPracticeId,
			PlayerID:   teamTwoPlayer.Player.ID,
			TeamNumber: 2,
		})
		if err != nil {
			log.Printf("failed to add player [%d] to practice [%d] in team 2: %v", teamTwoPlayer.Player.ID, dbPracticeId, err)
			renderError(w, r, "Couldn't set up new practice right now. Try again later.")
			return
		}
	}
	err = tx.Commit()
	if err != nil {
		log.Printf("failed to commit the practice with date [%v]: %v", newPractice.Date, err)
		renderError(w, r, "Couldn't set up new practice right now. Try again later.")
		return
	}
	// REPO END
	practiceView, err := cfg.practicePageView(r.Context(), dbPracticeId)
	if err != nil {
		log.Printf("failed to show the new practice [%d]: %v", dbPracticeId, err)
		renderError(w, r, "The practice is set up, but couldn't be shown. Open it from Home.")
		return
	}
	summary := importSummaryView(len(team1)+len(team2), len(confirmedRows), skippedRows, notInRoster)
	practiceView.ImportSummary = &summary

	// A reload of the practice's address loads the practice instead of
	// sending the file again, so the summary shows only on this reply.
	renderWholePage(w, r, fmt.Sprintf("/practices/%d", dbPracticeId), components.PracticePage(practiceView))
}

func (cfg *webConfig) handleViewPracticePage(w http.ResponseWriter, r *http.Request) {

	practiceId, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		log.Printf("unable to parse practice id from path: %v", err)
		return
	}
	practiceView, err := cfg.practicePageView(r.Context(), int64(practiceId))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, practice.ErrNoPracticeRows) {
			w.WriteHeader(http.StatusNotFound)
			log.Printf("user tried to view practice with ID [%d] which doesn't exist", practiceId)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		log.Printf("failed to get practice [%d]: %v", practiceId, err)
		return
	}
	components.PracticePage(practiceView).Render(r.Context(), w)
}

// practicePageView returns the practice with practiceID as its page shows it,
// each team sorted by score. A practice that doesn't exist returns
// sql.ErrNoRows or practice.ErrNoPracticeRows.
func (cfg *webConfig) practicePageView(ctx context.Context, practiceID int64) (view.Practice, error) {
	dbPracticeRows, err := cfg.queries.GetPracticeWithPlayers(ctx, practiceID)
	if err != nil {
		return view.Practice{}, fmt.Errorf("getting the practice: %w", err)
	}
	currentPractice, err := practice.FromDBWithPlayers(dbPracticeRows)
	if err != nil {
		return view.Practice{}, fmt.Errorf("converting the practice players: %w", err)
	}
	practice.SortByScore(currentPractice.TeamOnePlayers)
	practice.SortByScore(currentPractice.TeamTwoPlayers)

	practiceView := view.Practice{
		ID:    currentPractice.ID,
		Date:  currentPractice.Date,
		Teams: make([]view.Team, 2),
	}
	practiceView.Teams[0] = view.FromPractice(currentPractice.TeamOnePlayers, 1)
	practiceView.Teams[1] = view.FromPractice(currentPractice.TeamTwoPlayers, 2)

	practiceView.Teams[0].GeneratePlayerURLs(currentPractice.ID)
	practiceView.Teams[1].GeneratePlayerURLs(currentPractice.ID)
	return practiceView, nil
}

func (cfg *webConfig) handleMovePlayer(w http.ResponseWriter, r *http.Request) {
	practiceId, err := strconv.Atoi(r.PathValue("practice_id"))
	if err != nil {
		log.Printf("unable to parse practice id [%s] from path: %v", r.PathValue("practice_id"), err)
		renderError(w, r, "Practice id needs to be a number. Contact administrator.")
		return
	}

	playerId, err := strconv.Atoi(r.PathValue("player_id"))
	if err != nil {
		log.Printf("unable to parse player id [%s] from path: %v", r.PathValue("player_id"), err)
		renderError(w, r, "Player id needs to be a number. Contact administrator.")
		return
	}

	dbPracticePlayer, err := cfg.queries.GetPracticePlayer(r.Context(), db.GetPracticePlayerParams{
		PracticeID: int64(practiceId),
		PlayerID:   int64(playerId),
	})
	if err != nil {
		log.Printf("failed to get player with ID [%d] from practice [%d]: %v", playerId, practiceId, err)
		renderError(w, r, "Couldn't move the player to new team right now. Try again later.")
		return
	}

	switch dbPracticePlayer.TeamNumber {
	case 1:
		err = cfg.queries.SetPlayerTeam(r.Context(), db.SetPlayerTeamParams{
			PracticeID: dbPracticePlayer.PracticeID,
			PlayerID:   dbPracticePlayer.PlayerID,
			TeamNumber: 2,
		})
		if err != nil {
			log.Printf("failed to move player with ID [%d] from practice [%d] from team 1 to 2: %v", playerId, practiceId, err)
			renderError(w, r, "Couldn't move the player to new team right now. Try again later.")
			return
		}
	case 2:
		err = cfg.queries.SetPlayerTeam(r.Context(), db.SetPlayerTeamParams{
			PracticeID: dbPracticePlayer.PracticeID,
			PlayerID:   dbPracticePlayer.PlayerID,
			TeamNumber: 1,
		})
		if err != nil {
			log.Printf("failed to move player with ID [%d] from practice [%d] from team 2 to 1: %v", playerId, practiceId, err)
			renderError(w, r, "Couldn't move the player to new team right now. Try again later.")
			return
		}
	}

	w.Header().Add("HX-Redirect", fmt.Sprintf("/practices/%d", practiceId))
}

func (cfg *webConfig) handleTogglePlayerVest(w http.ResponseWriter, r *http.Request) {
	practiceId, err := strconv.Atoi(r.PathValue("practice_id"))
	if err != nil {
		log.Printf("unable to parse practice id [%s] from path: %v", r.PathValue("practice_id"), err)
		renderError(w, r, "Couldn't toggle the vest of a player. Contact administrator.")
		return
	}

	playerId, err := strconv.Atoi(r.PathValue("player_id"))
	if err != nil {
		log.Printf("unable to parse player [%s] id from path: %v", r.PathValue("player_id"), err)
		renderError(w, r, "Couldn't toggle the vest of a player. Contact administrator.")
		return
	}

	updatedPlayerTeamId, err := cfg.queries.TogglePracticePlayerVest(r.Context(), db.TogglePracticePlayerVestParams{
		PracticeID: int64(practiceId),
		PlayerID:   int64(playerId),
	})
	if err != nil {
		log.Printf("failed to toggle the player [%d] vest for practice [%d]: %v", playerId, practiceId, err)
		renderError(w, r, "Couldn't toggle the vest of a player right now. Try again later.")
		return
	}

	dbTeamPlayers, err := cfg.queries.GetPracticeTeamPlayers(r.Context(), db.GetPracticeTeamPlayersParams{
		PracticeID: int64(practiceId),
		TeamNumber: updatedPlayerTeamId,
	})

	if err != nil {
		log.Printf("failed to get the players of practice [%d]: %v", practiceId, err)
		renderError(w, r, "Couldn't toggle the vest of a player right now. Try again later.")
		return
	}

	teamPracticePlayers := []practice.PracticePlayer{}
	for _, dbTeamPlayer := range dbTeamPlayers {
		practicePlayer := practice.PracticePlayerFromDB(dbTeamPlayer)
		teamPracticePlayers = append(teamPracticePlayers, practicePlayer)
	}

	practice.SortByScore(teamPracticePlayers)
	teamView := view.FromPractice(teamPracticePlayers, int(updatedPlayerTeamId))
	teamView.GeneratePlayerURLs(int64(practiceId))

	renderOK(w, r, components.TeamHeader(teamView))
}

func (cfg *webConfig) handleViewTeam(w http.ResponseWriter, r *http.Request) {
	practiceId, err := strconv.Atoi(r.PathValue("practice_id"))
	if err != nil {
		log.Printf("unable to parse practice id [%s] from path: %v", r.PathValue("practice_id"), err)
		renderError(w, r, "Couldn't display team. Contact administrator.")
		return
	}

	teamNumber, err := strconv.Atoi(r.PathValue("team_number"))
	if err != nil {
		log.Printf("unable to parse team number [%s] from path: %v", r.PathValue("team_number"), err)
		renderError(w, r, "Couldn't display team. Contact administrator.")
		return
	}

	if teamNumber < 1 || teamNumber > 2 {
		log.Println("team number must be 1 or 2")
		renderError(w, r, "Couldn't display team. Contact administrator.")
		return
	}
	dbTeamPlayers, err := cfg.queries.GetPracticeTeamPlayers(r.Context(), db.GetPracticeTeamPlayersParams{
		PracticeID: int64(practiceId),
		TeamNumber: int64(teamNumber),
	})

	if err != nil {
		log.Printf("failed to get the players of practice [%d]: %v", practiceId, err)
		renderError(w, r, "Couldn't display team right now. Try again later.")
		return
	}

	teamPracticePlayers := []practice.PracticePlayer{}
	for _, dbTeamPlayer := range dbTeamPlayers {
		practicePlayer := practice.PracticePlayerFromDB(dbTeamPlayer)
		teamPracticePlayers = append(teamPracticePlayers, practicePlayer)
	}

	practice.SortByScore(teamPracticePlayers)
	teamView := view.FromPractice(teamPracticePlayers, int(teamNumber))
	teamView.GeneratePlayerURLs(int64(practiceId))

	renderOK(w, r, components.TeamPanel(teamView))
}

// importRefusalPath is the address of the page saying a file can't be used.
const importRefusalPath = "/practices/import"

// renderImportRefusal replies to an upload with the page saying the file
// can't be used, at its own address.
func renderImportRefusal(w http.ResponseWriter, r *http.Request, refusal view.ImportRefusal) {
	renderWholePage(w, r, importRefusalPath, components.ImportRefusalPage(refusal))
}

// hintExportAsExcel is the hint for a file that isn't a MyClub report at all.
const hintExportAsExcel = "Export the practice's participants from MyClub as .xlsx."

// withNoneInTeams returns refusal for a report where none of the attending
// rows could be put in the teams, listing them in leftOut.
func withNoneInTeams(refusal view.ImportRefusal, leftOut []view.SkippedPlayer) view.ImportRefusal {
	refusal.Reasons = []view.RefusalReason{{
		Text: "None of the attending players could be put in the teams.",
		Hint: "Add missing players in Players before the next practice.",
	}}
	refusal.LeftOut = leftOut
	return refusal
}

// withMissingColumns returns refusal with the reason a report lacking the
// columns in missingErr can't be used, and the columns to list. headerFound
// says whether the report had a header row to list columns from.
func withMissingColumns(refusal view.ImportRefusal, missingErr *file.MissingColumnsError, headerFound bool) view.ImportRefusal {
	refusal.MissingColumns = missingErr.Columns
	if !headerFound {
		refusal.Reasons = append(refusal.Reasons, view.RefusalReason{
			Text: "Tiumo found none of the columns it needs.",
			Hint: "Export the report from MyClub in Finnish.",
		})
		return refusal
	}
	columnWord := "column"
	if len(missingErr.Columns) > 1 {
		columnWord = "columns"
	}
	columns := joinWithAnd(missingErr.Columns)
	refusal.Reasons = append(refusal.Reasons, view.RefusalReason{
		Text: fmt.Sprintf("The file has no %s %s.", columns, columnWord),
		Hint: "Select these columns in MyClub's export dialog and export again.",
	})
	refusal.FoundColumns = missingErr.Found
	return refusal
}

// joinWithAnd joins items as "a, b and c".
func joinWithAnd(items []string) string {
	if len(items) <= 1 {
		return strings.Join(items, "")
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

// importSummaryView returns the summary shown on a new practice. placed is the
// players put in the teams, readable the attending rows that could be read
// (notInRoster among them), and skipped the rows that couldn't be read; a
// skipped row counts as attending only when it says the person is coming.
func importSummaryView(placed, readable int, skipped []file.SkippedRow, notInRoster []file.PlayerRow) view.ImportSummary {
	summary := view.ImportSummary{Placed: placed, Attending: readable}
	for _, row := range skipped {
		if row.Attending() {
			summary.Attending++
		}
		label := row.Name
		if label == "" {
			label = fmt.Sprintf("Row %d", row.Row)
		}
		myClubID := ""
		if isNumeric(row.MyClubID) {
			myClubID = row.MyClubID
		}
		where := fmt.Sprintf("Row %d in the file", row.Row)
		var reason string
		switch row.Reason {
		case file.SkipMissingMemberNumber:
			reason = "No MyClub ID (" + file.ColumnMyClubID + ") in the report."
		case file.SkipInvalidMemberNumber:
			reason = fmt.Sprintf("The MyClub ID (%s) %q is not a number.", file.ColumnMyClubID, row.MyClubID)
		default:
			reason = "The attendance answer (" + file.ColumnAttendance + ") wasn't recognised."
			if myClubID != "" {
				where = ""
			}
		}
		summary.LeftOut = append(summary.LeftOut, view.SkippedPlayer{Label: label, MyClubID: myClubID, Reason: reason, Where: where})
	}
	for _, row := range notInRoster {
		label := row.Name
		if label == "" {
			label = "No name in the report"
		}
		summary.LeftOut = append(summary.LeftOut, view.SkippedPlayer{Label: label, MyClubID: strconv.Itoa(row.MyclubID), Reason: "Not in your roster."})
	}
	return summary
}
