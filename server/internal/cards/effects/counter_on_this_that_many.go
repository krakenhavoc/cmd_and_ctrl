package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// CounterOnThisThatMany is "put that many <kind> counters on this
// creature", where "that many" is the triggering event's amount: the life
// gained (Ageless Entity) or the damage prevented (Selfless Squire). The
// counters go on the source only while it is still the permanent that
// triggered (CR 400.7), and an amount of zero or less places none.
//
// Its footprint is game.FootprintCounterOnSource with AmountFromEvent
// (#8726): the event is fixed as the trigger is put on the stack, so the
// count is a constant of the item.
type CounterOnThisThatMany struct {
	Kind string
}

func (s CounterOnThisThatMany) Apply(ctx *Context) error {
	item := ctx.Item
	if s.Kind == "" || item == nil || item.Trigger == nil || item.Trigger.Event.Amount <= 0 || !SourceIsStillThisPermanent(ctx.Game, item) {
		return nil
	}
	return CounterOnThis{Kind: s.Kind, N: item.Trigger.Event.Amount}.Apply(ctx)
}

func (s CounterOnThisThatMany) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnSource, Counter: s.Kind, AmountFromEvent: true}, s.Kind != ""
}
