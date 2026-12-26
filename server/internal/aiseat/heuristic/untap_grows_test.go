package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// untap_grows_test.go covers Config.UntapRowsNeedEffect (#7627):
// Tezzeret, Cruel Captain's 0 untaps its pick and grows an artifact
// creature, so an untapped pick that is not an artifact creature gains
// nothing, and an activation that names only such picks does nothing.

const (
	cruelZeroRow  = "0: Untap target artifact or creature. If it's an artifact creature, put a +1/+1 counter on it."
	cruelTutorRow = "−3: Search your library for an artifact card with mana value 1 or less, reveal it, put it into your hand, then shuffle."
)

// cruelRanks prices Tezzeret, Cruel Captain's 0 at an untapped Atraxa
// (data69, seed 9969201, turns 16 and 17), at a tapped Sol Ring, at an
// untapped and at a tapped Palladium Myr, and passing, in seat 0's main
// phase. It returns the values in that order.
func cruelRanks(t *testing.T, cfg heuristic.Config, declared bool) [5]float64 {
	t.Helper()
	zero := protocol.ActivatedAbilityView{Index: 0, Ref: "own:0", Label: cruelZeroRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(0)}
	if declared {
		zero.Purpose = &protocol.PurposeView{UntapsTargets: true, UntapGrowsArtifactCreature: true}
	}
	tutor := protocol.ActivatedAbilityView{Index: 1, Ref: "own:1", Label: cruelTutorRow, SorcerySpeed: true, LoyaltyCost: loyaltyp(-3)}
	w := walker(cardID(1), 5, zero, tutor)
	w.Name = "Tezzeret, Cruel Captain"
	atraxa := creature(cardID(2), 0, "Atraxa, Praetors' Voice", 4, 4)
	ring := tappedCard(artifact(cardID(3), 0, "Sol Ring"))
	myr := creature(cardID(4), 0, "Palladium Myr", 2, 2)
	myr.TypeLine = "Artifact Creature — Myr"
	tmyr := tappedCard(myr)
	tmyr.InstanceID = cardID(5)
	moves := []legal.Move{passMove(0),
		loyaltyMove(t, w, 0, 0, "Tezzeret 0 targeting Atraxa", cardTarget(atraxa.InstanceID)),
		loyaltyMove(t, w, 0, 0, "Tezzeret 0 targeting Sol Ring", cardTarget(ring.InstanceID)),
		loyaltyMove(t, w, 0, 0, "Tezzeret 0 targeting Palladium Myr", cardTarget(myr.InstanceID)),
		loyaltyMove(t, w, 0, 0, "Tezzeret 0 targeting tapped Palladium Myr", cardTarget(tmyr.InstanceID)),
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(w, atraxa, ring, myr, tmyr), withTurn(9, 0, "precombat_main"))
	in := input(0, v, moves...)
	var out [5]float64
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		switch {
		case r.Index >= 1 && r.Index <= 4:
			out[r.Index-1] = r.Value
		case r.Index == 0:
			out[4] = r.Value
		}
	}
	return out
}

func untapEffectOff() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.UntapRowsNeedEffect = false
	return c
}

// data69: the 0 at an untapped, non-artifact Atraxa was priced as high as
// any pick, and over passing. With the switch it is below passing; a
// tapped pick and an untapped artifact creature, which gains the counter,
// keep their price. Off, every pick is priced the same, as on develop.
func TestCruelCaptainDoesNotUntapAnUntappedAtraxa(t *testing.T) {
	on := cruelRanks(t, heuristic.DefaultConfig(), true)
	if !(on[0] < on[4]) {
		t.Errorf("switch on: Atraxa %.2f, pass %.2f; want Atraxa below passing", on[0], on[4])
	}
	for i, name := range []string{"Sol Ring", "untapped Myr", "tapped Myr"} {
		if on[i+1] <= on[4] {
			t.Errorf("switch on: %s %.2f, pass %.2f; want it over passing", name, on[i+1], on[4])
		}
	}
	off := cruelRanks(t, untapEffectOff(), true)
	if !(off[0] > off[4]) || off[0] != off[1] {
		t.Errorf("switch off: Atraxa %.2f, Sol Ring %.2f, pass %.2f; want the old flat price over passing", off[0], off[1], off[4])
	}
}

// Guard: an untap row with no growth declared (Tezzeret the Seeker's
// +1) is priced as before, and an undeclared row is untouched.
func TestUntapRowsNeedEffectKeepsOtherRows(t *testing.T) {
	if on, off := seekerRanks(t, heuristic.DefaultConfig(), true), seekerRanks(t, untapEffectOff(), true); on != off {
		t.Errorf("Seeker's +1: %v on, %v off; want the same prices", on, off)
	}
	if on, off := cruelRanks(t, heuristic.DefaultConfig(), false), cruelRanks(t, untapEffectOff(), false); on != off {
		t.Errorf("undeclared 0: %v on, %v off; want the same prices", on, off)
	}
}

func TestUntapRowsNeedEffectIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().UntapRowsNeedEffect {
		t.Error("DefaultConfig: UntapRowsNeedEffect off")
	}
	if heuristic.BaselineConfig().UntapRowsNeedEffect {
		t.Error("BaselineConfig: UntapRowsNeedEffect on")
	}
}
