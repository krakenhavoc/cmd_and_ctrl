package actions

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #8521 (ADR 0248): the in-game table settings menu turns Two-Headed
// Giant on before Start, as the lobby's PATCH /settings does, and the
// engine still refuses it once the game has started.
func TestSetTableSettingsTurnsOnTwoHeadedGiantBeforeStart(t *testing.T) {
	g := game.NewGame()
	for i := range 4 {
		deck := []game.Card{game.NewCommander(fmt.Sprintf("Cmdr %d", i+1), uuid.Nil)}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i+1), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	a, err := Decode(string(TypeSetTableSettings), "", params(t, map[string]bool{"two_headed_giant": true}))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if err := Dispatch(g, a); err != nil {
		t.Fatalf("set_table_settings two_headed_giant before Start: %v", err)
	}
	if !g.TableSettingsSnapshot().TwoHeadedGiant {
		t.Fatal("two_headed_giant is off after the patch")
	}

	started := newGame(t)
	a, _ = Decode(string(TypeSetTableSettings), "", params(t, map[string]bool{"two_headed_giant": true}))
	if err := Dispatch(started, a); !errors.Is(err, game.ErrTwoHeadedGiantLocked) {
		t.Fatalf("after Start: got %v, want ErrTwoHeadedGiantLocked", err)
	}
}
