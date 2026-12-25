package heuristic

import (
	"math"
	"testing"
)

// The death term is the chance the seats that swing at the bot kill it
// together (#8135): at 29 life none of 22, 8 and 4 kills alone, the first
// two do together, and sets of three are not counted (crackGangMax).
func TestCrackDeathChanceIsTheDogpile(t *testing.T) {
	r := crackRead{life: 29, budget: 10, swings: []crackSwing{{lost: 22}, {lost: 8}, {lost: 4}}}
	if got := crackDeathChance(r, []float64{0.5, 0.5, 0.5}); math.Abs(got-0.125) > 1e-9 {
		t.Fatalf("death chance %.4f, want 0.125 (the first two swing, the third doesn't)", got)
	}
	third := 1.0 / 3
	if got := crackDeathChance(r, []float64{third, third, third}); math.Abs(got-2.0/27) > 1e-9 {
		t.Fatalf("death chance %.4f, want 2/27", got)
	}
	r.swings[1].lost = 3
	if got := crackDeathChance(r, []float64{0.5, 0.5, 0.5}); got != 0 {
		t.Fatalf("death chance %.4f, want 0: only all three together kill", got)
	}
	// A seat that kills alone is dead at its own chance, unless all three
	// swing (a set crackGangMax leaves out): 0.4 × (1 − 0.25).
	r.swings[0].lost = 29
	if got := crackDeathChance(r, []float64{0.4, 0.5, 0.5}); math.Abs(got-0.3) > 1e-9 {
		t.Fatalf("death chance %.4f, want 0.3", got)
	}
	// Poison adds up the same way.
	r = crackRead{life: 29, budget: 10, swings: []crackSwing{{poison: 6}, {poison: 4}}}
	if got := crackDeathChance(r, []float64{0.5, 0.5}); math.Abs(got-0.25) > 1e-9 {
		t.Fatalf("poison death chance %.4f, want 0.25", got)
	}
}

func TestCrackFocusChanceFitsTheAudit(t *testing.T) {
	st := &state{opps: []*SeatEval{{ID: "a"}, {ID: "b"}, {ID: "c"}}}
	if got := st.crackFocusChance(nil, false); math.Abs(got-1.0/3) > 1e-9 {
		t.Fatalf("no signal: %.4f, want 1/3", got)
	}
	if got := st.crackFocusChance(nil, true); math.Abs(got-0.5) > 1e-9 {
		t.Fatalf("lowest seat: %.4f, want 0.5", got)
	}
}
