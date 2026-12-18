package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// engines7_rows_test.go: activated rows #6665 and #6809 found unused.
// Outlast is #6665's Abzan Falconer: "Outlast {W} ({W}, {T}: Put a +1/+1
// counter on this creature. Outlast only as a sorcery.)" was offered in 6 seat-games and never used, priced at the flat activation
// less the tapped blocker (0.20).

const outlastLabel = "Outlast {W} ({W}, {T}: Put a +1/+1 counter on this creature. Outlast only as a sorcery.)"

func abzanFalconer(id string, counters bool) protocol.CardView {
	c := creature(id, 0, "Abzan Falconer", 2, 3)
	c.ManaCost = "{2}{W}"
	pv := &protocol.PurposeView{}
	if counters {
		pv.SourceCounters = 1
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: outlastLabel, TapCost: true, ManaCost: "{W}", SorcerySpeed: true, Purpose: pv}}
	return c
}

// falconerBoard is seat 0 with the Falconer and four lands in `step` of
// its own turn.
func falconerBoard(t *testing.T, step string, counters bool) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(swamps(4, 40), abzanFalconer(cardID(1), counters))...), withTurn(6, 0, step))
	v.Turn.PriorityHolder = 0
	m := activateMove(t, 0, cardID(1), "Abzan Falconer: "+outlastLabel, nil)
	return input(0, v, passMove(0), m)
}

// After combat, with the mana spare, the Falconer outlasts: the counter
// stays, and there is no later window in which the tap would be free.
func TestOutlastPutsItsCounterAfterCombat(t *testing.T) {
	in := falconerBoard(t, "postcombat_main", true)
	d := decide(t, heuristic.New(), in)
	t.Logf("outlast %.2f, chose %q (%s)", rankValue(t, heuristic.New(), in, in.Moves[1].Label), in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("the heuristic chose %q (%s), want outlast", in.Moves[d.Index].Label, d.Reason)
	}
}

// With the switch off, or a row that does not declare its counter, the
// row keeps the flat price and passes, as in #6665's sweep; and the
// baseline passes.
func TestOutlastKeepsTheFlatPriceWithoutTheSwitch(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.PriceSorcerySourceCounters = false
	in := falconerBoard(t, "postcombat_main", true)
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	if d := decide(t, baseline(), in); d.Index != 0 {
		t.Errorf("baseline: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	in = falconerBoard(t, "postcombat_main", false)
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("no declared counter: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
}

// #6809: Aftermath Analyst's "{3}{G}, Sacrifice this creature: Return all
// land cards from your graveyard to the battlefield tapped" with three
// lands milled is three lands, worth the 2/2 it sacrifices; with none it
// is below passing.
func TestAftermathAnalystReturnsTheMilledLands(t *testing.T) {
	const label = "{3}{G}, Sacrifice this creature: Return all land cards from your graveyard to the battlefield tapped."
	analyst := creature(cardID(1), 0, "Aftermath Analyst", 1, 3)
	analyst.ManaCost = "{1}{G}"
	analyst.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: label, ManaCost: "{3}{G}", SacrificeSelf: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, LandsFromGraveyard: true}}}
	board := func(gy ...protocol.CardView) aiseat.Input {
		v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(gy...)), newSeat(1), newSeat(2), newSeat(3)},
			withBattlefield(append(forests(4, 40), analyst)...), withTurn(6, 0, "postcombat_main"))
		v.Turn.PriorityHolder = 0
		return input(0, v, passMove(0), activateMove(t, 0, cardID(1), "Aftermath Analyst: "+label, nil))
	}
	in := board(forests(3, 60)...)
	d := decide(t, heuristic.New(), in)
	t.Logf("three lands %.2f, chose %q (%s)", rankValue(t, heuristic.New(), in, in.Moves[1].Label), in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("three lands in the graveyard: chose %q (%s), want the return", in.Moves[d.Index].Label, d.Reason)
	}
	cfg := heuristic.DefaultConfig()
	cfg.PriceGraveyardLands = false
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	in = board()
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("no land in the graveyard: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
}
