package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Volrath's Curse — Enchantment — Aura {1}{U} (Tempest, S82 #5628):
//
//	"Enchant creature
//	 Enchanted creature can't attack or block, and its activated abilities
//	 can't be activated. That creature's controller may sacrifice a
//	 permanent of their choice for that player to ignore this effect until
//	 end of turn.
//	 {1}{U}: Return this Aura to its owner's hand."
//
// Arrest's restriction (mana abilities included: they are activated
// abilities), switched off for the turn by CR 116.2d's special action:
// the enchanted creature's controller sacrifices a permanent of their
// choice any time they have priority, without the stack (game
// IgnorableEffect). The ignore names this Aura as an object and the
// player, so it ends at cleanup, a new controller of the creature is
// restricted again, and the Aura returned and recast is a new effect
// (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f4ff3efb-c9ed-4451-a7f2-5ff52ffb6cab",
		Name:         "Volrath's Curse",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static:       []game.StaticAbility{effects.IgnorableAuraArrest()},
		IgnorableEffect: &game.IgnorableEffect{
			Label:   "Sacrifice a permanent: ignore Volrath's Curse's effect until end of turn",
			Applies: effects.IgnorableAuraArrestApplies,
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{U}: Return this Aura to its owner's hand.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, SurvivesSourceOnly: true},
			Cost:    effects.ManaCost("{1}{U}"),
			Effect:  effects.Do(effects.Instruction(effects.StdB9ReturnThisToHand)),
		}},
	})
}
