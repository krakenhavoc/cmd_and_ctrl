package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fearsome Whelp — Creature — Dragon {1}{R}, 1/1 (Alchemy: Innistrad, S82
// GAP8 g005, #6479):
//
//	"Flying
//	 At the beginning of your end step, each Dragon card in your hand
//	 perpetually gains "This spell costs {1} less to cast.""
//
// "Dragon" is a word of the card's text (CR 612.2), read through it; a
// changeling card in the hand is a Dragon card.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "87a6c8f4-505e-4e5e-831a-5fb02dffd005",
		Name:            "Fearsome Whelp",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Fearsome Whelp — each Dragon card in your hand perpetually gains \"This spell costs {1} less to cast.\"",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					dragon := ctx.TextSubtype("Dragon")
					return effects.Gap8HandCardsPerpetuallyCostLess(ctx, ctx.Controller(), func(c game.Card) bool { return c.HasSubtype(dragon) }, 1)
				}))),
		},
	})
}
