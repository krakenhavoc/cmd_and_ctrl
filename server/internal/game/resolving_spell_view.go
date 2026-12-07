package game

import "github.com/google/uuid"

// ResolvingSpellKindForEffect reports the spell now resolving, if one is:
// its card as it sat on the stack and the player who controls it. It is
// false while an ability resolves or nothing does. A replacement that asks
// "would an instant or sorcery spell you cast cause this" reads it (Ral's
// Vanguard's extra card, S82 GAP7 f225). Pure read.
func (g *Game) ResolvingSpellKindForEffect() (Card, uuid.UUID, bool) {
	r := g.resolving
	if r == nil || !r.hasCard || r.item == nil || r.item.Kind != StackItemSpell {
		return Card{}, uuid.Nil, false
	}
	return r.card, r.item.Controller, true
}
