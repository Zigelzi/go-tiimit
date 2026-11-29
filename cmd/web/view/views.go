package view

import (
	"fmt"
	"math"
	"time"

	"github.com/Zigelzi/go-tiimit/internal/player"
	"github.com/Zigelzi/go-tiimit/internal/practice"
)

// Practice is a practice's page. ImportSummary is set only on the reply to
// the import that created it.
type Practice struct {
	ID            int64
	Date          time.Time
	Teams         []Team
	ImportSummary *ImportSummary
}

func (p Practice) TotalPlayers() int {
	return len(p.Teams[0].Players) + len(p.Teams[1].Players)
}

type PracticeSummary struct {
	ID          int64
	Date        time.Time
	PlayerCount int64
}

func (ps PracticeSummary) DaysInPast() float64 {
	hoursInPast := time.Since(ps.Date).Hours()
	daysInPast := math.Floor(hoursInPast / 24)
	return daysInPast
}

func (ps PracticeSummary) IsUpcoming() bool {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, ps.Date.Location())
	return ps.Date.Compare(today) >= 0
}

type Team struct {
	Number     int
	TotalScore float64
	Players    []Player
}

func (t Team) VestBorderClass() string {
	if t.Number == 1 {
		return "border-vest-yellows"
	}
	return "border-vest-bibs"
}

func (t Team) VestBackgroundClass() string {
	if t.Number == 1 {
		return "bg-vest-yellows"
	}
	return "bg-vest-bibs"
}

func FromPractice(players []practice.PracticePlayer, teamNumber int) Team {
	newTeam := Team{
		Number:     teamNumber,
		TotalScore: practice.TotalScore(players),
	}
	for _, player := range players {
		newTeam.Players = append(newTeam.Players, FromPracticePlayer(player))
	}
	return newTeam
}

func (t *Team) GeneratePlayerURLs(practiceId int64) {
	for i := range t.Players {
		t.Players[i].GenerateURLs(practiceId)
	}
}

func (t *Team) VestCount() int {
	numberOfVests := 0

	for _, player := range t.Players {
		if player.HasVest {
			numberOfVests++
		}
	}
	return numberOfVests
}

func (t *Team) TabURL(practiceId int64) string {
	return fmt.Sprintf("/practices/%d/teams/%d", practiceId, t.Number)
}

type Player struct {
	ID            int64
	MyclubId      int64
	Name          string
	Score         float64
	RunPower      float64
	BallHandling  float64
	IsGoalie      bool
	IsInactive    bool
	HasVest       bool
	MoveURL       string
	ToggleVestURL string
}

func FromPlayer(player player.Player) Player {
	return Player{
		ID:           player.ID,
		MyclubId:     player.MyClubId,
		Name:         player.Name,
		RunPower:     player.RunPower(),
		BallHandling: player.BallHandling(),
		IsGoalie:     player.IsGoalie,
		IsInactive:   player.IsInactive,
		Score:        player.Score(),
	}
}

func (p *Player) ViewURL() string {
	return fmt.Sprintf("/players/%d", p.ID)
}

func (p *Player) EditURL() string {
	return fmt.Sprintf("/players/%d/edit", p.ID)
}

func (p *Player) SaveURL() string {
	// Return same value but to keep name explicit
	return p.ViewURL()
}

func (p *Player) SetInactiveURL() string {
	return fmt.Sprintf("/players/%d/inactivate", p.ID)
}

func (p *Player) RowID() string {
	return fmt.Sprintf("player-row-%d", p.ID)
}

func (p *Player) GenerateURLs(practiceId int64) {
	p.MoveURL = fmt.Sprintf("/practices/%d/players/%d", practiceId, p.ID)
	p.ToggleVestURL = fmt.Sprintf("/practices/%d/players/%d/vest", practiceId, p.ID)
}

func FromPracticePlayer(p practice.PracticePlayer) Player {
	return Player{
		ID:       p.Player.ID,
		MyclubId: p.Player.MyClubId,
		Name:     p.Player.Name,
		IsGoalie: p.Player.IsGoalie,
		HasVest:  p.HasVest,
		Score:    p.Player.Score(),
	}
}

