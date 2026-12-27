package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Noble Purpose — Enchantment {3}{W}{W} (Eighth Edition, S82 OLD batch 610,
// #5607):
//
//	"Whenever a creature you control deals combat damage, you gain that much
//	 life."
//
// One trigger per creature for the combat damage it deals at one time, to
// players, creatures and any other recipient together; the life is that
// total (after prevention), gained by Noble Purpose's controller.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "84528204-faf2-45cb-bce0-365b8adf5339",
		Name:         "Noble Purpose",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WithAtBatchEnd(effects.OnCombatDamage(effects.OldB610YourCreatureDealtCombatDamage, "Noble Purpose — you gain that much life",
				func(g *game.Game, item *game.StackItem) error {
					return effects.GainLife{Player: item.Controller, Amount: item.Trigger.Event.Amount}.Apply(effects.NewContext(g, item))
				}), effects.ThatMuchDamageDealtAtLeast(1)),
		},
	})
}
