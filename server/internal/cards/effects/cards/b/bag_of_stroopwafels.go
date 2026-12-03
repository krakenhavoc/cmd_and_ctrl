package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bag of Stroopwafels — Artifact — Food {3} (Unknown Event, S82 gap batch f051,
// #6479):
//
//	"Bag of Stroopwafels enters the battlefield with eight stroopwafel
//	 counters on it.
//	 {3}, {T}, Remove a stroopwafel counter from Bag of Stroopwafels: You gain
//	 3 life and draw a card."
//
// The counters are a kind of the card's own (counters are named by a string),
// put on as it enters (CR 614.1c) before any trigger sees it, and removed as a
// cost. It is a Food by type line only; it prints no Food ability.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f63e9a54-990f-4f7a-8f00-2e4301f99e35",
		Name:         "Bag of Stroopwafels",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters("stroopwafel", 8, "Bag of Stroopwafels: enters with eight stroopwafel counters"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}, {T}, Remove a stroopwafel counter from Bag of Stroopwafels: You gain 3 life and draw a card.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1, LifeGain: 3},
			Cost:    effects.Plus(effects.ManaCost("{3}"), effects.TapCost(), effects.RemoveCountersFromThis("stroopwafel", 1)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.GainLife{Amount: 3}).Apply(ctx); err != nil {
					return err
				}
				return effects.DrawCards{N: 1}.Apply(ctx)
			},
		}},
	})
}
