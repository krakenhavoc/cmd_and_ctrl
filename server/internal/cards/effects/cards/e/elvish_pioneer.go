package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elvish Pioneer — Creature — Elf Druid {G} 1/1 (Eighth Edition, #5607):
//
//	"When this creature enters, you may put a basic land card from your hand
//	 onto the battlefield tapped."
//
// Terrain Generator's put-from-hand body on an enters trigger: optional, a
// basic land card only, and it enters tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5f4138e9-5471-467f-a15e-89e9e7929f0c",
		Name:         "Elvish Pioneer",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Elvish Pioneer — you may put a basic land card from your hand onto the battlefield tapped",
				effects.Do(effects.PutFromHandOntoBattlefield{
					Match:    effects.RprBasicLandCard(),
					Optional: true,
					Tapped:   true,
					Label:    "Elvish Pioneer — you may put a basic land card from your hand onto the battlefield tapped",
				})),
		},
	})
}
