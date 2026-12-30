package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// adapt_clause_test.go — #8001: an adapt row whose label goes on after
// "Adapt N." (Pteramander's cost reduction) declares Purpose.Adapt and
// is read as adapt.

const pteramanderAdapt = "{7}{U}: Adapt 4. This ability costs {1} less to activate for each instant and sorcery card in your graveyard."

// pteramanderBoard is bot77's seed 7700202, otc-quick-draw's precombat
// main in rounds 8 and 9, cut down: Pteramander with or without its four
// counters, and a 2/2 in hand that the mana pays for beside the adapt's
// reduced {U} only once.
func pteramanderBoard(t *testing.T, counters int) aiseat.Input {
	t.Helper()
	ptera := creature(cardID(1), 0, "Pteramander", 1, 1)
	ptera.ManaCost = "{U}"
	if counters > 0 {
		ptera.Counters = map[string]int{"+1/+1": counters}
		ptera.Power, ptera.Toughness = 1+counters, 1+counters
	}
	ptera.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: pteramanderAdapt, ManaCost: "{7}{U}",
		Purpose: &protocol.PurposeView{SourceCounters: 4, Adapt: 4, Answers: &[]string{"pump"}}}}
	bear := handCreature(cardID(20), 0, "{1}{U}")
	bear.Power, bear.Toughness = 2, 2
	v := newView([]protocol.PlayerView{newSeat(0, withHand(bear)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(islands(2), ptera)...), withTurn(9, 0, "precombat_main"))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0),
		activateMove(t, 0, cardID(1), "Pteramander: "+pteramanderAdapt, &legal.MoveCost{Mana: "{1}{U}"}),
		castMove(t, 0, cardID(20), "Cast "+bear.Name))
}

func TestPteramanderAdaptIsReadAsAdapt(t *testing.T) {
	off := heuristic.DefaultConfig()
	off.AdaptReadsCostClause = false
	// #10204 (sink_over_line.go, under KillSinkFirst) takes the same sink first: off too.
	off.KillSinkFirst = false

	// With its four counters on, the adapt puts none (CR 701.46a).
	in := pteramanderBoard(t, 4)
	on := rankValue(t, heuristic.New(), in, in.Moves[1].Label)
	was := rankValue(t, heuristic.NewWithConfig(off), in, in.Moves[1].Label)
	t.Logf("adapted: adapt %.2f with the switch, %.2f without", on, was)
	if on > 0 {
		t.Errorf("adapted: the adapt is priced %.2f, want below passing", on)
	}
	if was <= 0 {
		t.Errorf("switch off: the adapt is priced %.2f; the test no longer shows #8001", was)
	}

	// Without counters it is a one-shot, not a sink taken after the cast.
	in = pteramanderBoard(t, 0)
	d := decide(t, heuristic.New(), in)
	t.Logf("no counters: chose %q (%s)", in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("no counters: chose %q (%s), want the adapt", in.Moves[d.Index].Label, d.Reason)
	}
	if d := decide(t, heuristic.NewWithConfig(off), in); d.Index == 1 {
		t.Errorf("switch off: chose the adapt (%s); the test no longer shows #8001", d.Reason)
	}
}

// The plain row is read as before with the switch off.
func TestPlainAdaptRowUnchangedByCostClause(t *testing.T) {
	const label = "{3}{G}{G}: Adapt 3"
	druid := creature(cardID(1), 0, "Incubation Druid", 0, 2)
	druid.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, ManaCost: "{3}{G}{G}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}}}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(forests(5, 40), druid)...), withTurn(6, 0, "postcombat_main"))
	v.Turn.PriorityHolder = 0
	in := input(0, v, passMove(0), activateMove(t, 0, cardID(1), "Incubation Druid: "+label, nil))
	off := heuristic.DefaultConfig()
	off.AdaptReadsCostClause = false
	a, b := rankValue(t, heuristic.New(), in, in.Moves[1].Label), rankValue(t, heuristic.NewWithConfig(off), in, in.Moves[1].Label)
	if a != b {
		t.Errorf("Incubation Druid's adapt: %.2f with the switch, %.2f without", a, b)
	}
}
