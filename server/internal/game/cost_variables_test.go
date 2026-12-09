package game

import (
	"testing"

	"github.com/google/uuid"
)

// cost_variables_test.go — S82 seam S11-08: {Y} and {Z} as cost
// variables that are a spell's target counts.

func TestCostVariablesParse(t *testing.T) {
	for _, tc := range []struct {
		cost      string
		vars      int
		rainbow   bool
		manaValue int
	}{
		{"{X}{Y}{Z}{R}{R}", 2, false, 2},
		{"{Y}{1}", 1, false, 1},
		{"{3}{Z}", 0, true, 4},
	} {
		c, err := ParseCost(tc.cost)
		if err != nil {
			t.Fatalf("%s: %v", tc.cost, err)
		}
		gotRainbow := false
		for _, r := range c.Required {
			gotRainbow = gotRainbow || r.Rainbow
		}
		if c.VarSlots != tc.vars || gotRainbow != tc.rainbow || c.ManaValue() != tc.manaValue {
			t.Errorf("%s: vars %d rainbow %v mv %d, want %d %v %d", tc.cost, c.VarSlots, gotRainbow, c.ManaValue(), tc.vars, tc.rainbow, tc.manaValue)
		}
	}
}

// The count is the targets declared in the first VarSlots clauses, for a
// card that declares it, and nothing for any other card.
func TestVariableTargetCount(t *testing.T) {
	prev := CatalogVariableTargetCounts
	CatalogVariableTargetCounts = func(key string) bool { return key == "nightmare" }
	t.Cleanup(func() { CatalogVariableTargetCounts = prev })
	targets := []TargetRef{
		{Kind: TargetCard, ID: uuid.New(), Slot: 0},
		{Kind: TargetCard, ID: uuid.New(), Slot: 0},
		{Kind: TargetPlayer, ID: uuid.New(), Slot: 1},
		{Kind: TargetPlayer, ID: uuid.New(), Slot: 2},
	}
	c := Card{OracleID: "nightmare", ManaCost: "{X}{Y}{Z}{R}{R}"}
	if got := variableTargetCount(c, targets); got != 3 {
		t.Errorf("count %d, want 3 (two in clause 0, one in clause 1)", got)
	}
	other := Card{OracleID: "other", ManaCost: "{X}{Y}{Z}{R}{R}"}
	if got := variableTargetCount(other, targets); got != 0 {
		t.Errorf("an undeclared card: %d, want 0", got)
	}
}
