package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// loyalty_eot_test.go is #6681's Config.LoyaltyInEndStep (loyalty_eot.go).

const teferiPlus = "Teferi, Master of Time: +1: Draw a card, then discard a card."

// teferiTable is seat 0 with Teferi, Master of Time (loyalty 4) on the
// battlefield, in seat `active`'s `step`, offered its +1 loot.
func teferiTable(t *testing.T, active int, step string) aiseat.Input {
	t.Helper()
	tef := protocol.CardView{
		InstanceID: cardID(1), Name: "Teferi, Master of Time",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Legendary Planeswalker — Teferi", ManaCost: "{2}{U}{U}",
		KnownByYou: true, Counters: map[string]int{"loyalty": 4},
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Ref: "own:0", Label: "+1: Draw a card, then discard a card.",
			Purpose: &protocol.PurposeView{Draws: 1, Discards: 1},
		}},
	}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHandCount(3)), newSeat(1, withHandCount(4)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(tef), withTurn(9, active, step),
	)
	v.Turn.PriorityHolder = 0
	plus := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: teferiPlus, Source: uuid.MustParse(tef.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": tef.InstanceID, "ability_index": 0}),
		Cost:   &legal.MoveCost{Loyalty: 1},
	}
	return input(0, v, passMove(0), plus)
}

// In any opponent's end step the turn's activation is about to be lost,
// and the +1 costs nothing: the bot takes it.
func TestPlusLoyaltyIsUsedInTheEndStep(t *testing.T) {
	for _, active := range []int{1, 3} {
		in := teferiTable(t, active, "end")
		off := heuristic.DefaultConfig()
		off.LoyaltyInEndStep = false
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
			t.Fatalf("seat %d's end step: without the switch the heuristic chose %q: the test shows nothing", active, got)
		}
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != teferiPlus {
			t.Errorf("seat %d's end step: the heuristic chose %q, want the +1", active, got)
		}
	}
}

// Without #8614's switch, earlier in an opponent's turn the bot waits
// for the end step, which the walker may not live to see.
func TestPlusLoyaltyWaitsBeforeTheEndStepWithoutTheSwitch(t *testing.T) {
	in := teferiTable(t, 1, "precombat_main")
	off := heuristic.DefaultConfig()
	off.LoyaltyOnOpponentsTurn = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != "Pass priority" {
		t.Errorf("in seat 1's main phase the heuristic without LoyaltyOnOpponentsTurn chose %q, want to wait for the end step", got)
	}
}

// #8614 (loyalty_eot.go): from an opponent's upkeep on, the +1 is taken
// in the first empty-stack window, so a walker killed in that player's
// main phase or combat has used the turn's activation, and the loyalty
// it added stands in the combat.
func TestPlusLoyaltyIsUsedEarlyOnAnOpponentsTurn(t *testing.T) {
	for _, step := range []string{"upkeep", "draw", "precombat_main", "declare_attackers"} {
		in := teferiTable(t, 2, step)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != teferiPlus {
			t.Errorf("seat 2's %s: the heuristic chose %q, want the +1", step, got)
		}
	}
}

// On the bot's own turn the switch changes nothing: its upkeep still
// waits (its main phase is a sorcery window, where the normal bar
// decides).
func TestPlusLoyaltyWaitsInItsOwnUpkeep(t *testing.T) {
	in := teferiTable(t, 0, "upkeep")
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Pass priority" {
		t.Errorf("in its own upkeep the heuristic chose %q, want to wait", got)
	}
}
