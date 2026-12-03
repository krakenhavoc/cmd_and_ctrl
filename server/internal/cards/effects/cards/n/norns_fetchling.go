package cardsn

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Norn's Fetchling — Creature — Phyrexian Insect {1}{W}, 1/1 (Alchemy:
// Phyrexia: All Will Be One, S82 GAP7 batch f110, #6479):
//
//	"Toxic 1
//	 Corrupted — When Norn's Fetchling enters, conjure a card named Plains
//	 into your hand. If an opponent has three or more poison counters, you
//	 may seek a nonland card instead."
//
// Corrupted is read as the trigger resolves. When it holds, the controller
// is asked whether to seek a nonland card instead; a yes seeks it (seek.go,
// seam S7-03) and conjures nothing, a no conjures the Plains.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b613ab11-e173-4a68-8d0a-ac5f09a4db28",
		Name:            "Norn's Fetchling",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"toxic 1"},
		Purpose:         game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Norn's Fetchling — conjure a Plains into your hand (or seek a nonland card when corrupted)",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					if effects.SeedcoreCorrupted(ctx.Game, ctx.Controller(), uuid.Nil) {
						return effects.MayChoice{
							Question: "Norn's Fetchling — seek a nonland card instead of conjuring a Plains?",
							Then:     norrnsFetchlingInstead,
						}.Apply(ctx)
					}
					return norrnsFetchlingConjure(ctx)
				}))),
		},
	})
}

func norrnsFetchlingConjure(ctx *effects.Context) error {
	return effects.CheckConjure("Norn's Fetchling", effects.Conjure{Names: []string{"Plains"}, Zone: game.ZoneHand}).Apply(ctx)
}

var norrnsFetchlingInstead = effects.MayYesNo("confirm/norns-fetchling-seek-instead",
	func(ctx *effects.Context, _ game.ConfirmAnswer) error {
		return effects.Seek{N: 1, Match: effects.SeekNonland}.Apply(ctx)
	},
	func(ctx *effects.Context, _ game.ConfirmAnswer) error { return norrnsFetchlingConjure(ctx) })
