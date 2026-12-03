package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Huatli, Inventor's Inspiration — Legendary Planeswalker — Huatli
// {2}{R}{G}, loyalty 3 (Mystery Booster playtest, S82 GAP7 batch f238, seam
// S7-22, #6479):
//
//	"Dinobots — Huatli, Inventor's Inspiration can be your commander. If she
//	 is, a Saheeli card can also be your commander.
//	 +1: Create a green Note artifact token with "When this token leaves the
//	 battlefield, put two loyalty counters on a Saheeli planeswalker you
//	 control."
//	 −1: Sacrifice a Note. If you do, search your library for a basic land
//	 card, put it onto the battlefield tapped, then shuffle.
//	 −7: For each token you control, create a token that's a copy of that
//	 permanent."
//
// Dinobots is a deck-construction rule (CR 903.3a): the deck checker accepts
// Huatli as a commander and a Saheeli card beside her
// (deck/commander_variants.go).
//
// The Note carries its own leaves trigger (s82_gap7_f238_notes.go). The −1
// sacrifices a Note as it resolves (any Note its controller controls,
// Saheeli's blue ones too) and searches only if one was sacrificed. The −7
// copies every token its controller controls as it resolves, all at once.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "f129e01f-cb3b-439d-b1eb-5e253557e814",
		Name:            "Huatli, Inventor's Inspiration",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 3,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "+1: Create a green Note artifact token with \"When this token leaves the battlefield, put two loyalty counters on a Saheeli planeswalker you control.\"",
				Cost:    effects.LoyaltyCost(1),
				Purpose: game.Purpose{Tokens: 1},
				Effect:  effects.Do(effects.CreateToken{Template: effects.F238HuatliNote(), N: 1}),
			},
			{
				Label:   "−1: Sacrifice a Note. If you do, search your library for a basic land card, put it onto the battlefield tapped, then shuffle.",
				Cost:    effects.LoyaltyCost(-1),
				Purpose: game.Purpose{Lands: 1},
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.F238SacrificeANoteThen(ctx, "Huatli — sacrifice a Note", effects.F238HuatliLandTail)
				})),
			},
			{
				Label:   "−7: For each token you control, create a token that's a copy of that permanent.",
				Cost:    effects.LoyaltyCost(-7),
				Purpose: game.Purpose{Tokens: 1},
				Effect:  effects.F238CopyEachTokenYouControl,
			},
		},
	})
}
