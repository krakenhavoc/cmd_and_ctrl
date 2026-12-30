package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CopyTheEnteredForItsController is "its controller creates a token
// that's a copy of that creature" on a trigger that watches a permanent
// entering (Isle of Vesuva, #8089): the entered permanent, as it is or as
// it last existed on the battlefield if it has left (CR 608.2h), is copied
// by its copiable values (CR 707.2), and the token is made for that
// permanent's controller. With no entered permanent the step does nothing.
// Its footprint is game.FootprintCreateTokenCopyOfSubject, which reads the
// copy only while that controller is the item's.
type CopyTheEnteredForItsController struct{}

func (CopyTheEnteredForItsController) Apply(ctx *Context) error {
	g, item := ctx.Game, ctx.Item
	if item.Trigger == nil {
		return nil
	}
	entered, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
	if !ok {
		return nil
	}
	tmpl, ok := TokenCopyTemplate(g, entered.InstanceID)
	if !ok {
		return nil
	}
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: entered.Controller,
		Source:     item.SourceCardID,
		Groups:     []game.TokenGroup{{Template: CopiedToken(tmpl), Count: 1}},
	}, game.KeyedTail{})
}

func (CopyTheEnteredForItsController) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfSubject, N: 1}, true
}
