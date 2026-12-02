package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Midnight Covenant — Enchantment — Aura {1}{B} (Champions of Kamigawa, S82
// OLD gap batch d113, #5603):
//
//	"Enchant creature
//	 Enchanted creature has "{B}: This creature gets +1/+1 until end of
//	 turn.""
//
// Presence of Gond's granted activated ability (the creature, not the Aura, is
// the source and its controller activates it) with Andradite Leech's pump.
//
// No simplification.
func init() {
	const grant = "midnight-covenant/pump"
	const text = "{B}: This creature gets +1/+1 until end of turn."
	effects.Register(effects.Spec{
		OracleID:     "f3f2db4b-4a07-453c-ae18-aeec0adc8d3d",
		Name:         "Midnight Covenant",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Answers: game.AnswerProtect},
				Cost:    effects.ManaCost("{B}"),
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Midnight Covenant — +1/+1 until end of turn"),
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached(grant)},
	})
}
