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
	// Each item is at most one more source, so a stack no larger than the
	// mark cannot beat it.
	if len(g.StackMeta) <= g.TurnTally.StackSourcesHigh {
		return
	}
	// A spell is its own source and no two spells share an ID, so the
	// spells are counted without a set; only an ability's source, which
	// two abilities may share or which may be a spell on the stack, needs
	// one. That keeps the set to the abilities: on a stack of thousands of
	// spell copies (#7021) this runs once per copy.
	n := 0
	var seen map[uuid.UUID]bool
	for id, item := range g.StackMeta {
		if item == nil {
			continue
		}
		src := stackItemSourceKey(id, item)
		if src == id {
			n++
			continue
		}
		if s := g.StackMeta[src]; s != nil && stackItemSourceKey(src, s) == src {
			continue // counted as that item
		}
		if seen == nil {
			seen = make(map[uuid.UUID]bool)
		}
		if !seen[src] {
			seen[src] = true
			n++
		}
	}
	if n > g.TurnTally.StackSourcesHigh {
		g.TurnTally.StackSourcesHigh = n
	}
}

// stackItemSourceKey is the source an item on the stack counts under: a
// spell, or an ability with no recorded source, is its own; any other
// ability is the object it came from.
func stackItemSourceKey(id uuid.UUID, item *StackItem) uuid.UUID {
	if item.Kind == StackItemSpell || item.SourceCardID == uuid.Nil {
		return id
	}
	return item.SourceCardID
}

// MostStackSourcesThisTurnForEffect is the greatest number of spells and
// abilities from different sources that were on the stack at once this
// turn. Caller must hold g.mu.
func (g *Game) MostStackSourcesThisTurnForEffect() int {
	return g.TurnTally.StackSourcesHigh
}
