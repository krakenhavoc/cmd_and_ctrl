package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nebuchadnezzar — Legendary Creature — Human Wizard {3}{U}{B}, 3/3 (Legends,
// S82 OLD b865, #5639):
//
//	"{X}, {T}: Choose a card name. Target opponent reveals X cards at random
//	 from their hand. Then that player discards all cards with that name
//	 revealed this way. Activate only during your turn."
//
// The opponent is targeted on activation and X is paid then; the name is free
// text (CR 201.2) asked as the ability resolves. The X cards come from the
// game's keyed random stream and are revealed to the table; a hand smaller
// than X reveals all of it. The discard is all the revealed cards with the name
// at once (CR 701.9).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7c48448e-4e13-4cda-999e-e06ae0f7dcea",
		Name:         "Nebuchadnezzar",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:     "{X}, {T}: Choose a card name. Target opponent reveals X cards at random from their hand. Then that player discards all cards with that name revealed this way. Activate only during your turn.",
			Purpose:   game.Purpose{Answers: game.AnswerRestrict},
			Cost:      effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
			Targets:   effects.TargetPlayer("target opponent", effects.Opponent()),
			Condition: effects.DuringYourTurn(),
			Effect:    effects.OldB865Nebuchadnezzar(),
		}},
	})
}
