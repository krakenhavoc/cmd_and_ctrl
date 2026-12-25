package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_up_to_test.go covers Config.UntapPicksSkipUntapped (#7627): a
// row that declares UntapsTargets does nothing to a pick that is already
// untapped.

const seekerRow = "+1: Untap up to two target artifacts."

// seekerRanks prices Tezzeret the Seeker's +1 with no pick, at a tapped
// Sol Ring, at an untapped Thought Vessel, and at the Vessel and an
// untapped Skullclamp (bot68, seed 6810002, turn 16), in seat 0's main
// phase. It returns the four values in that order.
func seekerRanks(t *testing.T, cfg heuristic.Config, declared bool) [4]float64 {
	t.Helper()
	row := protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: seekerRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(1)}
	if declared {
		row.Purpose = &protocol.PurposeView{UntapsTargets: true}
	}
	w := walker(cardID(1), 5, row)
	w.Name = "Tezzeret the Seeker"
	ring := tappedCard(artifact(cardID(2), 0, "Sol Ring"))
	vessel := artifact(cardID(3), 0, "Thought Vessel")
	clamp := artifact(cardID(4), 0, "Skullclamp")
	moves := []legal.Move{passMove(0),
		loyaltyMove(t, w, 0, 1, "Tezzeret +1"),
		loyaltyMove(t, w, 0, 1, "Tezzeret +1 targeting Sol Ring", cardTarget(ring.InstanceID)),
		loyaltyMove(t, w, 0, 1, "Tezzeret +1 targeting Thought Vessel", cardTarget(vessel.InstanceID)),
		loyaltyMove(t, w, 0, 1, "Tezzeret +1 targeting Thought Vessel, Skullclamp", cardTarget(vessel.InstanceID), cardTarget(clamp.InstanceID)),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(w, ring, vessel, clamp), withTurn(7, 0, "precombat_main"))
	in := input(0, v, moves...)
	var out [4]float64
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if r.Index >= 1 && r.Index <= 4 {
			out[r.Index-1] = r.Value
		}
	}
	return out
}

func untapUpToOff() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.UntapPicksSkipUntapped = false
	return c
}

// bot68 (seed 6810002, turn 16): the untapped Vessel and Skullclamp were
// priced over the tapped Sol Ring. With the switch an untapped pick adds
// nothing, so the Sol Ring wins and the untapped picks are priced as no
// pick; switched off the two untapped picks win, as on develop.
func TestSeekerUntapsTheTappedSolRing(t *testing.T) {
	on := seekerRanks(t, heuristic.DefaultConfig(), true)
	if !(on[1] > on[2] && on[1] > on[3]) {
		t.Errorf("switch on: none %.2f, Sol Ring %.2f, Vessel %.2f, Vessel+Clamp %.2f; want Sol Ring first", on[0], on[1], on[2], on[3])
	}
	if on[2] != on[0] || on[3] != on[0] {
		t.Errorf("switch on: untapped picks %.2f, %.2f; want the no-pick price %.2f", on[2], on[3], on[0])
	}
	off := seekerRanks(t, untapUpToOff(), true)
	if off[3] <= off[1] {
		t.Errorf("switch off: Vessel+Clamp %.2f, Sol Ring %.2f; want the old order, untapped picks first", off[3], off[1])
	}
}

// Guard: a row that does not declare UntapsTargets is priced as before.
func TestAnUndeclaredUntapRowKeepsItsPicks(t *testing.T) {
	on := seekerRanks(t, heuristic.DefaultConfig(), false)
	off := seekerRanks(t, untapUpToOff(), false)
	if on != off {
		t.Errorf("undeclared row: %v on, %v off; want the same prices", on, off)
	}
}

func TestUntapPicksSkipUntappedIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().UntapPicksSkipUntapped {
		t.Error("DefaultConfig: UntapPicksSkipUntapped off")
	}
	if heuristic.BaselineConfig().UntapPicksSkipUntapped {
		t.Error("BaselineConfig: UntapPicksSkipUntapped on")
	}
}
