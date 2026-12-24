package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// beneficial_clause.go is #7818's Config.BeneficialClauseKeeps (judged57,
// seed 7970406, round 5): Ruinous Intrusion declares "remove" for its
// "exile target artifact or enchantment", and PriceOwnRemoval read its
// second clause, "put X +1/+1 counters on target creature you control",
// with the same purpose, so every pick of that clause was a removal of
// the bot's own creature. The cheapest one, a 0/2 Hornet Nest, took the
// counters, and the pick at its commander was priced at −3. A clause the
// card declares Beneficial (game.TargetSpec.Beneficial, the same flag
// #7788 set on Will of the Sultai's counters bullet) helps what it picks,
// so its own pick is not removal.

// castBeneficial is castHarmful's mirror for Beneficial: whether pick t of
// a cast sits in a clause the card declares Beneficial, read from the
// same statement castEntryFor reads its purpose from.
func castBeneficial(c *protocol.CardView, cp castParams, t targetRef) bool {
	if c == nil {
		return false
	}
	if c.Modes != nil && len(cp.Modes) > 0 {
		if t.Mode < 0 || t.Mode >= len(cp.Modes) {
			return false
		}
		opt := cp.Modes[t.Mode]
		if opt < 0 || opt >= len(c.Modes.Options) {
			return false
		}
		o := &c.Modes.Options[opt]
		return clauseBeneficial(o.LegalTargets, o.Clauses, t.Slot)
	}
	if t.Mode != 0 {
		return false
	}
	if cp.AlternativeCost != "" {
		for i := range c.AlternativeCosts {
			if ac := &c.AlternativeCosts[i]; ac.Key == cp.AlternativeCost && ac.LegalTargets != nil {
				return clauseBeneficial(ac.LegalTargets, ac.Clauses, t.Slot)
			}
		}
	}
	return clauseBeneficial(c.LegalTargets, c.Clauses, t.Slot)
}
