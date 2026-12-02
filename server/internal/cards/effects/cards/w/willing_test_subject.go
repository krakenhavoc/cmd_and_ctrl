package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Willing Test Subject — Creature — Spider Monkey Scientist {2}{G}, 2/2
// (Unfinity, S82 gap7 f028):
//
//	"Reach
//	 Whenever you roll a 4 or higher on a die, put a +1/+1 counter on this
//	 creature.
//	 {6}: Roll a six-sided die."
//
// One counter per die of 4 or higher (the natural result plus the roll's
// modifier, CR 706.2). The {6} roll is its own die and counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a1630207-a661-40c4-8164-367a24dd92f0",
		Name:            "Willing Test Subject",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventRollDie, effects.RolledAtLeastOnADie(4),
				"Willing Test Subject — put a +1/+1 counter on this creature",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{6}: Roll a six-sided die.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{6}"),
			Effect:  effects.Do(effects.RollDice{Sides: 6, N: 1}),
		}},
	})
}
