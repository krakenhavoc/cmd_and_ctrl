package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Junk Golem — Artifact Creature — Golem {4}, 0/0 (Odyssey, S82 gap batch d015,
// #5613):
//
//	"This creature enters with three +1/+1 counters on it.
//	 At the beginning of your upkeep, sacrifice this creature unless you remove
//	 a +1/+1 counter from it.
//	 {1}, Discard a card: Put a +1/+1 counter on this creature."
//
// Adaptive Shimmerer's enters-with-counters replacement, Magmatic Sprinter's
// upkeep pay-unless over a counter (the answer removes it, a "no" or a Golem
// with none left sacrifices the Golem), and a discard-and-mana row that adds a
// counter. The discard is a cost, paid as the ability is activated.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "044be66d-9334-4d4b-b420-b97a18698e95",
		Name:         "Junk Golem",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(game.CounterPlusOne, 3, "Junk Golem: enters with three +1/+1 counters"),
		},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Junk Golem — sacrifice it unless you remove a +1/+1 counter from it", effects.OldD015JunkGolemUpkeep),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Discard a card: Put a +1/+1 counter on this creature.",
			Purpose: game.Purpose{Answers: game.AnswerPump, SourceCounters: 1},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.DiscardACard()),
			Effect:  effects.PlusOneCountersOnThis(1),
		}},
	})
}
