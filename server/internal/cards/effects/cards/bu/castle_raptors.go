package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Castle Raptors — Creature — Bird Soldier {4}{W}, 3/3 (Time Spiral, S82 OLD
// gap batch d093, #5596):
//
//	"Flying
//	 As long as this creature is untapped, it gets +0/+2."
//
// A layer 7c modify on the Raptors itself, read live from its tapped state, so
// it is 3/5 untapped and 3/3 the moment it taps (an attacker without
// vigilance).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6f967951-99d3-4cce-bb26-b60b22bb99b0",
		Name:            "Castle Raptors",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static: []game.StaticAbility{{
			Label:    "As long as this creature is untapped, it gets +0/+2.",
			Layer:    game.Layer7PT,
			SubLayer: game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && !target.Tapped
			},
			Apply: effects.PumpBy(0, 2),
		}},
	})
}
