package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mycologist — Creature — Human Druid {1}{W}, 0/2 (Time Spiral, #5595, S82 gap
// batch d083):
//
//	"At the beginning of your upkeep, put a spore counter on this creature.
//	 Remove three spore counters from this creature: Create a 1/1 green Saproling
//	 creature token.
//	 Sacrifice a Saproling: You gain 2 life."
//
// Elvish Farmer's three abilities: the spore counter, the Saproling row
// (S82OldB853SaprolingRow) and the Saproling sacrifice that gains 2 life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "af0bf083-0624-4ccd-b282-a35937e925fe",
		Name:         "Mycologist",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Mycologist")},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB853SaprolingRow(),
			{
				Label:   "Sacrifice a Saproling: You gain 2 life.",
				Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
				Cost:    effects.SacrificeN(1, "a Saproling", effects.HasSubtype("Saproling")),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.GainLife{Amount: 2}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
