package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Aura of Dominion — Enchantment — Aura {U}{U} (Champions of Kamigawa, S82
// #5603):
//
//	"Enchant creature
//	 {1}, Tap an untapped creature you control: Untap enchanted creature."
//
// The cost taps another or the same untapped creature (Mothdust Changeling's
// TapAnUntapped), and the Aura untaps whatever it is attached to as it
// resolves; an Aura that has left untaps the creature it last enchanted (CR
// 608.2h).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d2f0a918-4435-4d43-811d-2da659086ef5",
		Name:         "Aura of Dominion",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, Tap an untapped creature you control: Untap enchanted creature.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapAnUntapped("an untapped creature you control", effects.Creature())),
			Effect:  effects.UntapAttachedHost,
		}},
	})
}
