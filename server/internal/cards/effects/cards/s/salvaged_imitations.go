package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Salvaged Imitations — Sorcery {X}{R}{G} (Alchemy: Aetherdrift, S82 GAP7
// f205, #6479):
//
//	"For each number between 1 and X, conjure a random artifact card with
//	 that mana value onto the battlefield. X can't be 0."
//
// The cards come from the C2 catalog (S7-17, game/random_catalog_card.go):
// one random artifact card with mana value 1, one with mana value 2, and so on
// up to X, landing together. A mana value no catalog artifact has conjures
// nothing for that number. "X can't be 0" is Spec.XFloor.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7beb4697-23a0-4197-9f65-8b085e68251d",
		Name:         "Salvaged Imitations",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		XFloor:       1,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			filters := make([]game.CatalogCardFilter, 0, x)
			for mv := 1; mv <= x; mv++ {
				filters = append(filters, game.CatalogCardFilter{CardType: "artifact", ManaValue: mv, HasManaValue: true})
			}
			_, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneBattlefield, false, filters...)
			return err
		},
	})
}
