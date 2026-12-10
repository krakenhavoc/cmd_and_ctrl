package game

import "github.com/google/uuid"

// stack_sources_tally.go — "the greatest number of spells and abilities from
// different sources that were on the stack simultaneously that turn"
// (Geometric Weird, S8-30, #6479).
//
// The stack only grows when something is put onto it, so its high-water
// mark is reached right after a put: a cast (EventCast), an activation that
// uses the stack (EventActivateAbility; mana abilities never reach it, CR
// 605.3a), a copied spell (EventSpellCopied), and the two puts that emit an
// event only while a permanent watches them, a placed trigger
// (announcePlacedTriggersLocked) and a copied ability (ability_copy.go),
// which call noteStackSourcesLocked directly. Each time, the distinct
// sources of the items on the stack are counted and the turn's mark is
// raised if it is beaten. A spell is its own source; an ability's source is
// the object it came from (StackItem.SourceCardID), so two triggers of one
// permanent are one source. The mark is a cell of the turn's tally and is
// reset with it.

// noteStackSourcesLocked raises TurnTally.StackSourcesHigh to the number of
// distinct sources among the items on the stack now, if that is more.
// Caller must hold g.mu.
func (g *Game) noteStackSourcesLocked() {
	if len(g.StackMeta) == 0 {
		return
	}
	seen := make(map[uuid.UUID]bool, len(g.StackMeta))
	for id, item := range g.StackMeta {
		if item == nil {
			continue
		}
		src := item.SourceCardID
		if item.Kind == StackItemSpell || src == uuid.Nil {
			src = id
		}
		seen[src] = true
	}
	if n := len(seen); n > g.TurnTally.StackSourcesHigh {
		g.TurnTally.StackSourcesHigh = n
	}
}

// MostStackSourcesThisTurnForEffect is the greatest number of spells and
// abilities from different sources that were on the stack at once this
// turn. Caller must hold g.mu.
func (g *Game) MostStackSourcesThisTurnForEffect() int {
	return g.TurnTally.StackSourcesHigh
}
