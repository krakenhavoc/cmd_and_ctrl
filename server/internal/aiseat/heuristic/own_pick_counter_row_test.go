package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_pick_counter_row_test.go is Config.OwnPickCounterRow (#10065,
// bot317's seed 31700102 round 8, seq 875): Wickerbough Elder's "{G},
// Remove a -1/-1 counter from this creature: Destroy target artifact or
// enchantment." does not destroy the team's own mana rock for the counter
// its cost removes.

func noOwnPickCounterRow() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.OwnPickCounterRow = false
	return heuristic.NewWithConfig(c)
}

// wickerboughTable is the window cut down: the bot's Wickerbough Elder (a 3/3
// with its -1/-1 counter), its own Gruul Signet and Treasure, and, with
// rival, an opponent's Sol Ring.
func wickerboughTable(t *testing.T, rival bool) aiseat.Input {
	t.Helper()
	elder := creature(cardID(1), 0, "Wickerbough Elder", 3, 3)
	elder.ManaCost = "{3}{G}"
	elder.Counters = map[string]int{"-1/-1": 1}
	elder.ActivatedAbilities = []protocol.ActivatedAbilityView{destroyRow(elderRow, "{G}", "-1/-1")}
	signet := artifact(cardID(2), 0, "Gruul Signet")
	signet.ManaAbilities = []protocol.ManaAbilityView{{Index: 0, TapCost: true, ManaCost: "{1}", Produced: "{R}{G}"}}
	tr := treasure(cardID(3), 0)
	bf := append([]protocol.CardView{elder, signet, tr}, manaLands(3, 0, 100)...)
	moves := []legal.Move{passMove(0),
		destroyMove(t, elder, "-1/-1", signet.InstanceID),
		destroyMove(t, elder, "-1/-1", tr.InstanceID)}
	if rival {
		ring := artifact(cardID(20), 1, "Sol Ring")
		bf = append(bf, ring)
		moves = append(moves, destroyMove(t, elder, "-1/-1", ring.InstanceID))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(bf...), withTurn(8, 0, "precombat_main"))
	return input(0, v, moves...)
}

func TestWickerboughDoesNotDestroyItsOwnRockForTheCounter(t *testing.T) {
	in := wickerboughTable(t, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("with only its own Signet and Treasure on offer chose %q, want to pass", got)
	}
	if got := chose(t, in, decide(t, noOwnPickCounterRow(), in)); got == "Pass priority" {
		t.Errorf("with OwnPickCounterRow off the heuristic passed too; the test shows nothing")
	}
}

func TestWickerboughStillDestroysAnOpponentsRock(t *testing.T) {
	in := wickerboughTable(t, true)
	d := decide(t, heuristic.New(), in)
	if d.Index != 3 {
		t.Errorf("with an opponent's Sol Ring on offer chose %q, want the Sol Ring", chose(t, in, d))
	}
}

func TestOwnPickCounterRowIsOffInTheBaseline(t *testing.T) {
	if heuristic.BaselineConfig().OwnPickCounterRow || !heuristic.DefaultConfig().OwnPickCounterRow {
		t.Error("OwnPickCounterRow must be on in DefaultConfig and off in BaselineConfig")
	}
}
