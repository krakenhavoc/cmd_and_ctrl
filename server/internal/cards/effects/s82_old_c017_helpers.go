package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// PutThatManyCountersOnThisFromTheEvent is "put that many +1/+1 counters on
// this creature": the amount is the triggering event's (a life gain or a
// damage event), read as the trigger resolves. Kavu Predator's.
func PutThatManyCountersOnThisFromTheEvent(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	return CounterOnThis{Kind: "+1/+1", N: item.Trigger.Event.Amount}.Apply(NewContext(g, item))
}
