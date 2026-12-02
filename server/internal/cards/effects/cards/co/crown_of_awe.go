package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crown of Awe — Enchantment — Aura {1}{W} (Onslaught, #5610):
//
//	"Enchant creature
//	 Enchanted creature has protection from black and from red.
//	 Sacrifice this Aura: Enchanted creature and other creatures that share a
//	 creature type with it gain protection from black and from red until end of turn."
//
// Briar Shield's Aura with the Crowns' sacrifice ability: the sacrifice is the
// cost, so the static is gone before the effect resolves, and the effect goes
// to the creature the Aura was attached to as it left (CR 608.2h) and to every
// creature that shares a creature type with it as the ability resolves
// (CR 611.2c), changelings included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "602d0d09-00c6-4073-80ec-2ad33aef1a97",
		Name:         "Crown of Awe",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached(game.ProtectionFromColor("B"), game.ProtectionFromColor("R"))},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this Aura: Enchanted creature and other creatures that share a creature type with it gain protection from black and from red until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerProtect},
			Cost:    effects.SacrificeThis(),
			Effect:  effects.OldD040CrownSacrifice("Crown of Awe — protection from black and from red until end of turn", 0, 0, game.ProtectionFromColor("B"), game.ProtectionFromColor("R")),
		}},
	})
}
