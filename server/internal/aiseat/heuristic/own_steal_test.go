package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_steal_test.go is Config.StealOwnDeclined (#7782, own_steal.go): a
// steal whose only target is the bot's own permanent does nothing.

// conniveTable is seed 7964006's turn 4 (data64): the bot's main phase
// with four lands, its commander Mirko (1/3) the only creature with power
// 2 or less, an opponent's 3/3 Skeleton Crew, and Connive in hand beside
// a creature it could cast instead. target is the creature Connive aims at.
func conniveTable(t *testing.T, target protocol.CardView) (protocol.GameView, []legal.Move) {
	t.Helper()
	mirko := creature(cardID(10), 0, "Mirko, Obsessive Theorist", 1, 3)
	crew := creature(cardID(11), 1, "Skeleton Crew", 3, 3)
	connive := spell(cardID(1), 0, "Connive", "{2}{U/B}{U/B}")
	connive.TypeLine, connive.Purpose = "Sorcery", &protocol.PurposeView{Steals: true}
	bf := []protocol.CardView{mirko, crew}
	if target.InstanceID != mirko.InstanceID {
		bf = append(bf, target)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(connive)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(bf, manaLands(4, 0, 100)...)...),
		withTurn(4, 0, "precombat_main"))
	return v, []legal.Move{passMove(0), castMove(t, 0, connive.InstanceID, "connive", cardTarget(target.InstanceID))}
}

// The miss: Connive at its own Mirko scored as a pump, above passing.
func TestConniveNotCastAtTheBotsOwnCommander(t *testing.T) {
	mirko := creature(cardID(10), 0, "Mirko, Obsessive Theorist", 1, 3)
	v, moves := conniveTable(t, mirko)
	// #9989's UnknownOwnPickZero prices the pick at nothing too: off with it.
	off := withConfig(func(c *heuristic.Config) { c.StealOwnDeclined, c.UnknownOwnPickZero = false, false })
	if got := valueOf(t, off, v, 1, moves...); got <= 0 {
		t.Fatalf("with StealOwnDeclined off Connive at its own Mirko scored %.2f; the miss was a positive price, so the test shows nothing", got)
	}
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got >= 0 {
		t.Errorf("Connive at the bot's own Mirko scored %.2f, want below passing", got)
	}
	if heuristic.BaselineConfig().StealOwnDeclined {
		t.Error("BaselineConfig must price the steal as before")
	}
}

// The guard: the same steal at an opponent's creature is still worth it.
func TestConniveStillStealsAnOpponentsCreature(t *testing.T) {
	elf := creature(cardID(12), 1, "Llanowar Elves", 1, 1)
	v, moves := conniveTable(t, elf)
	if got := valueOf(t, heuristic.New(), v, 1, moves...); got <= 0 {
		t.Errorf("Connive at an opponent's Llanowar Elves scored %.2f, want a steal worth making", got)
	}
}
