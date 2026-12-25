package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CounterOnEachCreatureYouControl is "put N +1/+1 counters on each
// creature you control" in a triggered ability's effect (Cathars'
// Crusade, #8341): every creature the item's controller controls as the
// item resolves, read through the layers, each counter placed as
// B11PutCountersOnEachCreatureYouControl places it. N below 1 is 1.
//
// Its footprint is game.FootprintCounterOnEachCreature (ADR 0018's
// forty-first amendment): each such creature is written, and the set is
// read, so another item that can put a permanent onto the battlefield
// under the controller keeps the prompt.
type CounterOnEachCreatureYouControl struct {
	N int
}

func (s CounterOnEachCreatureYouControl) n() int {
	if s.N < 1 {
		return 1
	}
	return s.N
}

func (s CounterOnEachCreatureYouControl) Apply(ctx *Context) error {
	if ctx.Item == nil {
		return nil
	}
	return B11PutCountersOnEachCreatureYouControl(ctx.Game, ctx.Item, s.n())
}

func (s CounterOnEachCreatureYouControl) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnEachCreature, N: s.n(), Counter: game.CounterPlusOne}, true
}
