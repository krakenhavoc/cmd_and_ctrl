package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Akron Legionnaire — Creature — Giant Soldier {6}{W}{W}, 8/4 (Legends, S82 OLD
// batch 878, #5639):
//
//	"Except for creatures named Akron Legionnaire and artifact creatures,
//	 creatures you control can't attack."
//
// A layer 6 static over the creatures its controller controls (Halls of Mist's
// shape): any that is neither named Akron Legionnaire nor an artifact, after the
// layers, can't attack (CR 508.1c). Each Legionnaire exempts every other.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c5f50a78-9dc4-4f3c-aa11-b41c8278bc16",
		Name:         "Akron Legionnaire",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Except for creatures named Akron Legionnaire and artifact creatures, creatures you control can't attack.",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return source != nil && target.IsCreature() && target.Controller == source.Controller &&
					!game.PermanentHasName(*target, "Akron Legionnaire") && !target.IsArtifact()
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				c.Restrictions |= game.CantAttack
			},
		}},
	})
}
