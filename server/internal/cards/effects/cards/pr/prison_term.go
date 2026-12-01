package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Prison Term — Enchantment — Aura {1}{W}{W} (Commander 2011, S82 OLD gap batch
// c018, #5574):
//
//	"Enchant creature
//	 Enchanted creature can't attack or block, and its activated abilities can't
//	 be activated.
//	 Whenever a creature an opponent controls enters, you may attach this Aura
//	 to that creature."
//
// Arrest's restriction (can't attack or block, and no activated ability,
// mana abilities included) and Illusory Gains's move: the trigger watches every
// creature entering under an opponent's control (CR 603.2), and "you may" is
// the CR 603.5 prompt on resolution. The move is AttachSourceForEffect, which is
// CR 701.3b's whole rule for an attach that cannot happen: an Aura that can't
// legally enchant that creature stays where it is (CR 303.4i), and an Aura that
// left and came back is a new object that this ability knows nothing about
// (CR 400.7), so it moves nothing.
//
// No simplification.
func init() {
	const name = "Prison Term"
	effects.Register(effects.Spec{
		OracleID:     "31caa417-12f7-468b-9f3a-ccfb80e5bc2f",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static: []game.StaticAbility{
			effects.RestrictAttached(game.CantAttackOrBlock | game.CantActivate | game.CantActivateMana),
		},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventETB, effects.OpponentsCreatureEntered,
				name+" — attach this Aura to that creature",
				effects.AttachThisAuraToTheEnteredCreature),
				name+" — attach this Aura to the creature that entered?"),
		},
	})
}
