package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Magus of the Moat — Creature — Human Wizard {2}{W}{W}, 0/3 (Future Sight, #5594):
//
//	"Creatures without flying can't attack."
//
// Moat's layer 6 static over every creature, any controller's, judged on the
// flying the layers leave: a creature that has flying, or gains it before
// attackers are declared, may attack (CR 508.1c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a035f865-b4db-4b9f-bccc-8572acd2033c",
		Name:         "Magus of the Moat",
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
