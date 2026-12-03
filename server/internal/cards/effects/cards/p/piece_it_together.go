package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Piece It Together — Sorcery {U} (Alchemy: The Brothers' War; S82 GAP7
// batch f188, #6479):
//
//	"Starting intensity 1
//	 Draw a card. If Piece It Together's intensity is 4, instead take an
//	 extra turn after this one.
//	 Cards you own named Piece It Together intensify by 1."
//
// Intensity is seam S7-14 (game/intensity.go). The intensity is read as
// the spell resolves: exactly 4 takes the extra turn (CR 500.7) instead
// of the draw. Then every Piece It Together you own in every zone, this
// one included, intensifies.
//
// No simplification.
func init() {
	const name = "Piece It Together"
	effects.Register(effects.Spec{
		OracleID:          "bdf4c82b-b3bd-4d57-8c2c-c99f1270577a",
		Name:              name,
		Completeness:      effects.CompletenessFull,
		StartingIntensity: effects.Intensity(1),
		Purpose:           game.Purpose{Draws: 1},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			var err error
			if effects.SourceIntensity(ctx) == 4 {
				err = effects.TakeExtraTurn{}.Apply(ctx)
			} else {
				err = effects.DrawCards{Player: item.Controller, N: 1}.Apply(ctx)
			}
			if err != nil {
				return err
			}
			return effects.IntensifyOwnedNamed{Name: name, N: 1}.Apply(ctx)
		},
	})
}
