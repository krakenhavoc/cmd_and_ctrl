package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vegetation Abomination — Artifact Creature — Plant Mutant Food {2}{G},
// 2/2 (Unfinity, S82 gap7 f025):
//
//	"Deathtouch
//	 {T}, Sacrifice this creature: Roll a six-sided die. You gain life
//	 equal to the result."
//
// The sacrifice is a cost, so the die is rolled with the ability on the
// stack and the creature already gone. The d6 goes through the one dice
// door; the life is the result with any modifier on the roll (CR 706.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7f764d09-bfbf-4222-bd73-46d6cce8b470",
		Name:         "Vegetation Abomination",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this creature: Roll a six-sided die. You gain life equal to the result.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Effect:  effects.Do(effects.RollDice{Sides: 6, N: 1, Then: vegetationAbominationRolled}),
		}},
	})
}

// vegetationAbominationRolled gains the life. An on-disk key.
var vegetationAbominationRolled = effects.CardTail("dice/vegetation-abomination-life", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.Rolls) == 0 {
		return nil
	}
	return effects.GainLife{Amount: effects.DiceResult(o)}.Apply(ctx)
})
