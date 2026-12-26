package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_own_resolutions.go — a row that does one thing for its first
// resolutions each turn and another after them (#8534, ADR 0018's
// seventy-second amendment).

// WhileResolvedAtMost is "if this is the first [or second …] time this
// ability has resolved this turn, <Then>. Otherwise, <Otherwise>" (Rose
// Room Treasurer): Then runs while the engine's per-object tally of the
// item's own row (Game.ResolvedThisTurn, keyed on its stack label, the
// resolution in progress counted) is N or less, and Otherwise after it.
// Otherwise may be nil.
//
// Its footprint is a game.FootprintCondOwnResolutionsAtMost read, then
// every Then step's. Otherwise is not described: the check reads the
// item only when every item of its row in the batch resolves within the
// first N (game.ownResolutionsPastLocked), so Otherwise can't run.
type WhileResolvedAtMost struct {
	N         int
	Then      []Applier
	Otherwise Applier
}

func (s WhileResolvedAtMost) Apply(ctx *Context) error {
	item := ctx.Item
	if item != nil && ctx.Game.ResolvedThisTurn(item.SourceCardID, item.Label) <= s.N {
		for _, step := range s.Then {
			if err := step.Apply(ctx); err != nil {
				return err
			}
		}
		return nil
	}
	if s.Otherwise == nil {
		return nil
	}
	return s.Otherwise.Apply(ctx)
}

func (s WhileResolvedAtMost) footprints() ([]game.FootprintStep, bool) {
	if s.N <= 0 || len(s.Then) == 0 {
		return nil, false
	}
	out := []game.FootprintStep{CondStep(game.FootprintCondOwnResolutionsAtMost, s.N)}
	for _, step := range s.Then {
		more, ok := StepFootprints(step)
		if !ok {
			return nil, false
		}
		out = append(out, more...)
	}
	return out, true
}
