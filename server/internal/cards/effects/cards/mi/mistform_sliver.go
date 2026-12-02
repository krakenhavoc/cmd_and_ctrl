package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mistform Sliver — Creature — Illusion Sliver {1}{U}, 1/1 (Legions, S82 OLD gap
// batch d035, #5609):
//
//	"All Slivers have "{1}: This permanent becomes the creature type of your
//	 choice in addition to its other types until end of turn.""
//
// A granted activated ability (ADR 0093) on every Sliver at the table, this one
// included. Its controller names the type as it resolves; the Sliver keeps its
// own types and gains that one until cleanup.
//
// No simplification.
func init() {
	const grant = "mistform-sliver/become-type"
	effects.Register(effects.Spec{
		OracleID:     "d29f59a4-b956-40e0-acd4-c2560e538baf",
		Name:         "Mistform Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{1}: This permanent becomes the creature type of your choice in addition to its other types until end of turn.",
				Cost:    effects.ManaCost("{1}"),
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Effect:  effects.OldD035AddsTypeOfYourChoice,
			}},
			Text: "{1}: This permanent becomes the creature type of your choice in addition to its other types until end of turn.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, grant),
		},
	})
}
