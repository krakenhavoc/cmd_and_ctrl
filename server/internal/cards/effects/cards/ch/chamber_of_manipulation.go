package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Chamber of Manipulation — Enchantment — Aura {2}{U}{U} (Odyssey, S82 gap batch
// d012, #5613):
//
//	"Enchant land
//	 Enchanted land has \"{T}, Discard a card: Gain control of target creature
//	 until end of turn.\""
//
// The land's controller activates the granted ability (Barbed Field's grant
// seam). Tapping the land and discarding are costs; the control change lasts
// until end of turn and the creature is not untapped or given haste by this
// card, so it is summoning-sick under its new controller (CR 302.6).
//
// No simplification.
func init() {
	const text = "{T}, Discard a card: Gain control of target creature until end of turn."
	effects.Register(effects.Spec{
		OracleID:     "010e0d5c-e751-4f67-b305-8a598cc1f0de",
		Name:         "Chamber of Manipulation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key: "chamber-of-manipulation/steal",
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Cost:    effects.Plus(effects.TapCost(), effects.DiscardACard()),
				Targets: effects.TargetCreature("target creature"),
				Purpose: game.Purpose{Answers: game.AnswerRemove},
				Effect:  effects.OldD012GainControlOfTargetCreatureUntilEOT,
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilitiesToAttached("chamber-of-manipulation/steal")},
	})
}
