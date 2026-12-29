package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// walker_team_counters_test.go pins #9918 (bot286): Elspeth, Storm
// Slayer's "0: Put a +1/+1 counter on each creature you control" is
// priced by the creatures it grows (team_counters.go) once its row
// declares TeamCounters, as the catalog now does. Undeclared it was the
// flat 0.50, below her +1 Soldier on any board.

const (
	stormSoldierRow  = "+1: Create a 1/1 white Soldier creature token."
	stormCountersRow = "0: Put a +1/+1 counter on each creature you control. Those creatures gain flying until your next turn."
)

// stormSlayerBoard is the bot's precombat main phase with Elspeth on 5
// beside n of its own 2/2s, against two opponents on 40. declared is
// whether the 0 row declares its TeamCounters.
func stormSlayerBoard(t *testing.T, n int, declared bool) aiseat.Input {
	t.Helper()
	team := &protocol.PurposeView{}
	if declared {
		team.TeamCounters = 1
	}
	w := walker(cardID(1), 5,
		protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: stormSoldierRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(1),
			Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1}},
		protocol.ActivatedAbilityView{Index: 1, Ref: "own:1", Label: stormCountersRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(0),
			Purpose: team})
	w.Name = "Elspeth, Storm Slayer"
	cards := []protocol.CardView{w}
	for i := range n {
		cards = append(cards, creature(cardID(10+i), 0, "Bear", 2, 2))
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(40)), newSeat(2, withLife(40))},
		withBattlefield(cards...), withTurn(9, 0, "precombat_main"))
	return input(0, v, passMove(0),
		loyaltyMove(t, w, 0, 1, stormSoldierRow),
		loyaltyMove(t, w, 1, 0, stormCountersRow))
}

// Six 2/2s: six counters beat one 1/1 Soldier. A counter is priced about
// as a 1/1 is (1.45 against the Soldier's 1.44 beside one creature), so
// from two creatures on the 0 is the better row.
func TestStormSlayerGrowsAWideBoard(t *testing.T) {
	in := stormSlayerBoard(t, 2, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != stormCountersRow {
		t.Errorf("the heuristic chose %q, want the counter on each of two creatures", got)
	}
	in = stormSlayerBoard(t, 6, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != stormCountersRow {
		t.Errorf("the heuristic chose %q, want the counter on each of six creatures", got)
	}
	in = stormSlayerBoard(t, 6, false)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got == stormCountersRow {
		t.Error("with no TeamCounters declared the heuristic took the 0 too; the test no longer shows the difference")
	}
}

// No creature: the 0 grows nothing, and Elspeth makes a Soldier.
func TestStormSlayerMakesASoldierWithNoCreature(t *testing.T) {
	in := stormSlayerBoard(t, 0, true)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != stormSoldierRow {
		t.Errorf("the heuristic chose %q, want the Soldier with no creature to grow", got)
	}
}
