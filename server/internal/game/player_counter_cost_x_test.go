package game

import "testing"

// S9-06 (#6479): "Pay X <counter>" folds the announced X into the spend,
// and the ceiling is what the player has less the printed part.
func TestPlayerCounterCostAtXAndCeiling(t *testing.T) {
	c := &PlayerCounterCost{Counter: "acorn", X: true}
	if got := PlayerCounterCostAtX(c, 3); got.N != -3 || got.X {
		t.Fatalf("at X=3: %+v, want N=-3 and no X", got)
	}
	if got := PlayerCounterCostAtX(c, 0); got.N != 0 {
		t.Fatalf("at X=0: %+v, want N=0", got)
	}
	fixed := &PlayerCounterCost{Counter: "spark", N: -2}
	if got := PlayerCounterCostAtX(fixed, 5); got != fixed {
		t.Fatal("a cost with no X changed with X")
	}
	p := &Player{Counters: map[string]int{"acorn": 4}}
	if got := PlayerCounterXCeiling(p, c); got != 4 {
		t.Fatalf("ceiling %d, want 4", got)
	}
	if got := PlayerCounterXCeiling(p, &PlayerCounterCost{Counter: "acorn", N: -5, X: true}); got != -1 {
		t.Fatalf("ceiling short of the printed part %d, want -1", got)
	}
	if got := PlayerCounterXCeiling(p, fixed); got != -1 {
		t.Fatalf("ceiling of a cost with no X %d, want -1", got)
	}
	if !(AbilityCost{PlayerCounter: c}).DemandsX() {
		t.Fatal("Pay X {A} does not demand X")
	}
	if err := PlayerCounterShortfall(p, PlayerCounterCostAtX(c, 5)); err == nil {
		t.Fatal("X=5 with 4 acorns was not short")
	}
}