type AddPlayerForm struct {
	MyClubId     string
	Name         string
	FieldErrors  map[string]string
	GeneralError string
}

func (pf AddPlayerForm) HasError(field string) bool {
	_, ok := pf.FieldErrors[field]
	return ok
}

type EditPlayerRow struct {
	Player
	FieldErrors  map[string]string
	GeneralError string
}

func (epr EditPlayerRow) HasError(field string) bool {
	_, ok := epr.FieldErrors[field]
	return ok
}

// ImportRefusal is the page saying an attendance file can't be used, since no
// practice was set up from it. FileName is the uploaded file's name.
// FoundColumns and MissingColumns are listed when columns are the problem;
// FoundColumns is empty when no header row was recognised. Rows is the rows
// below the header, shown only when RowsKnown. LeftOut lists the rows when
// nobody attending could be put in the teams, and ExistingPracticeURL is set
// when the date already has a practice.
type ImportRefusal struct {
	FileName            string
	Reasons             []RefusalReason
	FoundColumns        []string
	MissingColumns      []string
	Rows                int
	RowsKnown           bool
	LeftOut             []SkippedPlayer
	ExistingPracticeURL string
}

// RowsLine returns the row count as the page shows it, such as "5 rows", or
// an empty string when the count isn't known.
func (r ImportRefusal) RowsLine() string {
	switch {
	case !r.RowsKnown:
		return ""
	case r.Rows == 1:
		return "1 row"
	default:
		return fmt.Sprintf("%d rows", r.Rows)
	}
}

// RefusalReason is one reason a file can't be used, with the hint on what to
// do about it. Hint is empty when there is nothing to change in the file.
type RefusalReason struct {
	Text string
	Hint string
}

// ImportSummary is what the organizer sees on top of a practice right after
// importing its attendance report. Placed is the players put in the teams and
// Attending the attending rows in the report; LeftOut can also list rows that
// aren't counted as attending, such as an unrecognised answer.
type ImportSummary struct {
	Placed    int
	Attending int
	LeftOut   []SkippedPlayer
}

// CountLine returns how many attending players are in the teams, such as
// "All 4 players in the teams" or "3 of 4 in the teams".
func (s ImportSummary) CountLine() string {
	if s.Placed == 1 && s.Attending == 1 {
		return "1 player in the teams"
	}
	if s.Placed == s.Attending {
		return fmt.Sprintf("All %d players in the teams", s.Attending)
	}
	return fmt.Sprintf("%d of %d in the teams", s.Placed, s.Attending)
}

// LeftOutLine returns how many players were left out, as a sentence, or an
// empty string when none were.
func (s ImportSummary) LeftOutLine() string {
	switch len(s.LeftOut) {
	case 0:
		return ""
	case 1:
		return "1 player left out."
	default:
		return fmt.Sprintf("%d players left out.", len(s.LeftOut))
	}
}

// SkippedPlayer is one row the import left out. Label is the player's name,
// or the row number when the name is empty. MyClubID is shown after the name
// when the row's ID is a number. Where is the row number in the file, set
// only when the ID itself is the problem.
type SkippedPlayer struct {
	Label    string
	MyClubID string
	Reason   string
	Where    string
}

// ErrorMessage is the text of a red banner: what didn't happen, what to do
// next, and whether the organizer may close it. CanClose is false only where
// the page is no use until the problem is fixed. The wording rules are in
// spec/feedback-messages.md; the messages themselves are in cmd/web/messages.go.
type ErrorMessage struct {
	Title       string
	Description string
	CanClose    bool
}

// UploadErrors are the red banners for an upload that fails before Tiumo
// answers it. The page carries them ready-made, since the browser shows them
// with no reply from the server (static/upload.js).
type UploadErrors struct {
	TooBig  ErrorMessage
	NotSent ErrorMessage
}
