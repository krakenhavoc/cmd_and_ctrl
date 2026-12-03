package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Incoming! — Sorcery {4}{G}{G}{G}{G} (Unglued, gap7 f047, #6479):
//
//	"Each player searches their library for any number of artifact,
//	 creature, enchantment, and/or land cards, puts them onto the
//	 battlefield, then shuffles."
//
// Each player in turn order from the caster searches their own library for
// any number (zero up to every match, CR 701.23) of the four types, the cards
// entering as that search ends, then shuffles.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "35caa378-440d-41a1-8ce4-174bfb7c16ac",
		Name:         "Incoming!",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			for _, id := range effects.SeatsFromController(ctx.Game, item.Controller) {
				if err := (effects.SearchLibrary{
					Player: id,
					Predicate: func(c game.Card) bool {
						return c.IsArtifact() || c.IsCreature() || c.IsEnchantment() || c.IsLand()
					},
					Dest:      game.ZoneBattlefield,
					Unbounded: true,
					Shuffle:   true,
					Reason:    "Incoming! — any number of artifact, creature, enchantment, and/or land cards",
				}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		},
	})
}
