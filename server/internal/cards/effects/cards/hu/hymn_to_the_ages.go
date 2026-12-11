package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hymn to the Ages — Instant — Chorus {1}{U} (Alchemy: The Lost Caverns of
// Ixalan; S82 GAP7 batch f189, #6479):
//
//	"Starting intensity 1
//	 Draw a number of cards equal to this spell's intensity.
//	 All Chorus cards you own intensify by 1."
//
// Intensity is seam S7-14 (game/intensity.go): the draw reads the spell's
// intensity as it resolves, then every Chorus card you own in every zone,
// this one included, intensifies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:          "7c71821d-2ac2-4fcd-b672-d4ce4a83cdb8",
		Name:              "Hymn to the Ages",
		Completeness:      effects.CompletenessFull,
		Purpose:           game.Purpose{Answers: game.AnswerValue},
		StartingIntensity: effects.Intensity(1),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.DrawCards{Player: item.Controller, N: effects.SourceIntensity(ctx)}).Apply(ctx); err != nil {
				return err
			}
			return effects.IntensifyOwnedWithSubtype{Subtype: "Chorus", N: 1}.Apply(ctx)
		},
	})
}
