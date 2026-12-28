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

// SpeedCountersOnChosenTarget is "put X <kind> counters on target
// <whatever>, where X is your speed" (Ghirapur Grand Prix, #8545): the
// first card among the item's targets still legal as it resolves gets
// as many counters as its controller's speed then, and none with no
// speed. Its footprint is game.FootprintCounterOnTargets counted off
// that speed (FootprintStep.AmountFromSpeed).
type SpeedCountersOnChosenTarget struct {
	Kind string
}

func (s SpeedCountersOnChosenTarget) Apply(ctx *Context) error {
	n := YourSpeed(ctx.Game, ctx.Controller())
	if n <= 0 || s.Kind == "" {
		return nil
	}
	return CounterOnChosenTarget{Kind: s.Kind, N: n}.Apply(ctx)
}

func (s SpeedCountersOnChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnTargets, Counter: s.Kind, AmountFromSpeed: true}, s.Kind != ""
}

// CountersOnEachChosenTarget is "put N <kind> counters on each of [up to
// two] target <whatever>": every card among the item's targets that is
// still legal as it resolves (CR 608.2b) gets the counters (Vineshaper
// Mystic, Ivy Lane Denizen, #9069). Its footprint is
// game.FootprintCounterOnTargets, which describes every chosen target.
type CountersOnEachChosenTarget struct {
	Kind string
	N    int
}

func (s CountersOnEachChosenTarget) Apply(ctx *Context) error {
	if s.N <= 0 || s.Kind == "" {
		return nil
	}
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (AddCounter{Target: t.ID, Kind: s.Kind, N: s.N}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (s CountersOnEachChosenTarget) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintCounterOnTargets, N: s.N, Counter: s.Kind}, s.N > 0 && s.Kind != ""
}
