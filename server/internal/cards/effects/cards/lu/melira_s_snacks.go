package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Melira's Snacks — Artifact — Food {2} (Unknown Event playtest, gap7 f063,
// #6479):
//
//	"Poison Tolerance +3 (It takes three additional poison counters for you to
//	 lose the game to poison.)
//	 When Melira's Snacks enters the battlefield, draw a card.
//	 {2}, {T}, Sacrifice Melira's Snacks: You gain 3 life."
//
// Poison Tolerance is Spec.PoisonTolerance (game/poison_tolerance.go, Burn the
// Phyresis's), the draw is an enters trigger, and the last line is Food's printed
// ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "baf113e1-0b01-45ce-9dee-245b3e0161cd",
		Name:            "Melira's Snacks",
		Completeness:    effects.CompletenessFull,
		PoisonTolerance: 3,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Melira's Snacks — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}, Sacrifice Melira's Snacks: You gain 3 life.",
			Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 3},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost(), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.GainLife{Player: item.Controller, Amount: 3}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
