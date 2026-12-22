package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Patrol Hound — Creature — Dog {1}{W}, 2/2 (Odyssey, S82 gap batch d018, #5613):
//
//	"Discard a card: This creature gains first strike until end of turn."
//
// The discard is the cost (CR 602.2b); the hound itself is given first strike.
func init() {
	const label = "Discard a card: This creature gains first strike until end of turn."
	effects.Register(effects.Spec{
		OracleID:     "115dabbd-1a09-4641-a428-92fcbfd82ae9",
		Name:         "Patrol Hound",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   label,
			Cost:    effects.DiscardACard(),
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant, Pump: &game.Pump{Keywords: []string{"first strike"}}},
			Effect:  effects.ThisGainsKeywordUntilEndOfTurn("first strike", "Patrol Hound — first strike until end of turn"),
		}},
	})
}
