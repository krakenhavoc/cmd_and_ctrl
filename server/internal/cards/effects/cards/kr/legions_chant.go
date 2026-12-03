package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Legion's Chant — Sorcery — Chorus {2}{W} (Alchemy: The Lost Caverns of
// Ixalan; S82 GAP7 batch f189, #6479):
//
//	"Starting intensity 3
//	 Return any number of creature cards with total mana value X or less
//	 from your graveyard to the battlefield, where X is Legion's Chant's
//	 intensity.
//	 All Chorus cards you own intensify by 1."
//
// Intensity is seam S7-14 (game/intensity.go). X is read as the spell
// resolves. The cards are chosen one at a time against what is left of X
// (F189LegionsChantReturn), which allows exactly the sets the sentence
// does, and enter together. Then every Chorus card you own in every zone,
// this one included, intensifies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "92b44644-cd7b-4568-911c-8a0fdccf4882",
		Name:              "Legion's Chant",
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(3),
		Purpose:           game.Purpose{Answers: game.AnswerValue},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			effects.F189LegionsChantReturn(ctx, effects.SourceIntensity(ctx))
			return effects.IntensifyOwnedWithSubtype{Subtype: "Chorus", N: 1}.Apply(ctx)
		},
	})
}
