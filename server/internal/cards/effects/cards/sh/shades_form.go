package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shade's Form — Enchantment — Aura {1}{B}{B} (Torment, #5612):
//
//	"Enchant creature
//	 Enchanted creature has "{B}: This creature gets +1/+1 until end of
//	 turn."
//	 When enchanted creature dies, return that card to the battlefield under
//	 your control."
//
// A layer 6 grant of the activated ability to the host (the recipient is "this
// creature"), and a leaves-the-battlefield trigger on the host: the card
// returns as a new object (CR 400.7) under the Aura's controller, and only if
// it is still in the graveyard.
//
// No simplification.
func init() {
	const grant = "shades-form/pump"
	effects.Register(effects.Spec{
		OracleID:     "682a6d77-e8cd-4bf2-b777-7793101e0fd3",
		Name:         "Shade's Form",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Grants: []effects.AbilityGrant{{
			Key:  grant,
			Text: "{B}: This creature gets +1/+1 until end of turn.",
			Activated: []effects.ActivatedAbility{{
				Label:   "{B}: This creature gets +1/+1 until end of turn.",
				Cost:    effects.ManaCost("{B}"),
				Purpose: game.Purpose{Answers: game.AnswerPump},
				Effect:  effects.ThisGetsUntilEndOfTurn(1, 1, "Shade's Form — +1/+1 until end of turn"),
			}},
		}},
		Static: []game.StaticAbility{effects.GrantAbilities(effects.AttachedToSource, grant)},
		Triggered: []game.TriggeredAbility{
			effects.WhenEnchantedCreatureDies("Shade's Form — return that card to the battlefield under your control", effects.Cmdr2B09ReturnTheEventCardUnderYourControl),
		},
	})
}
