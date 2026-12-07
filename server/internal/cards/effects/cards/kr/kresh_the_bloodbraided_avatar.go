package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kresh the Bloodbraided Avatar — Vanguard (MTGO Vanguard, S82 GAP8 g048,
// seam S8-30, #6479):
//
//	"Whenever a creature you control is devoured, create an X/X green Ooze
//	 creature token, where X is the devoured creature's power."
//
// A trigger of a vanguard, working from its owner's command zone (ADR
// 0232): one trigger per creature its owner controlled that a devour
// sacrificed (game.EventDevoured, emitted for each creature as a devour
// sacrifices it, CR 702.82a, whoever's devouring permanent it was). X is
// the creature's power as it last existed on the battlefield (CR 608.2h),
// carried on the event and kept on the trigger as it triggers.
//
// No simplification.
func init() {
	const label = "Kresh the Bloodbraided Avatar — create an X/X green Ooze, where X is the devoured creature's power"
	t := effects.On(game.EventDevoured, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return source != nil && ev.Actor == source.Controller
	}, label, func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		x := item.Params.Amount
		tok := ctx.TextToken(effects.TokenCard("0/0 green Ooze"))
		tok.Power, tok.Toughness = x, x
		return g.CreateTokenForEffect(ctx.Controller(), tok, 1)
	})
	t.Build = func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) *game.StackItem {
		item := game.NewTriggeredItem(source, label)
		item.Params.Amount = ev.Amount
		return item
	}
	effects.Register(effects.Spec{
		OracleID:     "545661d2-e2bd-4823-9cd3-90a8821cde51",
		Name:         "Kresh the Bloodbraided Avatar",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered:    []game.TriggeredAbility{t},
	})
}
