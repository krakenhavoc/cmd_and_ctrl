package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Yoke of the Damned — Enchantment — Aura {1}{B} (Conflux, #5587):
//
//	"Enchant creature
//	 When a creature dies, destroy enchanted creature."
//
// Black Market's "a creature dies" condition (any creature, anyone's)
// on an Aura. The enchanted creature is the one the Aura is attached to
// as the trigger resolves, or was attached to as it left (CR 608.2h). If the
// enchanted creature was the one that died, nothing is destroyed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "af08dae2-ba32-4a34-b8c1-b49d45ce0b6b",
		Name:         "Yoke of the Damned",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.On(game.EventLTB, func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				_, ok := effects.DiedCreature(ev, g)
				return ok
			}, "Yoke of the Damned — destroy enchanted creature", effects.DestroyEnchantedPermanent)),
		},
	})
}
