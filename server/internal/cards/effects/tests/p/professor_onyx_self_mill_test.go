package testsp

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #10152: Professor Onyx's +1 puts two of the three cards it looks at into
// the graveyard, and its row declares them as SelfMills, so the bot keeps
// the library's floor (heuristic/self_mill.go) instead of firing it on a
// 4- or 5-card library.
func TestProfessorOnyxPlusDeclaresItsBinnedCards(t *testing.T) {
	got := -1
	for _, r := range game.AbilityRowsOf(game.Card{OracleID: "9df2e909-ed13-456a-9636-7398732009a9"}) {
		if r.Kind == game.AbilityRowActivated && strings.HasPrefix(r.Label, "+1:") {
			got = r.Purpose.SelfMills
		}
	}
	if got != 2 {
		t.Errorf("Professor Onyx's +1 row SelfMills = %d, want 2", got)
	}
}
