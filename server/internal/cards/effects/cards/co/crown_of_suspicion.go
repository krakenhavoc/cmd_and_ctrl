package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crown of Suspicion — Enchantment — Aura {1}{B} (Onslaught, #5610):
//
//	"Enchant creature
//	 Enchanted creature gets +2/-1.
//	 Sacrifice this Aura: Enchanted creature and other creatures that share a
//	 creature type with it get +2/-1 until end of turn."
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
		OracleID:     "6586f8d1-196d-42a4-816f-629d432ece2f",
		Name:         "Crown of Suspicion",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(2, -1)},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice this Aura: Enchanted creature and other creatures that share a creature type with it get +2/-1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.SacrificeThis(),
			Effect:  effects.OldD040CrownSacrifice("Crown of Suspicion — +2/-1 until end of turn", 2, -1),
		}},
	})
}
