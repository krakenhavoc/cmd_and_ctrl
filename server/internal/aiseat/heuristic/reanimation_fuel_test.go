package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// reanimation_fuel_test.go — #7899: a creature card the bot can bring
// back is dearer escape fuel than a spent sorcery.

// policyFuelPrices is fuelPrices for a given policy.
func policyFuelPrices(t *testing.T, p *heuristic.Policy, v protocol.GameView, ids ...string) map[string]float64 {
	t.Helper()
	order := any(p).(aiseat.CostFuelPricer).CostFuelPrice(aiseat.Input{View: v, Seat: seatID(0)})
	out := map[string]float64{}
	for _, id := range ids {
		out[id] = order(legal.TargetCandidate{ID: uuid.MustParse(id)})
	}
	return out
}

// bot66's seed 6600405 T9, cut down: Woe Strider escapes over a
// graveyard holding Accursed Marauder and Altar's Reap, with Reanimate
// in hand. The creature card is the one to keep.
func TestEscapeKeepsTheReanimationTarget(t *testing.T) {
	const (
		idMarauder = "20000000-0000-0000-0000-000000000001"
		idReap     = "20000000-0000-0000-0000-000000000002"
	)
	yard := withGraveyard(
		graveyardCardView(idMarauder, 0, "Accursed Marauder", "Creature — Zombie Warrior", "{2}{B}"),
		graveyardCardView(idReap, 0, "Altar's Reap", "Instant", "{1}{B}"),
	)
	reanimate := sorcery(cardID(21), 0, "Reanimate", "{B}", reanimateBack)

	v := newView([]protocol.PlayerView{newSeat(0, yard, withHand(reanimate)), newSeat(1)})
	on := policyFuelPrices(t, heuristic.New(), v, idMarauder, idReap)
	if !(on[idReap] < on[idMarauder]) {
		t.Errorf("with Reanimate in hand, Altar's Reap (%.2f) must be cheaper fuel than Accursed Marauder (%.2f)", on[idReap], on[idMarauder])
	}
	off := policyFuelPrices(t, withConfig(func(c *heuristic.Config) { c.FuelKeepsReanimationTargets = false }), v, idMarauder, idReap)
	if off[idReap] != off[idMarauder] {
		t.Errorf("with the switch off the two are both idle fuel, as before: got %.2f and %.2f", off[idReap], off[idMarauder])
	}

	// With nothing in sight that reanimates (the audit's own windows: the
	// deck's reanimation still in the library), the creature card is still
	// the one to keep, by less.
	v = newView([]protocol.PlayerView{newSeat(0, yard), newSeat(1)})
	later := policyFuelPrices(t, heuristic.New(), v, idMarauder, idReap)
	if !(later[idReap] < later[idMarauder] && later[idMarauder] < on[idMarauder]) {
		t.Errorf("with no way back in sight, Accursed Marauder (%.2f) must still cost more than Altar's Reap (%.2f), and less than with Reanimate in hand (%.2f)",
			later[idMarauder], later[idReap], on[idMarauder])
	}

	// An opponent's creature card is not the bot's plan.
	const idTheirs = "20000000-0000-0000-0000-000000000003"
	v = newView([]protocol.PlayerView{newSeat(0, yard, withHand(reanimate)),
		newSeat(1, withGraveyard(graveyardCardView(idTheirs, 1, "Accursed Marauder", "Creature — Zombie Warrior", "{2}{B}")))})
	theirs := policyFuelPrices(t, heuristic.New(), v, idTheirs, idReap)
	if theirs[idTheirs] > theirs[idReap] {
		t.Errorf("an opponent's creature card (%.2f) is no dearer than a spent sorcery (%.2f)", theirs[idTheirs], theirs[idReap])
	}
}
