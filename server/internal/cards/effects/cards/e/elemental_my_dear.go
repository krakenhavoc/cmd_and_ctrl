package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Elemental, My Dear — Sorcery {X}{U}{U} (Unknown Event, S82 gap7 f056,
// #6479):
//
//	"Investigate X times, then create an 0/0 Blue Elemental creature token.
//	 Put +1/+1 counters on that token equal to the number of Clues you
//	 control."
//
// X Clues first (each an investigate, CR 701.16), then the token; the
// counters go on it as a separate action once it exists (so a counter
// replacement sees them), counted then, the new Clues included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0be72320-f870-486b-a3fb-128024a958ec",
		Name:         "Elemental, My Dear",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Purpose:      game.Purpose{Tokens: 1, CreatureTokens: 1},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.Investigate{N: ctx.X()}).Apply(ctx); err != nil {
				return err
			}
			return ctx.Game.CreateTokensKeyedForEffect(game.TokenCreation{
				Controller: item.Controller,
				Source:     item.SourceCardID,
				Groups: []game.TokenGroup{{
					Template: ctx.TextToken(effects.TokenCard("0/0 blue Elemental")),
					Count:    1,
				}},
			}, ctx.ItemTail(elementalMyDearCounters))
		},
	})
}

// elementalMyDearCounters puts the +1/+1 counters on the new Elemental, equal
// to the Clues its controller controls. An on-disk key.
var elementalMyDearCounters = effects.CardTail("elemental-my-dear/counters", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	n := len(effects.PermanentsControlledByMatching(ctx.Game, ctx.Controller(), effects.Subtype("Clue")))
	if n <= 0 {
		return nil
	}
	return effects.AddCounter{Target: o.IDs[0], Kind: game.CounterPlusOne, N: n}.Apply(ctx)
})
