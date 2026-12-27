package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Old Guard — Artifact Creature — Cyborg Soldier {1}{W}, 2/1 (Unsanctioned,
// #6479 f158):
//
//	"{W}, {T}: Tap target creature without reminder text. (Reminder text is
//	 still any italicized text in parentheses that explains rules you already
//	 know.)"
//
// Reminder text is a fact of the creature's printing
// (game.PrintedFacts.ReminderText); a token, a copy and a card with no
// printing have none, so a creature of that kind is a legal target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e1819c5a-97ce-490b-81ab-1e3e23d942b3",
		Name:         "Old Guard",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}, {T}: Tap target creature without reminder text.",
			Purpose: game.Purpose{Answers: game.AnswerRestrict, TapsCreature: true},
			Cost:    effects.Plus(effects.ManaCost("{W}"), effects.TapCost()),
			Targets: effects.TargetCreature("target creature without reminder text", effects.WithoutReminderText()),
			Effect:  effects.TapChosenPermanent,
		}},
	})
}
