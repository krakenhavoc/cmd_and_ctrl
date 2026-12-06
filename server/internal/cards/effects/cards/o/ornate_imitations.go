package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ornate Imitations — Sorcery {X}{G}{U} (Alchemy: Duskmourn remix, S82 GAP7
// f203, #6479):
//
//	"For each number between 1 and X, conjure a duplicate of a random creature
//	 card with that mana value onto the battlefield. X can't be 0."
//
// The card is drawn from the C2 catalog (S7-17, game/random_catalog_card.go) and
// a conjured copy of a catalog card is the duplicate: one random creature card
// with mana value 1, one with mana value 2, and so on up to X, landing together
// (Salvaged Imitations' shape). A mana value no catalog creature has conjures
// nothing for that number. "X can't be 0" is Spec.XFloor.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "352b5992-78ae-4e88-bd15-124ec8ed121a",
		Name:         "Ornate Imitations",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		XFloor:       1,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			filters := make([]game.CatalogCardFilter, 0, x)
			for mv := 1; mv <= x; mv++ {
				filters = append(filters, effects.RandomCreatureWithManaValue(mv))
			}
			_, err := effects.ConjureRandomCardFor(ctx, ctx.Controller(), game.ZoneBattlefield, false, filters...)
			return err
		},
	})
}
