package cardsap

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ascendant Evincar — Legendary Creature — Phyrexian Vampire Noble {4}{B}{B}
// 3/3 (Nemesis, #5618):
//
//	"Flying
//	 Other black creatures get +1/+1.
//	 Nonblack creatures get -1/-1."
//
// Two layer 7c statics over every creature, whoever controls it. "Other"
// leaves out the Evincar itself, which is black and so is not affected by the
// second one either; a colorless creature is nonblack. "Black" is a word of
// the card's text (CR 612.2) and colours are read through the layers
// (CR 105.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e32c0de7-132d-4a39-85fb-da0ed1132878",
		Name:            "Ascendant Evincar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static: []game.StaticAbility{
			effects.OldB652OtherCreaturesOfColorGet("B", 1, 1, "Other black creatures get +1/+1."),
			{
				Label:    "Nonblack creatures get -1/-1.",
				Layer:    game.Layer7PT,
				SubLayer: game.SubLayer7C_Modify,
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.IsCreature() && !slices.Contains(target.EffectiveColors(), source.TextColor("B"))
				},
				Apply: effects.PumpBy(-1, -1),
			},
		},
	})
}
