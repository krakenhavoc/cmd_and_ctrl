package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// leftover_wipes_test.go is #9933's Config.LeftoverKeepsWipes.

// leftoverDelugeTable is data148's seed 14810300, round 4, cut down: the
// bot's own second main phase on turn 4, three untapped lands, no
// creatures of its own and Toxic Deluge in hand, cast for X against the
// opposing creatures given.
func leftoverDelugeTable(t *testing.T, x int, opp ...protocol.CardView) (aiseat.Input, string) {
	t.Helper()
	deluge := toxicDeluge(cardID(20))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(39), withHand(deluge)), newSeat(1, withHandCount(7)), newSeat(2, withHandCount(5)), newSeat(3, withHandCount(5))},
		withBattlefield(append(opp, lands(3)...)...),
		withTurn(4, 0, "postcombat_main"),
	)
	v.Turn.PriorityHolder = 0
	m := delugeCast(t, cardID(20), x)
	m.Label = fmt.Sprintf("Cast Toxic Deluge for X=%d", x)
	return input(0, v, passMove(0), m), m.Label
}

func TestLeftoverManaDoesNotSpendAWipe(t *testing.T) {
	// One opposing 4/4 for X=4 prices the wipe at about +0.15: above
	// LeftoverThreshold, below PassThreshold, as the recorded +0.10 was.
	in, label := leftoverDelugeTable(t, 4, creature(cardID(1), 1, "Beast", 4, 4))
	off := heuristic.DefaultConfig()
	off.LeftoverKeepsWipes = false
	d := decide(t, heuristic.NewWithConfig(off), in)
	if got := chose(t, in, d); got != label {
		t.Fatalf("with the switch off chose %q (%q), want %q: the test shows nothing", got, d.Reason, label)
	}
	d = decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != "Pass priority" {
		t.Errorf("chose %q (%q), want the Deluge kept", got, d.Reason)
	}
	if heuristic.BaselineConfig().LeftoverKeepsWipes {
		t.Fatal("baseline must let leftover mana spend a wipe as before")
	}
}

// A wipe worth its price is still cast: the rule only takes away the
// leftover bar.
func TestLeftoverKeepStillWipesABoard(t *testing.T) {
	in, label := leftoverDelugeTable(t, 4, append(bigArmy(1, 3, 1), bigArmy(2, 3, 10)...)...)
	d := decide(t, heuristic.New(), in)
	if got := chose(t, in, d); got != label {
		t.Errorf("chose %q (%q), want %q", got, d.Reason, label)
	}
}
