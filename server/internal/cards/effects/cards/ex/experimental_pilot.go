package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Experimental Pilot — Creature — Human Pilot {U}, 1/2 (Alchemy:
// Kamigawa, Arena; S82 gap7 batch f211, #6479):
//
//	"Ward {2}
//	 {U}, Discard two cards: Draft a card from Experimental Pilot's
//	 spellbook.
//	 Experimental Pilot crews Vehicles as though its power were 2 greater."
//
// Ward is the catalog's ward trigger (CR 702.21); the crew line is
// CrewsAsThoughPowerGreater (CR 702.122); the draft is the S7-18 seam
// (spellbooks.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2b7422a2-badf-4ef2-80ff-c28e20d5387b",
		Name:         "Experimental Pilot",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.CrewsAsThoughPowerGreater(2, game.CostPowerCrew),
		},
		Triggered: []game.TriggeredAbility{
			effects.Ward(effects.WardMana("{2}"), "Experimental Pilot — ward {2}"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, Discard two cards: Draft a card from Experimental Pilot's spellbook.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{U}"), effects.DiscardN(2, "two cards")),
			Effect:  effects.Do(effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Experimental Pilot")}),
		}},
	})
}
