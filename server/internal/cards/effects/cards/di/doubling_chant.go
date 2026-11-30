package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Doubling Chant — Sorcery {5}{G} (Magic 2012, #5573):
//
//	"For each creature you control, you may search your library for a
//	 creature card with the same name as that creature. Put those cards
//	 onto the battlefield, then shuffle."
//
// One search, for up to one creature card per creature the caster controls
// as the spell resolves, each card sharing a name with its own creature
// (CR 201.2a; game.SearchRuleSameNameAsEach): two Grizzly Bears let you
// find two Grizzly Bears, one lets you find one. The finds may be left
// (CR 701.23b), enter the battlefield together, and the library is
// shuffled.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "be48877f-97b1-4a10-a618-cbc57515e617",
		Name:         "Doubling Chant",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			me := ctx.Controller()
			var slots [][]string
			for _, c := range ctx.Game.BattlefieldCardsForEffect() {
				if c.Controller == me && c.IsCreature() {
					slots = append(slots, effects.S82SeamPermanentNames(c))
				}
			}
			return effects.S82SeamSearchSameNameAsEach(ctx.Game, me, ctx.Source(), slots, true, false,
				"Doubling Chant — for each creature you control, a creature card with the same name")
		},
	})
}
