package game

// perpetual_loyalty_cost.go — "it perpetually gains 'Loyalty abilities of
// this planeswalker cost an additional [+1] to activate.'" (Prophet of the
// Planeswalker, S8-31, #6479).
//
// The granted ability changes the cost of the card's own loyalty
// abilities, so, like a perpetual "This spell costs {N} less to cast"
// (perpetual_cost.go), it is its own perpetual mod kind, data on the card,
// read by the one place a loyalty cost is combined (CR 606.5,
// LoyaltyAdjustedCostForEffect) beside Carth the Lion's addition. It is
// not a layer operation. A later perpetual "loses all abilities" takes it
// (CR 613.6, the walk restarts there); a permanent that has lost all its
// abilities to anything else has it no more (CR 613.1f). Mod kinds are
// on-disk identities: never renamed, never reused.

// ModPerpetualLoyaltyCostAdd is "Loyalty abilities of this planeswalker
// cost an additional [+Amount] to activate".
const ModPerpetualLoyaltyCostAdd ModKind = "perpetualLoyaltyCostAdd"

// PerpetualLoyaltyCostAddMod is the mod for "Loyalty abilities of this
// planeswalker cost an additional [+n] to activate".
func PerpetualLoyaltyCostAddMod(n int) Mod { return Mod{Kind: ModPerpetualLoyaltyCostAdd, Amount: n} }

// perpetualLoyaltyCostAdd is the loyalty the card's own perpetual grants
// add to each of its loyalty abilities' costs.
func perpetualLoyaltyCostAdd(source Card) int {
	n, perpetualLoss := 0, false
	for _, p := range source.Perpetual {
		switch p.Mod.Kind {
		case ModLoseAllAbilities:
			n, perpetualLoss = 0, true
		case ModPerpetualLoyaltyCostAdd:
			n += p.Mod.Amount
		}
	}
	// Lost all abilities, and not (only) to a perpetual loss this grant
	// came after: the grant is gone with the rest.
	if n != 0 && !perpetualLoss && source.HasLostAllAbilities() {
		return 0
	}
	return n
}
