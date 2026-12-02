package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Psychotrope Thallid — Creature — Fungus {2}{G}, 1/1 (Time Spiral, #5595, S82
// gap batch d084):
//
//	"At the beginning of your upkeep, put a spore counter on this creature.
//	 Remove three spore counters from this creature: Create a 1/1 green Saproling
//	 creature token.
//	 {1}, Sacrifice a Saproling: Draw a card."
//
// Elvish Farmer's spore counter and Saproling row, with a paid Saproling
// sacrifice that draws.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "384c61f2-17ed-4c7a-8722-e0a05e9dcaf9",
		Name:         "Psychotrope Thallid",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Psychotrope Thallid")},
		Activated: []effects.ActivatedAbility{
			effects.S82OldB853SaprolingRow(),
			{
				Label:   "{1}, Sacrifice a Saproling: Draw a card.",
				Purpose: game.Purpose{Answers: game.AnswerSacOutlet, Draws: 1},
				Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeN(1, "a Saproling", effects.HasSubtype("Saproling"))),
				Effect:  effects.Do(effects.DrawCards{N: 1}),
			},
		},
	})
}
