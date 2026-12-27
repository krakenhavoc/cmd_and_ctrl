package game

// own_resolutions_view.go — #8725: what a view needs to tell which branch
// of a "the first [or second …] time this ability has resolved this turn"
// row (Rose Room Treasurer, effects.WhileResolvedAtMost) a pending item
// will take.

// OwnResolutionsBranchLocked reports, for a triggered item whose catalog
// row's footprint opens with a FootprintCondOwnResolutionsAtMost step,
// that step's N and how many times the item's row has resolved this turn
// on its source object (ResolvedThisTurn, the count the row's effect
// reads). ok is false for every other item.
//
// Caller must hold g.mu (read is enough).
func (g *Game) OwnResolutionsBranchLocked(t *StackItem) (resolved, atMost int, ok bool) {
	if t == nil || t.Kind != StackItemTriggered || t.Body != CatalogTriggeredBodyKey || t.Params.Ability == nil {
		return 0, 0, false
	}
	row, _, outcome := resolveTriggeredAbilityRef(*t.Params.Ability)
	if outcome == abilityRefLost || len(row.Footprint) == 0 {
		return 0, 0, false
	}
	s := row.Footprint[0]
	if s.Kind != FootprintCondition || s.Cond != FootprintCondOwnResolutionsAtMost || s.N <= 0 {
		return 0, 0, false
	}
	return g.ResolvedThisTurn(t.SourceCardID, t.Label), s.N, true
}
