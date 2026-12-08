package game

// perpetual_self_costs.go — S8-02 (S82 GAP8, #6479): an alternative cost or
// an optional additional cost a card gains PERPETUALLY, for itself.
//
//	"It perpetually gains 'You may pay {0} rather than pay this spell's mana
//	 cost.'" (Sanguine Soothsayer, Mine Security)
//	"It perpetually gains blitz. The blitz cost is equal to its mana cost."
//	 (Riveteers Provocateur)
//	"That card perpetually gains offspring {1}." (Cottontail Caretaker)
//	"It perpetually gains casualty 2." (Spelldrain Assassin)
//
// CR 118.9 lets an alternative cost be "applied to [a spell] from another
// effect", and a perpetual grant is the card's own in every zone
// (perpetual.go). The cost is a catalog bundle (ADR 0093), declared in the
// bundle's SelfAlternativeCosts or SelfOptionalCosts, and the card carries
// only the bundle's key in Card.Perpetual: data, no func on the card, so the
// closure census does not move and a snapshot needs nothing new.
//
// The two cast-time readers that already list offers a permanent makes to a
// spell list these last, with the card itself as the source:
// grantedAlternativeCostsLocked (so CastOffersForLocked, the claim,
// the price, the view and the bot all see the offer) and
// optionalCostsWithGrantorsLocked (the "printed, then granted" index space,
// recorded by key on PaidCost.GrantedOptional). Every field a permanent's
// GrantedAlternativeCost or GrantedOptionalCost reads means the same thing
// here, so a granted blitz, evoke or offspring key carries its rider exactly
// as it does from Henzie, Ashling or Zinnia.
//
// They are not a permanent's statics: on the battlefield the bundle's
// self costs are not merged into the permanent's GrantedAlternativeCosts or
// GrantedOptionalCosts, so a creature that perpetually gained "You may pay
// {0} rather than pay this spell's mana cost" offers nothing to the other
// spells its controller casts.

// CatalogSelfAlternativeCosts is the catalog hook for a grant bundle's
// alternative costs for the card that has it (CardDef.SelfAlternativeCosts).
// Nil, or a nil return, means none.
var CatalogSelfAlternativeCosts func(bundleKey string) []GrantedAlternativeCost

// CatalogSelfOptionalCosts is the catalog hook for a grant bundle's optional
// additional costs for the card that has it (CardDef.SelfOptionalCosts).
var CatalogSelfOptionalCosts func(bundleKey string) []AdditionalCost

// perpetualSelfGrantKeys is the bundle keys of the card's perpetual ability
// grants, in the order they were made, each once per grant (a card that
// gained the bundle twice lists it twice; the readers dedupe by cost key).
// A card that has perpetually lost all its abilities after a grant keeps a
// later grant only, as the off-battlefield fold reads it: the loss takes
// what came before it (CR 613.6).
func perpetualSelfGrantKeys(c *Card) []string {
	if c == nil || len(c.Perpetual) == 0 || c.faceDownPermanent() {
		return nil
	}
	var out []string
	for _, p := range c.Perpetual {
		switch p.Mod.Kind {
		case ModLoseAllAbilities:
			out = out[:0]
		case ModGrantAbilities:
			for _, k := range p.Mod.Grants {
				if gk := GrantKey(k); gk != "" {
					out = append(out, gk)
				}
			}
		}
	}
	return out
}

// selfAlternativeCostsOf is one bundle's alternative costs for its holder.
func selfAlternativeCostsOf(bundleKey string) []GrantedAlternativeCost {
	if CatalogSelfAlternativeCosts == nil {
		return nil
	}
	return CatalogSelfAlternativeCosts(bundleKey)
}

// selfOptionalCostsOf is one bundle's optional additional costs for its
// holder.
func selfOptionalCostsOf(bundleKey string) []AdditionalCost {
	if CatalogSelfOptionalCosts == nil {
		return nil
	}
	return CatalogSelfOptionalCosts(bundleKey)
}
