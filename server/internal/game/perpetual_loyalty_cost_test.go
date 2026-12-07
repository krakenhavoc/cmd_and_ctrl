package game

import "testing"

// S8-31: the perpetual loyalty-cost addition combines with the loyalty
// symbol (CR 606.5), and a later perpetual loss of all abilities takes it.
func TestPerpetualLoyaltyCostAddCombinesAndIsLostWithAbilities(t *testing.T) {
	if !PerpetualModKindAllowed(ModPerpetualLoyaltyCostAdd) {
		t.Fatal("the loyalty-cost addition is not a perpetual kind")
	}
	c := Card{Perpetual: []PerpetualMod{{Mod: PerpetualLoyaltyCostAddMod(1), Timestamp: 1}}}
	if got := perpetualLoyaltyCostAdd(c); got != 1 {
		t.Fatalf("addition %d, want 1", got)
	}
	c.Perpetual = append(c.Perpetual, PerpetualMod{Mod: Mod{Kind: ModLoseAllAbilities}, Timestamp: 2})
	if got := perpetualLoyaltyCostAdd(c); got != 0 {
		t.Errorf("addition %d after a later loss of all abilities, want 0", got)
	}
	c.Perpetual = append(c.Perpetual, PerpetualMod{Mod: PerpetualLoyaltyCostAddMod(2), Timestamp: 3})
	if got := perpetualLoyaltyCostAdd(c); got != 2 {
		t.Errorf("addition %d for a grant after the loss, want 2", got)
	}
	g := NewGame()
	minusThree := -3
	cost := g.LoyaltyAdjustedCostForEffect(Card{}.Controller, c, AbilityCost{Loyalty: &minusThree})
	if cost.Loyalty == nil || *cost.Loyalty != -1 {
		t.Errorf("a −3 costs %v, want −1", cost.Loyalty)
	}
}
