package heuristic_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// probeBoard is tap22's seed 7560204, turn 1 (#7495): 40 life, one
// Island, Gitaxian Probe and Ascendant Spirit in hand. Probe is offered
// paid with the Island and paid with 2 life. The cards are stand-ins
// priced as tap22's were: Probe (here two draws) above the one-drop (a
// vanilla 2/1), and both above 2 life at 40.
func probeBoard(t *testing.T, life int) aiseat.Input {
	t.Helper()
	probe := protocol.CardView{InstanceID: cardID(10), Name: "Gitaxian Probe", Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{U/P}", KnownByYou: true, Purpose: &protocol.PurposeView{Draws: 2}}
	spirit := creature(cardID(11), 0, "Ascendant Spirit", 2, 1)
	spirit.TypeLine, spirit.ManaCost = "Snow Creature — Spirit", "{U}"
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withHand(probe, spirit)), newSeat(1)},
		withTurn(1, 0, "precombat_main"),
		withBattlefield(planIsland(cardID(1))),
	)
	life2 := stampedCast(t, cardID(10), "Cast Gitaxian Probe paying 2 life instead of mana", "{0}")
	life2.Cost.Life, life2.Cost.PhyrexianLife = 2, 2
	var params map[string]any
	if err := json.Unmarshal(life2.Params, &params); err != nil {
		t.Fatal(err)
	}
	params["phyrexian_life"] = 1
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatal(err)
	}
	life2.Params = raw
	return input(0, v,
		passMove(0),
		stampedCast(t, cardID(10), "Cast Gitaxian Probe", "{U}"),
		life2,
		stampedCast(t, cardID(11), "Cast Ascendant Spirit", "{U}"),
	)
}

func decidePhyrexian(t *testing.T, in aiseat.Input, on bool) (aiseat.Decision, []aiseat.PlanMember) {
	t.Helper()
	cfg := heuristic.DefaultConfig()
	cfg.PlanPhyrexianLife = on
	d, tr, err := heuristic.NewWithConfig(cfg).DecideTraced(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	return d, tr.Plan
}

// TestPlanPaysPhyrexianLifeForTheOneDrop: at 40 life the plan pays
// Probe's {U/P} with 2 life and casts Ascendant Spirit with the Island.
// With PlanPhyrexianLife off the Island pays for Probe or the Spirit,
// and the other waits.
func TestPlanPaysPhyrexianLifeForTheOneDrop(t *testing.T) {
	in := probeBoard(t, 40)
	off, _ := decidePhyrexian(t, in, false)
	if got := moveLabel(in, off); got == "Cast Gitaxian Probe paying 2 life instead of mana" {
		t.Fatalf("with the switch off the bot already pays life (%s); this board no longer shows the problem", off.Reason)
	}
	on, plan := decidePhyrexian(t, in, true)
	if got := moveLabel(in, on); got != "Cast Gitaxian Probe paying 2 life instead of mana" {
		t.Errorf("the bot chose %q (%s), want Probe paid with life", got, on.Reason)
	}
	if len(plan) != 2 || plan[1].Label != "Cast Ascendant Spirit" {
		t.Errorf("trace plan = %+v, want Probe for life then Ascendant Spirit", plan)
	}
}

// TestPlanKeepsPhyrexianLifeAboveTheFloor: at 11 life, 2 life would take
// the bot under phyrexianLifeFloor, so the plan does not pay it.
func TestPlanKeepsPhyrexianLifeAboveTheFloor(t *testing.T) {
	in := probeBoard(t, 11)
	on, _ := decidePhyrexian(t, in, true)
	if got := moveLabel(in, on); got == "Cast Gitaxian Probe paying 2 life instead of mana" {
		t.Errorf("at 11 life the bot paid 2 for Probe (%s)", on.Reason)
	}
}

// TestPlanPhyrexianLifeNeedsASecondSpell: with nothing else to cast,
// the Island pays for Probe, as before.
func TestPlanPhyrexianLifeNeedsASecondSpell(t *testing.T) {
	in := probeBoard(t, 40)
	var moves []legal.Move
	for _, m := range in.Moves {
		if m.Label != "Cast Ascendant Spirit" {
			moves = append(moves, m)
		}
	}
	in.Moves = moves
	on, _ := decidePhyrexian(t, in, true)
	if got := moveLabel(in, on); got != "Cast Gitaxian Probe" {
		t.Errorf("alone, the bot chose %q (%s), want Probe paid with the Island", got, on.Reason)
	}
}
