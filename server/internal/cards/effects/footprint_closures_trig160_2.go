package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_closures_trig160_2.go — a closure trig160's audit found asking
// where the order can't matter (#10105), as a Do step that declares its
// footprint. It does what the closure it replaces did.

// CreateThatManyTokens is "create that many <token>s" on a row whose
// triggering event carries the number (Hornet Nest's "Whenever this
// creature is dealt damage, create that many 1/1 green Insect creature
// tokens with flying and deathtouch", whose AtBatchEnd gathers the damage
// into one event): the item's controller creates Trigger.Event.Amount
// tokens, and none without a trigger event or an amount.
//
// Its footprint is a game.FootprintCreateToken with AmountFromEvent: the
// amount was fixed as the trigger was put on the stack.
type CreateThatManyTokens struct {
	Template game.Card
}

func (s CreateThatManyTokens) Apply(ctx *Context) error {
	item := ctx.Item
	if item == nil || item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
		return nil
	}
	return CreateToken{Template: s.Template, N: item.Trigger.Event.Amount}.Apply(ctx)
}

func (s CreateThatManyTokens) Footprint() (game.FootprintStep, bool) {
	step := game.FootprintTokenStep(game.FootprintCreateToken, 1, s.Template)
	step.AmountFromEvent = true
	return step, true
}
