package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// adapt_test.go — #6665: an adapt row is priced by its counters.

// Round 13's judged study: Incubation Druid's "{3}{G}{G}: Adapt 3" was
// offered in 249 windows and taken in none. After combat with the mana
// spare and nothing else to do, it adapts; with a +1/+1 counter already
// on it, adapt puts none and it passes.
func TestIncubationDruidAdapts(t *testing.T) {
	const label = "{3}{G}{G}: Adapt 3"
	board := func(counters int) aiseat.Input {
		druid := creature(cardID(1), 0, "Incubation Druid", 0, 2)
		druid.ManaCost = "{1}{G}"
		if counters > 0 {
			druid.Counters = map[string]int{"+1/+1": counters}
			druid.Power, druid.Toughness = counters, 2+counters
		}
		druid.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, ManaCost: "{3}{G}{G}",
			Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}}}}
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(append(forests(5, 40), druid)...), withTurn(6, 0, "postcombat_main"))
		v.Turn.PriorityHolder = 0
		return input(0, v, passMove(0), activateMove(t, 0, cardID(1), "Incubation Druid: "+label, nil))
	}
	in := board(0)
	d := decide(t, heuristic.New(), in)
	t.Logf("no counters %.2f, chose %q (%s)", rankValue(t, heuristic.New(), in, in.Moves[1].Label), in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("no counters: chose %q (%s), want the adapt", in.Moves[d.Index].Label, d.Reason)
	}
	off := heuristic.DefaultConfig()
	off.PriceAdapt = false
	if d := decide(t, heuristic.NewWithConfig(off), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	in = board(3)
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("already adapted: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
}
