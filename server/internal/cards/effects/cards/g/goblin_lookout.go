package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Goblin Lookout — Creature — Goblin {1}{R}, 1/2 (Legions, S82 OLD gap batch
// d034, #5609):
//
//	"{T}, Sacrifice a Goblin: Goblin creatures get +2/+0 until end of turn."
//
// The sacrificed Goblin may be the Lookout itself. The Goblins that get the
// bonus are those on the battlefield as the ability resolves (CR 611.2c), any
// player's, so the sacrificed one is not among them.
//
// No simplification.
func init() {
	const label = "Goblin Lookout — Goblin creatures get +2/+0 until end of turn"
	effects.Register(effects.Spec{
		OracleID:     "e4ac0c25-cdfa-49a4-9b2c-b848f50c604d",
		Name:         "Goblin Lookout",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice a Goblin: Goblin creatures get +2/+0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerSacOutlet | game.AnswerProtect | game.AnswerSurvive},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeN(1, "a Goblin", effects.OfCreatureType("Goblin"))),
			Effect:  effects.Do(effects.BoostUntilEOT{Match: effects.OfCreatureType("Goblin"), Power: 2, Label: label}),
		}},
	})
}
