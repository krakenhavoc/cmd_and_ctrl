package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Moat — Enchantment {2}{W}{W} (Legends, S82 OLD batch 879, #5639):
//
//	"Creatures without flying can't attack."
//
// A layer 6 static over every creature, any controller's, judged on the
// flying the layers leave (Halls of Mist's shape): a creature that has
// flying, or gains it before attackers are declared, may attack (CR 508.1c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "42208fea-8c24-451f-861d-6d70c0a7a502",
		Name:         "Moat",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Creatures without flying can't attack.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, _ *game.Card) bool {
				return target.IsCreature() && !game.HasKeyword(target, "flying")
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Restrictions |= game.CantAttack
			},
		}},
	})
}
