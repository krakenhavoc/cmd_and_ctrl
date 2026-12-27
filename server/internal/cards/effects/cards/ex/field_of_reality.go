package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Field of Reality — Enchantment — Aura {2}{U} (Champions of Kamigawa, S82
// #5603):
//
//	"Enchant creature
//	 Enchanted creature can't be blocked by Spirits.
//	 {1}{U}: Return this Aura to its owner's hand."
//
// The block rule is Black Scarab's shape (OnAttached, the creature the Aura is
// on, re-read on every check) over the Spirit word of the card's text; the
// return is Conviction's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4e16f537-8c36-4bd5-9ae6-0877ccfd983e",
		Name:         "Field of Reality",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		BlockRules:   []game.BlockRule{effects.CantBeBlockedBy(effects.OnAttached(), effects.Subtype("Spirit"), "Spirits")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}: Return this Aura to its owner's hand.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    effects.ManaCost("{1}{U}"),
			Effect:  effects.Do(effects.Instruction(effects.StdB9ReturnThisToHand)),
		}},
	})
}
