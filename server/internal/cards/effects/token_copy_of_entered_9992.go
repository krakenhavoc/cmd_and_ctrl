package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// token_copy_of_entered_9992.go — "create a token that's a copy of it",
// where "it" entered and triggered the item, as a Do step that declares its
// footprint (Miirym, Sentinel Wyrm, #9992).

// CreateTokenCopyOfTheEntered is "create a token that's a copy of it" for
// an entry trigger's "it": the permanent the triggering entry put onto the
// battlefield, copied from its last-known values if it has left. With
// NotLegendary the copy is made "except the token isn't legendary". Its
// footprint is game.FootprintCreateTokenCopyOfEntered.
type CreateTokenCopyOfTheEntered struct {
	NotLegendary bool
}

func (s CreateTokenCopyOfTheEntered) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil {
		return nil
	}
	c := CreateTokenCopy{
		Controller: ctx.Item.Controller,
		Copy:       ctx.Item.Trigger.Event.CardID,
		N:          1,
	}
	if s.NotLegendary {
		c.Except = func(t *game.Card) {
			t.TypeLine = RemoveLegendaryFromTypeLine(t.TypeLine)
		}
	}
	return c.Apply(ctx)
}

func (s CreateTokenCopyOfTheEntered) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCreateTokenCopyOfEntered, N: 1, TokenNotLegendary: s.NotLegendary}, true
}
