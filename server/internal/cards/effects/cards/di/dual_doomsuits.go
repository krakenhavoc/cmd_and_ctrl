package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dual Doomsuits — Artifact — Contraption (Unstable, S82 GAP7 f146, #6479):
//
//	"Whenever you crank this Contraption, each time a source you control
//	 would deal damage this turn, it deals double that damage instead."
//
// A damage multiplier for the rest of the turn (game.MultiplyDamageForEffect,
// CR 614.1, as Insult's), over every source its controller controls, to
// anything.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "66141f0f-aea5-4119-8161-ba3b94c65bb4",
		Name:         "Dual Doomsuits",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCrankThis("Dual Doomsuits", effects.Do(effects.MultiplyDamage{
				Factor: 2, Sources: game.DamageSourcesYours, Label: "Dual Doomsuits — double damage",
			})),
		},
	})
}
