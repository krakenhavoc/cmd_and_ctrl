package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Excogitator Sphinx — Creature — Sphinx Detective {2}{U}{U}, 4/4
// (Alchemy: Murders at Karlov Manor, S82 GAP7 batch f109, #6479):
//
//	"Flying
//	 Whenever one or more creatures you control deal combat damage to a
//	 player, investigate.
//	 {1}, Sacrifice a Clue: Seek an instant or sorcery card."
//
// The investigate trigger is one per player the controller's creatures hit
// in a damage step (CR 603.2c). The sacrifice is a cost, so the seek
// (seek.go, seam S7-03) still happens if the library holds no instant or
// sorcery, with nothing found.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6632d9d2-10fb-48af-a58f-4e724b6fd0c3",
		Name:            "Excogitator Sphinx",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Purpose:         game.Purpose{Tokens: 1, Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(nil,
				"Excogitator Sphinx — investigate", effects.Do(effects.Investigate{N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Sacrifice a Clue: Seek an instant or sorcery card.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Tutors: 1},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.SacrificeN(1, "a Clue", effects.OfSubtype("Clue"))),
			Effect: effects.Do(effects.Seek{N: 1, Match: func(c game.Card) bool {
				return c.IsInstant() || c.IsSorcery()
			}}),
		}},
	})
}
