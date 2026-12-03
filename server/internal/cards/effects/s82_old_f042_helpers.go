package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OldF042CreatureSize is a creature's size as Scaled Destruction counts it: its total power and
// toughness, read through the layers (a small creature has 4 or less, a medium one 5 to 8, a large
// one 9 or more).
func OldF042CreatureSize(c game.Card) int { return c.CurrentPower() + c.CurrentToughness() }

// OldF042SizeBetween passes a creature whose total power and toughness is at least lo and, when hi
// is not negative, at most hi.
func OldF042SizeBetween(lo, hi int) CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		n := OldF042CreatureSize(c)
		return c.IsCreature() && n >= lo && (hi < 0 || n <= hi)
	}
}
