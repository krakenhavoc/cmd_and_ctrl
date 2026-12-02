package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Novijen Sages — Creature — Human Advisor Mutant {4}{U}{U}, 0/0 (Dissension,
// S82 gap batch d073, #5598):
//
//	"Graft 4 (This creature enters with four +1/+1 counters on it. Whenever
//	 another creature enters, you may move a +1/+1 counter from this creature
//	 onto it.)
//	 {1}, Remove two +1/+1 counters from among creatures you control: Draw a
//	 card."
//
// Graft is DisGraft (CR 702.58a). The activated cost is Ensign Harry Kim's:
// two +1/+1 counters taken from any creatures you control in any split, the
// Sages' own included.
//
// No simplification.
func init() {
	replacements, triggered := effects.DisGraft("Novijen Sages", 4)
	effects.Register(effects.Spec{
		OracleID:     "6d7f3139-9776-43bb-ae12-12ed4f5c3a51",
		Name:         "Novijen Sages",
		Completeness: effects.CompletenessFull,
		Replacements: replacements,
		Triggered:    triggered,
		Activated: []effects.ActivatedAbility{{
			Label: "{1}, Remove two +1/+1 counters from among creatures you control: Draw a card.",
			Cost: effects.Plus(
				effects.ManaCost("{1}"),
				effects.RemoveCountersAmong(game.CounterPlusOne, 2, "creatures you control", effects.Creature()),
			),
			Effect:  effects.DrawOneCardEffect,
			Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
		}},
	})
}
