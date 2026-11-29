package view

import "testing"

func TestGeneratingPlayerURLs(t *testing.T) {
	t.Run("returns players with valid move URL", func(t *testing.T) {
		team := Team{
			Number: 1,
			Players: []Player{
				{ID: 0},
				{ID: 1},
				{ID: 2},
			}}
		practiceId := int64(1)
		expectedPlayers := []Player{
			{ID: 0, MoveURL: "/practices/1/players/0"},
			{ID: 1, MoveURL: "/practices/1/players/1"},
			{ID: 2, MoveURL: "/practices/1/players/2"},
		}

		team.GeneratePlayerURLs(practiceId)

		for i, actualPlayer := range team.Players {
			if actualPlayer.MoveURL != expectedPlayers[i].MoveURL {
				t.Errorf("move URLs don't match: got [%v] want [%v]", actualPlayer.MoveURL, expectedPlayers[i].MoveURL)
			}
		}

	})
	t.Run("returns players with valid toggle vest URL", func(t *testing.T) {
		team := Team{
			Number: 1,
			Players: []Player{
				{ID: 0},
				{ID: 1},
				{ID: 2},
			},
		}
		practiceId := int64(1)
		expectedPlayers := []Player{
			{ID: 0, ToggleVestURL: "/practices/1/players/0/vest"},
			{ID: 1, ToggleVestURL: "/practices/1/players/1/vest"},
			{ID: 2, ToggleVestURL: "/practices/1/players/2/vest"},
		}

		team.GeneratePlayerURLs(practiceId)

		for i, actualPlayer := range team.Players {
			if actualPlayer.ToggleVestURL != expectedPlayers[i].ToggleVestURL {
				t.Errorf("toggle vest URLs don't match: got [%v] want [%v]", actualPlayer.ToggleVestURL, expectedPlayers[i].ToggleVestURL)
			}
		}

	})
}

func TestImportRefusalRowsLine(t *testing.T) {
	tests := []struct {
		name    string
		refusal ImportRefusal
		want    string
	}{
		{"no count without a header row", ImportRefusal{Rows: 3}, ""},
		{"no rows", ImportRefusal{Rows: 0, RowsKnown: true}, "0 rows"},
		{"one row", ImportRefusal{Rows: 1, RowsKnown: true}, "1 row"},
		{"several rows", ImportRefusal{Rows: 5, RowsKnown: true}, "5 rows"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.refusal.RowsLine(); got != tc.want {
				t.Errorf("got %q want %q", got, tc.want)
			}
		})
	}
}
