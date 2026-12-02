package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Erratic Mutation — Instant {2}{U} (Planar Chaos, #5595, S82 gap batch d082):
//
//	"Choose target creature. Reveal cards from the top of your library until you
//	 reveal a nonland card. That creature gets +X/-X until end of turn, where X is
//	 that card's mana value. Put all cards revealed this way on the bottom of your
//	 library in any order."
//
// Treasure Hunt's reveal-until (a token is revealed but never the hit), the
// mana value read off the revealed card (an {X} in a library card's cost is 0,
// CR 202.3e), a +X/-X until end of turn, and then every revealed card on the
// bottom in an order its controller picks. With no nonland card in the library
// X is 0. A spell whose target is gone does nothing, so nothing is revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "26e01261-2cf1-4746-b066-c2e65e7882d7",
		Name:         "Erratic Mutation",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			run, hit := effects.RevealUntil(ctx, item.Controller, func(c game.Card) bool { return !c.IsLand() },
				"Erratic Mutation — revealed until a nonland card")
			x := 0
			if hit != uuid.Nil {
				if c, found := ctx.Game.LookupCardForEffect(hit); found {
					x = c.ManaValue()
				}
			}
			if err := (effects.BoostUntilEOT{Target: id, Power: x, Toughness: -x, Label: "Erratic Mutation — +X/-X"}).Apply(ctx); err != nil {
				return err
			}
			return effects.PutInLibraryInAnyOrder{
				Cards:     run,
				From:      game.ZoneLibrary,
				Placement: game.LibraryPlaceBottom,
				Label:     "Erratic Mutation — put the revealed cards on the bottom of your library in any order",
			}.Apply(ctx)
		},
	})
}
