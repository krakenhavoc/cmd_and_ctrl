package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// DoubleCountersOnThis is "double the number of <kind> counters on this
// creature" in a triggered ability's effect (CR 701.10e: put that many more
// counters on it): Mossborn Hydra's landfall and Primordial Hydra's
// upkeep (#8377). The count is the source's own as the step runs, and the
// counters are placed through AddCounter, so Hardened Scales and Doubling
// Season apply to the doubling as printed. Nothing for a source that has
// left the battlefield, or that has none. B23DoublePlusOneCountersOn is the
// same instruction for any permanent.
//
// Its footprint is game.FootprintDoubleCountersOnSource (ADR 0018's
// forty-fourth amendment): the source is read and written, as a counter
// on it is, so another item that touches the source keeps the prompt.
type DoubleCountersOnThis struct {
	Kind string
}

func (s DoubleCountersOnThis) Apply(ctx *Context) error {
	if s.Kind == "" || ctx.Item == nil {
		return nil
	}
	src := ctx.Source()
	if z := ctx.Game.FindCardZoneForEffect(src); z == nil || z.Kind != game.ZoneBattlefield {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(src)
	if !ok {
		return nil
	}
	n := c.Counters[s.Kind]
	if n <= 0 {
		return nil
	}
	return AddCounter{Target: src, Kind: s.Kind, N: n}.Apply(ctx)
}

// Footprint declares game.FootprintDoubleCountersOnSource (#8377).
func (s DoubleCountersOnThis) Footprint() (game.FootprintStep, bool) {
	return game.FootprintStep{Kind: game.FootprintDoubleCountersOnSource, Counter: s.Kind}, s.Kind != ""
}
