package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CounterOnChosenTarget is "put N <kind> counters on [up to one] target
// <whatever>": the first card among the item's targets that is still
// legal as it resolves (CR 608.2b) gets the counters, or nothing does
// (Strixhaven Rivalry's and Ten Wizards Mountain's "put a +1/+1 counter
// on up to one target creature", #8089). Its footprint is
// game.FootprintCounterOnTargets.
type CounterOnChosenTarget struct {
	Kind string
	N    int
}

func (s CounterOnChosenTarget) Apply(ctx *Context) error {
	if s.N <= 0 || s.Kind == "" {
		return nil
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		return AddCounter{Target: t.ID, Kind: s.Kind, N: s.N}.Apply(ctx)
	}
	return nil
}

func (s CounterOnChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnTargets, N: s.N, Counter: s.Kind}, s.N > 0 && s.Kind != ""
}
