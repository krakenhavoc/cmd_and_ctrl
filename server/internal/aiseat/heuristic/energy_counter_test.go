package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// energy_counter_test.go is #6809's Bristling Hydra: "Pay {E}{E}{E}: Put
// a +1/+1 counter on this creature. It gains hexproof until end of turn."
// was offered 598 times in 320 games and never taken.

const hydraLabel = "Pay {E}{E}{E}: Put a +1/+1 counter on this creature. It gains hexproof until end of turn."

func bristlingHydra(id string, counters bool) protocol.CardView {
	c := creature(id, 0, "Bristling Hydra", 4, 3)
	c.ManaCost = "{2}{G}{G}"
	pv := &protocol.PurposeView{Answers: &[]string{"pump", "protect"}}
	if counters {
		pv.SourceCounters = 1
	}
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: hydraLabel, EnergyCost: 3, Purpose: pv}}
	return c
}

// hydraBoard is seat 0 with the Hydra and `energy` energy in `step` of
// seat `active`'s turn.
func hydraBoard(t *testing.T, energy, active int, step string, counters bool) aiseat.Input {
	t.Helper()
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(append(swamps(4, 40), bristlingHydra(cardID(1), counters))...), withTurn(6, active, step))
	v.Seats[0].Energy = energy
	v.Turn.PriorityHolder = 0
	m := activateMove(t, 0, cardID(1), "Bristling Hydra: "+hydraLabel, &legal.MoveCost{Energy: 3})
	return input(0, v, passMove(0), m)
}

// In its own main phase, with energy the deck has no other use for, the
// Hydra grows: the counter stays.
func TestBristlingHydraSpendsItsEnergyOnACounter(t *testing.T) {
	in := hydraBoard(t, 3, 0, "precombat_main", true)
	d := decide(t, heuristic.New(), in)
	t.Logf("counter %.2f, chose %q (%s)", rankValue(t, heuristic.New(), in, in.Moves[1].Label), in.Moves[d.Index].Label, d.Reason)
	if d.Index != 1 {
		t.Errorf("the heuristic chose %q (%s), want the counter", in.Moves[d.Index].Label, d.Reason)
	}
}

// With the switch off, or a row that does not declare its counter, the
// Hydra keeps the flat price and passes, as in the 320 games; and the
// baseline passes.
func TestBristlingHydraKeepsTheFlatPriceWithoutTheSwitch(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	cfg.PriceUntappedSourceCounters = false
	in := hydraBoard(t, 3, 0, "precombat_main", true)
	if d := decide(t, heuristic.NewWithConfig(cfg), in); d.Index != 0 {
		t.Errorf("switch off: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	if d := decide(t, baseline(), in); d.Index != 0 {
		t.Errorf("baseline: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
	in = hydraBoard(t, 3, 0, "precombat_main", false)
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("no declared counter: chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
}

// On an opponent's turn with nothing at the Hydra the counter waits: the
// instant bar is above it, and the energy may still buy hexproof.
func TestBristlingHydraWaitsOnAnOpponentsTurn(t *testing.T) {
	in := hydraBoard(t, 3, 1, "precombat_main", true)
	if d := decide(t, heuristic.New(), in); d.Index != 0 {
		t.Errorf("chose %q (%s), want a pass", in.Moves[d.Index].Label, d.Reason)
	}
}
