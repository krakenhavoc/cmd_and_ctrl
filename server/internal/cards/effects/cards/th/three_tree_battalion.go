package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Three Tree Battalion — Instant {3}{W} (Alchemy: Baldur's Gate, set hbg;
// S82 GAP7 batch f183, #6479):
//
//	"Look at the top six cards of your library. You may put a creature card
//	 with mana value 3 or less from among them onto the battlefield, then
//	 conjure a duplicate of that card onto the battlefield. The duplicate
//	 perpetually has base power and toughness 1/1. Put the rest on the bottom
//	 of your library in a random order."
//
// The look and the optional put are Emergent Woodwurm's (PutFromLibraryOnto
// Battlefield); the tail then conjures a duplicate (S7-13) of the card that
// entered, onto the battlefield, with base 1/1 as a perpetual change (S7-04),
// and puts the rest on the bottom in a random order. Nothing entered, nothing
// is conjured: "that card" is the one put.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0b5af0a4-e22c-4250-8f10-54b4bff808e4",
		Name:         "Three Tree Battalion",
		Purpose:      game.Purpose{Answers: game.AnswerPump | game.AnswerMakesBlocker},
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.PutFromLibraryOntoBattlefield{
				Player:   item.Controller,
				Cards:    ctx.Game.LookAtTopOfLibraryForEffect(item.Controller, 6),
				Match:    effects.And(effects.Creature(), effects.ManaValueLE(3)),
				Max:      1,
				Optional: true,
				Label:    "Three Tree Battalion — you may put a creature card with mana value 3 or less from among them onto the battlefield",
				ThenTail: threeTreeBattalionDuplicate,
			}.Apply(ctx)
		},
	})
}

// threeTreeBattalionDuplicate is the put's tail: a duplicate of the card that
// entered, then the rest on the bottom. An on-disk key.
var threeTreeBattalionDuplicate = effects.PutFromLibraryTail("s82-gap7-f183/three-tree-battalion-duplicate", func(ctx *effects.Context, res effects.PutFromLibraryResult) error {
	if len(res.Entered) > 0 {
		if _, err := effects.ConjureDuplicates(ctx, res.Player, game.ZoneBattlefield, ctx.Tail(threeTreeBattalionBase), res.Entered[0]); err != nil {
			return err
		}
	}
	return effects.PutRestOnBottomInRandomOrder(ctx.Game, res)
})

// threeTreeBattalionBase is "The duplicate perpetually has base power and
// toughness 1/1". An on-disk key.
var threeTreeBattalionBase = effects.PerpetualOnDuplicates("s82-gap7-f183/three-tree-battalion-base", func(*effects.Context) []game.Mod {
	return game.SetBasePTMods(1, 1)
})
