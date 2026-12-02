package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crown of Ascension — Enchantment — Aura {1}{U} (Onslaught, #5610):
//
//	"Enchant creature
//	 Enchanted creature has flying.
//	 Sacrifice this Aura: Enchanted creature and other creatures that share a
//	 creature type with it gain flying until end of turn."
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
		OracleID:     "32ddb0a3-2848-4939-87ad-ebcc5547fd60",
		Name:         "Crown of Ascension",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.GrantToAttached("flying")},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this Aura: Enchanted creature and other creatures that share a creature type with it gain flying until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.SacrificeThis(),
			Effect:  effects.OldD040CrownSacrifice("Crown of Ascension — flying until end of turn", 0, 0, "flying"),
		}},
	})
}
