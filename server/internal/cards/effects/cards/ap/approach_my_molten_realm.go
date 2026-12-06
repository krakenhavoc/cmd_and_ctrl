package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Approach My Molten Realm — Scheme (Archenemy: Nicol Bolas, GAP7 batch f218,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, until your next turn, if a source would
//	 deal damage, it deals double that damage instead."
//
// A CR 614.1a replacement over every source and every recipient (combat and
// noncombat, any player's), Lightning, Army of One's doubling with the "until
// your next turn" duration (it ends as the archenemy's next turn begins). It
// is not tied to the scheme, which goes to the bottom of its deck at once.
//
// No simplification.
func init() {
	const name = "Approach My Molten Realm"
	effects.Register(effects.Spec{
		OracleID:     "b4b56a27-3c7c-49b4-9dea-1122853cc0fb",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion(name+" — until your next turn, if a source would deal damage, it deals double that damage instead",
				func(g *game.Game, item *game.StackItem) error {
					g.MultiplyDamageForEffect(game.DamageMultiplier{
						EffectSource:    item.SourceCardID,
						Controller:      item.Controller,
						Factor:          2,
						Sources:         game.DamageSourcesAny,
						Recipients:      game.DamageRecipientsAny,
						UntilNextTurnOf: item.Controller,
						Label:           name,
					})
					return nil
				}),
		},
	})
}
