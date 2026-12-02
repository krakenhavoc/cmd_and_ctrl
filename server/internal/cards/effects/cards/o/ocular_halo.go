package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// ocularHaloGrant names the granted ability's bundle: an on-disk identity.
const ocularHaloGrant = "ocular-halo/tap-draw"

// Ocular Halo — Enchantment — Aura {3}{U} (Dissension, S82 gap batch d073,
// #5598):
//
//	"Enchant creature
//	 Enchanted creature has "{T}: Draw a card."
//	 {W}: Enchanted creature gains vigilance until end of turn."
//
// The granted ability is Quicksilver Dagger's shape (ADR 0093): the
// enchanted creature's controller activates it, so "you" is that player, who
// draws, and it needs the creature untapped and free of summoning sickness
// (CR 302.6). The {W} ability is the Aura's own (Keldon Mantle's grant), found
// as it resolves, and anyone who controls the Aura may pay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e649614a-ff23-4234-92f4-6f564cbfe648",
		Name:         "Ocular Halo",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: ocularHaloGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: Draw a card.",
				Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
				Cost:    effects.TapCost(),
				Effect:  effects.DrawOneCardEffect,
			}},
			Text: "{T}: Draw a card.",
		}},
		Static: []game.StaticAbility{
			effects.Labelled(effects.GrantAbilitiesToAttached(ocularHaloGrant), "Enchanted creature has \"{T}: Draw a card.\""),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}: Enchanted creature gains vigilance until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.ManaCost("{W}"),
			Effect:  effects.ScgB1HostGainsUntilEOT("vigilance", "Ocular Halo — vigilance until end of turn"),
		}},
	})
}
