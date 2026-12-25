package heuristic_test

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// planar_die_hold_test.go is #8102's Config.RollDieBeforeHold
// (planar_die_hold.go). Each window fails with the switch off.

// onPlanechase puts the table on Planechase with the die at `cost` and
// offers the die special action, as legal.planarDieMove does.
func onPlanechase(t *testing.T, in aiseat.Input, cost string) aiseat.Input {
	t.Helper()
	in.View.Planechase = &protocol.PlanechaseView{DeckCount: 40, DieCost: cost}
	in.Moves = append(in.Moves, legal.Move{
		Type: legal.TypeSpecialAction, Player: seatID(0), Kind: legal.KindSpecialAction,
		Label:  "Roll the planar die " + cost,
		Params: mustJSON(t, map[string]any{"kind": "planar_die", "strict": true, "auto_tap": true}),
	})
	return in
}

func checkRollDieBeforeHold(t *testing.T, in aiseat.Input) {
	t.Helper()
	off := heuristic.DefaultConfig()
	off.RollDieBeforeHold = false
	d := decide(t, heuristic.NewWithConfig(off), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Fatalf("with RollDieBeforeHold off chose %q (%q), want the hold's pass: the test shows nothing", got, d.Reason)
	}
	held := d.Reason
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Roll the planar die {0}" {
		t.Fatalf("chose %q (%q), want the free planar die before the hold", got, d.Reason)
	}
	if !strings.HasSuffix(d.Reason, held) {
		t.Errorf("reason %q does not keep the hold's %q", d.Reason, held)
	}
}

// data85's 8085304, turn 20: `hold up: 2 mana for Terminate` passed
// with the {0} die on offer. Here the hold is Teferi's Protection
// against an attack that could kill.
func TestFreePlanarDieBeforeHoldingUpMana(t *testing.T) {
	giants := []protocol.CardView{creature(cardID(5), 1, "Giant", 6, 6), creature(cardID(6), 1, "Giant", 6, 6)}
	checkRollDieBeforeHold(t, onPlanechase(t, holdUpTable(t, shield(cardID(20)), 10, giants...), "{0}"))
}

// data85's 8085104, turn 38: `hold for an opponent's turn: Cast
// Crackling Spellslinger` passed with the {0} die on offer.
func TestFreePlanarDieBeforeAHeldFlashCreature(t *testing.T) {
	checkRollDieBeforeHold(t, onPlanechase(t, flashTable(t, commando(cardID(20)), 0, "postcombat_main"), "{0}"))
}

// #6519 still holds: a second roll, at {1}, is never taken, hold or no.
func TestPaidPlanarDieIsNotRolledBeforeAHold(t *testing.T) {
	in := onPlanechase(t, flashTable(t, commando(cardID(20)), 0, "postcombat_main"), "{1}")
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Fatalf("chose %q (%q), want the hold's pass: a {1} roll is never taken", got, d.Reason)
	}
}
