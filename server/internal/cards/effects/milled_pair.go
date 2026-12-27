package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// AnyTwoMilled reports whether two of the milled cards, read wherever they
// now are (CR 701.17c), are a pair `share` accepts. "If two cards that share a
// color were milled this way" asks it of every pair: a doubled mill (Bruvac)
// mills four cards, and any two of them will do.
func AnyTwoMilled(g *game.Game, milled []uuid.UUID, share func(a, b game.Card) bool) bool {
	for i, id := range milled {
		a, ok := g.LookupCardForEffect(id)
		if !ok {
			continue
		}
		for _, other := range milled[i+1:] {
			if b, ok := g.LookupCardForEffect(other); ok && share(a, b) {
				return true
			}
		}
	}
	return false
}

// milledShareAColor is "cards that share a color". A colorless card shares
// none (CR 105.2c).
func milledShareAColor(a, b game.Card) bool {
	for _, col := range a.EffectiveColors() {
		if b.HasColor(col) {
			return true
		}
	}
	return false
}
