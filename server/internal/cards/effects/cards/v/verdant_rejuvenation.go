package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Verdant Rejuvenation — Sorcery {6}{G}{G} (Historic Horizons, S82 GAP7
// batch f104, #6479):
//
//	"Seek X creature, enchantment, and/or planeswalker cards, where X is
//	 the highest mana value among creatures you control. Put those cards
//	 onto the battlefield."
//
// X is read as the spell resolves, off the creatures its controller
// controls then (zero with none: nothing is sought). The seek (seek.go,
// seam S7-03) chooses X different cards at random among the library's
// creature, enchantment and planeswalker cards, fewer when there are
// fewer, and they enter the battlefield together under the caster's
// control, straight from the library as the seek's named zone: one
// simultaneous entry, every entry replacement and question on the way.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ce65e82b-2849-418d-8965-86765388e4be",
		Name:         "Verdant Rejuvenation",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			n := effects.GapB153GreatestManaValueAmongYourCreatures(ctx.Game, ctx.Controller())
			return effects.Seek{N: n, Match: verdantRejuvenationSeeks, Dest: game.ZoneBattlefield}.Apply(ctx)
		},
	})
}

// verdantRejuvenationSeeks is "creature, enchantment, and/or planeswalker
// cards".
func verdantRejuvenationSeeks(c game.Card) bool {
	return c.IsCreature() || c.IsEnchantment() || c.IsPlaneswalker()
}
