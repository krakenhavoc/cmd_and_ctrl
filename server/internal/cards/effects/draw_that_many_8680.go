package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// draw_that_many_8680.go — "you may draw that many cards" on a trigger whose
// event carries the amount (Cold-Eyed Selkie, Starwinder: the combat damage
// dealt), as a declared step (#8680).

// DrawThatMany is "draw that many cards": the item's controller draws as many
// cards as its triggering event's Amount. The event is frozen on the item as
// the trigger is put on the stack (ADR 0041 P9), so a pump or shrink after
// the damage doesn't change it, and nothing else in the batch can either.
// The row's "you may" stays its OptionalPrompt (OptionalDrawThatMany), which
// the trigger-order check reads as it reads any optional draw.
type DrawThatMany struct{}

func (DrawThatMany) Apply(ctx *Context) error {
	if ctx.Item == nil || ctx.Item.Trigger == nil || ctx.Item.Trigger.Event.Amount <= 0 {
		return nil
	}
	return DrawCards{Player: ctx.Item.Controller, N: ctx.Item.Trigger.Event.Amount}.Apply(ctx)
}

// Its footprint is DrawCards' step, its count the event's Amount
// (AmountFromEvent): an item with no event amount is refused by the check.
func (DrawThatMany) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDraw, AmountFromEvent: true}, true
}
