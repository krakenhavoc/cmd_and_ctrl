package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shepherd of Rot — Creature — Zombie Cleric {1}{B}, 1/1 (Onslaught, S82, #5610):
//
//	"{T}: Each player loses 1 life for each Zombie on the battlefield."
//
// The Zombies are counted once as the ability resolves, over every permanent
// of the type (the Shepherd itself included), and each player loses that much
// life (not damage).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "af18e496-fef9-4869-867b-bdac653cafd0",
		Name:         "Shepherd of Rot",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Each player loses 1 life for each Zombie on the battlefield.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.TapCost(),
			Effect:  effects.EachPlayerLosesLifePerPermanentOfType("Zombie"),
		}},
	})
}
