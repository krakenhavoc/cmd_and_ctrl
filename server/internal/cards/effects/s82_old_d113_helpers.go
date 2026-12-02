package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d113_helpers.go — shared pieces of S82 OLD gap batch d113 (#5603).

// SacrificeAnyNumberOfLands is "Sacrifice any number of lands" as a spell's
// resolution (Hew the Entwood, Mana Seism): one pick over the lands its
// controller controls, from none to all of them, handed to `keyed`, the
// registered pick whose Then reads what was sacrificed (CR 701.21).
func SacrificeAnyNumberOfLands(question string, keyed PermanentsThen) func(item *game.StackItem, ctx *Context) error {
	return func(_ *game.StackItem, ctx *Context) error {
		return ChoosePermanents{
			Question: question,
			Keyed:    keyed,
			Candidates: func(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
				var out []uuid.UUID
				for _, c := range g.BattlefieldCardsForEffect() {
					if c.Controller == of && c.IsLand() {
						out = append(out, c.InstanceID)
					}
				}
				return out, 0, 0
			},
		}.Apply(ctx)
	}
}
