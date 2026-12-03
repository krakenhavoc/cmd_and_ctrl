package game

import "github.com/google/uuid"

// perpetual_cost.go — "perpetually gains 'This spell costs {N} less to
// cast'" and "... {N} more" (S82 GAP7 f118, #6479; seam S7-04).
//
// A text ability granted perpetually (ModGrantAbilities) is a permanent's
// ability and is skipped off the battlefield (perpetual.go), but "This spell
// costs {1} less to cast" is a spell's own cost clause: it does nothing on the
// battlefield and everything in the hand, in a library or a graveyard when the
// card is cast. So it is its own pair of perpetual mod kinds, data on the card
// like every other perpetual change, read by the one place a cast is priced
// (activeCostModifiersLocked), as a spell's own SelfCostModifiers are. The
// reduction joins the reduction pass and floors at the cost's generic mana
// (CR 601.2f); the increase joins the increase pass. Amount is generic mana.
// Neither is a layer operation. Mod kinds are on-disk identities: never
// renamed, never reused.

// ModPerpetualCostLess is "This spell costs {Amount} less to cast".
const ModPerpetualCostLess ModKind = "perpetualCostLess"

// ModPerpetualCostMore is "This spell costs {Amount} more to cast".
const ModPerpetualCostMore ModKind = "perpetualCostMore"

// PerpetualCostLessMod is the mod for "This spell costs {n} less to cast".
func PerpetualCostLessMod(n int) Mod { return Mod{Kind: ModPerpetualCostLess, Amount: n} }

// PerpetualCostMoreMod is the mod for "This spell costs {n} more to cast".
func PerpetualCostMoreMod(n int) Mod { return Mod{Kind: ModPerpetualCostMore, Amount: n} }

// perpetualCostModifiers are the cost modifiers the card's own perpetual
// changes contribute while it is cast. Each is bound to the card, with the
// caster as its controller, as a spell's own self modifier is.
func perpetualCostModifiers(card Card, caster uuid.UUID) []boundCostModifier {
	var out []boundCostModifier
	src := card
	src.Controller = caster
	for _, p := range card.Perpetual {
		n := p.Mod.Amount
		switch p.Mod.Kind {
		case ModPerpetualCostLess:
			out = append(out, boundCostModifier{source: src, modifier: CostModifier{
				Kind: CostReduction, Label: "perpetual — this spell costs less to cast",
				Amount: func(CostQuery) int { return n },
			}})
		case ModPerpetualCostMore:
			out = append(out, boundCostModifier{source: src, modifier: CostModifier{
				Kind: CostIncrease, Label: "perpetual — this spell costs more to cast",
				Amount: func(CostQuery) int { return n },
			}})
		}
	}
	return out
}
