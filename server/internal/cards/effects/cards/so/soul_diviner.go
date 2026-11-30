package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Soul Diviner — Creature — Zombie Wizard {U}{B}, 2/3 (War of the Spark, #5520):
//
//	"{T}, Remove a counter from an artifact, creature, land, or planeswalker
//	 you control: Draw a card."
//
// The counter comes off as the cost is paid (CR 118.3, 602.2b): the activator
// names the permanent and the kind of counter, Soul Diviner itself included.
// It is chosen, not targeted. {T} on a creature waits out summoning sickness
// (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7c5318f-e579-447e-9109-7d2e4b3d2c17",
		Name:         "Soul Diviner",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Remove a counter from an artifact, creature, land, or planeswalker you control: Draw a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
			Cost: effects.Plus(effects.TapCost(), effects.RemoveCountersFrom("", 1,
				"an artifact, creature, land, or planeswalker you control",
				effects.Or(effects.Artifact(), effects.Creature(), effects.Land(), effects.Planeswalker()), effects.YouControl())),
			Effect: effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}
