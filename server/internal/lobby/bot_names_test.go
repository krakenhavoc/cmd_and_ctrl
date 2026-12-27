package lobby

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestFreeBotName(t *testing.T) {
	long := strings.Repeat("x", 40)
	for _, tc := range []struct {
		name   string
		seated []string
		want   string
		get    string
	}{
		{"free", []string{"Ana"}, "Bot 1", "Bot 1"},
		{"the lowest free number", []string{"Bot 3", "Bot 2"}, "Bot 3", "Bot 1"},
		{"a person called Bot 1", []string{"bot 1"}, "Bot 1", "Bot 2"},
		{"a chosen name", []string{"Rover", "Rover 2"}, "Rover", "Rover 3"},
		{"a chosen name at the limit", []string{long}, long, long[:38] + " 2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var players []SeatInfo
			for _, n := range tc.seated {
				players = append(players, SeatInfo{Name: n})
			}
			if got := freeBotName(players, tc.want); got != tc.get {
				t.Errorf("freeBotName(%v, %q) = %q, want %q", tc.seated, tc.want, got, tc.get)
			}
		})
	}
}

// #8857: the lobby asked for "Bot 3" while a Bot 3 was still seated.
func TestBotsKeepTheirOwnNamesAfterOneIsRemoved(t *testing.T) {
	l := newTestLobby(t)
	l.SetBotHost(newFakeBotHost())
	meta, _ := l.Create("FNM")
	add := func(name string) uuid.UUID {
		t.Helper()
		got, bot, err := l.AddBot(meta.ID, name, "random", "", "Mono Red", botDeck(20))
		if err != nil {
			t.Fatalf("AddBot(%q): %v", name, err)
		}
		meta = got
		return bot
	}
	first, second := add("Bot 1"), add("Bot 2")
	add("Bot 3")
	for _, id := range []uuid.UUID{first, second} {
		if _, err := l.RemoveBot(meta.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	add("Bot 2")
	last := add("Bot 3")

	seen := map[string]bool{}
	for _, p := range meta.Players {
		if seen[p.Name] {
			t.Errorf("two seats are called %q", p.Name)
		}
		seen[p.Name] = true
	}
	// The board and the log read the name off the game's player.
	if got := l.RoomOf(meta.ID).Game.PlayerByID(last).Name; got != "Bot 1" {
		t.Errorf("the game calls the last bot %q, want Bot 1", got)
	}
}
