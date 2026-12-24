package heuristic

import "testing"

// Ephara's Dispersal is {U} at Bello, attacking another seat, and {2}{U}
// anywhere else.
func TestRemovalAnAttackMakesCheapIsNotHeld(t *testing.T) {
	const id, bounce = "judged-e2e0dba4-706-s3", "Cast Ephara's Dispersal targeting Bello, Bard of the Brambles"
	in := loadStrengthPosition(t, id)
	if got := decidedLabel(t, DefaultConfig(), in); got != bounce {
		t.Errorf("chose %q, want %q", got, bounce)
	}
	if got := decidedLabel(t, switchedOff(func(c *Config) { c.DiscountReleasesRemoval = false }), in); got == bounce {
		t.Error("with DiscountReleasesRemoval off the removal was cast; the test shows no difference")
	}
	// Guard: at its full price it is held, as #6596 has it.
	in = loadStrengthPosition(t, id)
	for i := range in.Moves {
		if in.Moves[i].Label == bounce {
			in.Moves[i].Cost.Mana = "{2}{U}"
		}
	}
	if got := decidedLabel(t, DefaultConfig(), in); got == bounce {
		t.Error("cast at full price at a creature attacking another seat, want it held")
	}
}
