package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vinesoul Spider — Creature — Elemental Spider {1}{G}, 3/2 (Alchemy: Duskmourn
// remix, S82 GAP7 f203, #6479):
//
//	"Reach
//	 At the beginning of your end step, put a random land card from your
//	 library into your graveyard."
//
// The land is chosen by the keyed pick stream among the land cards of your
// library and goes to the graveyard as a plain zone change, not a mill
// (CR 400.3). With no land in the library nothing happens.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "565056b0-bd8f-459a-9c6c-22e2661f0ccb",
		Name:            "Vinesoul Spider",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"reach"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Vinesoul Spider — put a random land card from your library into your graveyard",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.RandomLandInLibraryToGraveyard(ctx, ctx.Controller())
				}))),
		},
	})
}
