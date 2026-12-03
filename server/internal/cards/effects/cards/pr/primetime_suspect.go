package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Primetime Suspect — Enchantment — Aura {1}{G} (Unknown Event, S82 gap7 f067,
// #6479):
//
//	"Enchant creature
//	 Whenever enchanted creature attacks, you may search your library for a land
//	 card, put that card onto the battlefield tapped, then shuffle. If enchanted
//	 creature is suspected, you search for two lands instead."
//
// The Aura's controller searches, whoever controls the creature. Whether the
// creature is suspected (CR 701.60) is read as the trigger resolves; a search for
// two lands is one search with a limit of two. Declining skips the shuffle too.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "714ebb3d-303e-4f4b-b219-96a2b7d6b751",
		Name:         "Primetime Suspect",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Triggered: []game.TriggeredAbility{
			effects.WheneverEnchantedCreatureAttacks("Primetime Suspect — you may search for a land card (two if the creature is suspected) and put it onto the battlefield tapped",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					lands := 1
					if g.IsSuspected(ctx.Trigger().Event.CardID) {
						lands = 2
					}
					return effects.SearchLibrary{
						Player:        item.Controller,
						Predicate:     func(c game.Card) bool { return c.IsLand() },
						Dest:          game.ZoneBattlefield,
						TappedOnEntry: true,
						Limit:         lands,
						Optional:      true,
						Shuffle:       true,
						Reason:        "Primetime Suspect — you may search your library for a land card (two if the enchanted creature is suspected)",
					}.Apply(ctx)
				}),
		},
	})
}
