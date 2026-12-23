package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Curse of the Forsaken — Enchantment — Aura Curse {2}{W} (Commander 2013, S82
// older sets):
//
//	"Enchant player
//	 Whenever a creature attacks enchanted player, its controller gains 1
//	 life."
//
// One trigger per attacking creature (not batched), controlled by the
// Curse's controller (CR 603.3a, #7466); the attacking creature's
// controller gains the life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e00f8d6b-5bb1-4625-9fa4-114cdc381bd4",
		Name:         "Curse of the Forsaken",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantPlayer(),
		Triggered: []game.TriggeredAbility{
			effects.OldB383WheneverACreatureAttacksEnchantedPlayer("Curse of the Forsaken — the attacking creature's controller gains 1 life",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.GainLife{Amount: 1, Player: effects.TheAttackingPlayer(ctx)}.Apply(ctx)
				}),
		},
	})
}
