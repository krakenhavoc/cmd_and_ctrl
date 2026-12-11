package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// log_targets.go is the catalog half of ADR 0240 (Log Flume, S82 GAP12,
// #6479): "If a spell or ability you control targets one of them, it
// targets all of them."
//
// The engine stamps the extra targets on StackItem.LogTargets, beside the
// picks (Targets), each answering the clause of the pick it came with. A
// body that reads its picks by position (item.Targets[0], ClauseTarget,
// FirstLegalTarget, B16FirstLegalTargetCard) keeps reading exactly the
// picks, which is the right read for an effect that can affect only one
// object: an Aura spell, attaching, gaining control, fighting (owner
// answer Q37). The contract for every other effect is ADR 0240 §3: a target
// clause's effect applies to every ref answering it, so a body whose clause
// can apply to many objects (destroy, damage, pump, tap, counters, bounce,
// exile) reads TargetAndLogMates for the pick and applies the clause to
// each. Outside a log TargetAndLogMates is the pick alone, so a body moved
// onto it does exactly what it did before.

// TargetAndLogMates is the pick `t` followed by every creature the item
// targets for being in a log with it under the same clause that is still a
// legal target (CR 608.2b). A pick that is not a card has no log.
func (c *Context) TargetAndLogMates(t game.TargetRef) []uuid.UUID {
	out := []uuid.UUID{t.ID}
	if c.Item == nil || t.Kind != game.TargetCard {
		return out
	}
	for _, m := range c.Item.LogTargets {
		if m.Slot != t.Slot || m.Mode != t.Mode || m.Splice != t.Splice || m.ID == t.ID {
			continue
		}
		if c.IsTargetLegal(m) {
			out = append(out, m.ID)
		}
	}
	return out
}

// EachTargetAndLogMate applies `f` to the pick `t` and to each creature in
// a log with it that the item targets too (TargetAndLogMates), in that
// order, stopping at the first error.
func EachTargetAndLogMate(ctx *Context, t game.TargetRef, f func(id uuid.UUID) error) error {
	for _, id := range ctx.TargetAndLogMates(t) {
		if err := f(id); err != nil {
			return err
		}
	}
	return nil
}

// FirstLegalCardTargetRef is the item's first card target still legal
// (CR 608.2b) as the ref it is, so its clause can be read:
// B16FirstLegalTargetCard's pick.
func FirstLegalCardTargetRef(ctx *Context) (game.TargetRef, bool) {
	for _, t := range ctx.LegalTargets() {
		if t.Kind == game.TargetCard {
			return t, true
		}
	}
	return game.TargetRef{}, false
}
