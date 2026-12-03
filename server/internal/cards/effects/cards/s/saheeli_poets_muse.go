package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Saheeli, Poet's Muse — Legendary Planeswalker — Saheeli {1}{U}{R},
// loyalty 3 (Mystery Booster playtest, S82 GAP7 batch f238, seam S7-22,
// #6479):
//
//	"Dinobots — Saheeli, Poet's Muse can be your commander. If she is, a
//	 Huatli card can also be your commander.
//	 +1: Create a blue Note artifact token with "When this token leaves the
//	 battlefield, put two loyalty counters on a Huatli planeswalker you
//	 control."
//	 −1: Sacrifice a Note. If you do, draw two cards.
//	 −8: Create five 3/3 Dinosaur artifact creature tokens."
//
// Dinobots is a deck-construction rule (CR 903.3a): the deck checker accepts
// Saheeli as a commander and a Huatli card beside her
// (deck/commander_variants.go).
//
// The Note carries its own leaves trigger (s82_gap7_f238_notes.go). The −1
// sacrifices a Note as it resolves (any Note its controller controls) and
// draws only if one was sacrificed. The Dinosaurs are colorless, as the
// text names no colour.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "70bc4105-674b-4175-8779-af7b9c1e8cfb",
		Name:            "Saheeli, Poet's Muse",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 3,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Create a blue Note artifact token with \"When this token leaves the battlefield, put two loyalty counters on a Huatli planeswalker you control.\"",
				Cost:    effects.LoyaltyCost(1),
				Purpose: game.Purpose{Tokens: 1},
				Effect:  effects.Do(effects.CreateToken{Template: effects.F238SaheeliNote(), N: 1}),
			},
			{
				Label:   "−1: Sacrifice a Note. If you do, draw two cards.",
				Cost:    effects.LoyaltyCost(-1),
				Purpose: game.Purpose{Draws: 2},
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.F238SacrificeANoteThen(ctx, "Saheeli — sacrifice a Note", effects.F238SaheeliDrawTail)
				})),
			},
			{
				Label:   "−8: Create five 3/3 Dinosaur artifact creature tokens.",
				Cost:    effects.LoyaltyCost(-8),
				Purpose: game.Purpose{Tokens: 5, CreatureTokens: 5},
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("3/3 colorless Dinosaur artifact creature"), N: 5}),
			},
		},
	})
}
