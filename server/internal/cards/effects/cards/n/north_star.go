package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// North Star — Artifact {4} (Legends, S82 OLD b865, #5639):
//
//	"{4}, {T}: For one spell this turn, you may spend mana as though it were
//	 mana of any type to pay that spell's mana cost. (Additional costs are
//	 still paid normally.)"
//
// A NextSpellPromise with ManaCostAnyType (#6202, CR 609.4b): it widens the
// next spell's mana cost only, is spent by the first spell it can matter to
// and lapses at end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9109437a-da80-463f-a92a-77d693d05d91",
		Name:         "North Star",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}, {T}: For one spell this turn, you may spend mana as though it were mana of any type to pay that spell's mana cost.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
			Effect: effects.Do(effects.GrantNextSpellPromise{From: "North Star", Promise: game.NextSpellPromise{
				ManaCostAnyType: true,
				Text:            "For one spell this turn, you may spend mana as though it were mana of any type to pay that spell's mana cost.",
			}}),
		}},
	})
}
