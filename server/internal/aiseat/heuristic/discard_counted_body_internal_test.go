package heuristic

import "testing"

// #8378: a counted size is kept at its count, not the 0/0 the view shows.

// TestNecrogoyfDiscardKeepsTheHydra pins judged-d78efe06-1622-s3: turn 9,
// ten lands out, Necrogoyf's discard between Thrill of Possibility and
// Ulvenwald Hydra.
func TestNecrogoyfDiscardKeepsTheHydra(t *testing.T) {
	in := loadStrengthPosition(t, "judged-d78efe06-1622-s3")
	const thrill = "Necrogoyf — discard a card: choose Thrill of Possibility"
	const hydra = "Necrogoyf — discard a card: choose Ulvenwald Hydra"
	if got := chosenLabel(t, DefaultConfig(), in); got != thrill {
		t.Errorf("on: chose %q, want %q", got, thrill)
	}
	off := DefaultConfig()
	off.DiscardKeepsCountedBodies = false
	if got := chosenLabel(t, off, in); got != hydra {
		t.Errorf("off: chose %q, want the old %q", got, hydra)
	}
}

func TestCountedBodyKeepPrice(t *testing.T) {
	in := loadStrengthPosition(t, "judged-d78efe06-1622-s3")
	cfg := DefaultConfig()
	st := NewWithConfig(cfg).newState(in)
	h := handCard(t, st, "Ulvenwald Hydra")
	on := st.keptPermanentValue(cfg, h)
	cfg.DiscardKeepsCountedBodies = false
	off := st.keptPermanentValue(cfg, h)
	if on <= off {
		t.Errorf("Hydra at ten lands: kept at %.2f on, %.2f off; want more on", on, off)
	}
	// A creature whose size the view already gives is unchanged.
	cfg.DiscardKeepsCountedBodies = true
	c := *h
	c.Power, c.Toughness, c.Purpose = 3, 3, nil
	cfg2 := cfg
	cfg2.DiscardKeepsCountedBodies = false
	if a, b := st.keptPermanentValue(cfg, &c), st.keptPermanentValue(cfg2, &c); a != b {
		t.Errorf("a 3/3: %.2f on, %.2f off; want equal", a, b)
	}
}
