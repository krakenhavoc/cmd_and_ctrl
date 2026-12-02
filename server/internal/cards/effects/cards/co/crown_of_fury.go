package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crown of Fury — Enchantment — Aura {1}{R} (Onslaught, #5610):
//
//	"Enchant creature
//	 Enchanted creature gets +1/+0 and has first strike.
//	 Sacrifice this Aura: Enchanted creature and other creatures that share a
//	 creature type with it get +1/+0 and gain first strike until end of turn."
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
		OracleID:     "8ce4a4c0-3350-43ef-95d9-2b2f76ca61d9",
		Name:         "Crown of Fury",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(1, 0), effects.GrantToAttached("first strike")},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this Aura: Enchanted creature and other creatures that share a creature type with it get +1/+0 and gain first strike until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerCombatGrant},
			Cost:    effects.SacrificeThis(),
			Effect:  effects.OldD040CrownSacrifice("Crown of Fury — +1/+0 and first strike until end of turn", 1, 0, "first strike"),
		}},
	})
}
