package game

// cost_source_only.go — S82 seam S11-08: a source restriction that rides
// the COST rather than the spell (ParsedCost.SourceOnly).
//
// Imperiosaur's "Spend only mana produced by basic lands to cast this
// spell" is the spell's own, so it rides the spend context
// (ManaSpendContext.SourceOnly), which ManaSpendForCast builds from the
// card alone. Yawgmoth's Day Planner's "Only mana produced by abilities
// that caused you to lose life may be spent to cast spells this way" is the
// PERMISSION's: it binds a cast only when the cast claims that permission,
// which a context built from the card cannot know. The pricer does know —
// it finds the permission the cast claims (priceCastLocked) — so it stamps
// the restriction on the ParsedCost it returns, and the cost already
// travels to every payment, probe and preview with the context beside it.
//
// narrowedBy joins the two where a token is judged: the pool solver's spend
// order (allocateRest, MissingFor, PhyrexianLifePlan) and the auto-tapper's
// top-up, whose source exclusions and pool credit read the narrowed
// context. A token must satisfy both restrictions.

// narrowedBy is ctx with the cost's own source restriction added, for a
// solver about to judge tokens for `cost`. A cost with none returns ctx.
func (ctx ManaSpendContext) narrowedBy(cost ParsedCost) ManaSpendContext {
	if cost.SourceOnly == 0 {
		return ctx
	}
	ctx.costSourceOnly = cost.SourceOnly
	return ctx
}
