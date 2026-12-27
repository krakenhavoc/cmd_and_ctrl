package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// OffspringCopyOfThis is offspring's "create a 1/1 token copy of it"
// (CR 702.175a), the body of a printed OffspringToken row: one token copy
// of the item's source, as it is or as it last existed (CR 608.2h), except
// it's 1/1.
//
// Its footprint is the one the granted keyword's body declares
// (game.FootprintCreateTokenCopyOfSource, #8488), marked OnlyIfCast: the
// row it is on fires only for a permanent whose offspring cost was paid,
// so a token copy, which was never cast, carries the row and never makes a
// token of its own.
type OffspringCopyOfThis struct{}

func (OffspringCopyOfThis) Apply(ctx *Context) error {
	return CreateTokenCopy{
		Controller: ctx.Item.Controller,
		Copy:       ctx.Item.SourceCardID,
		N:          1,
		Except:     OffspringOneOne,
	}.Apply(ctx)
}

// Footprint: one token copy of the item's source.
func (OffspringCopyOfThis) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfSource, N: 1, OnlyIfCast: true}, true
}
