package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Lost in Thought — Enchantment — Aura {1}{U} (Judgment, S82 #5611):
//
//	"Enchant creature
//	 Enchanted creature can't attack or block, and its activated abilities
//	 can't be activated. Its controller may exile three cards from their
//	 graveyard for that player to ignore this effect until end of turn."
//
// Volrath's Curse's shape with another price: CR 116.2d's special action
// paid by exiling three cards of the player's choice from their own
// graveyard (game.IgnorableEffect.ExileFromGraveyard), offered only to a
// player with three cards there.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "820ba630-c543-491c-8c77-ada69b01c79d",
		Name:         "Lost in Thought",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static:       []game.StaticAbility{effects.IgnorableAuraArrest()},
		IgnorableEffect: &game.IgnorableEffect{
			Label:              "Exile three cards from your graveyard: ignore Lost in Thought's effect until end of turn",
			ExileFromGraveyard: 3,
			Applies:            effects.IgnorableAuraArrestApplies,
		},
	})
}
