package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// variable_target_counts.go — the S82 seam "variable-target-counts"
// (#5458): a target count defined by text other than the announced X
// itself (CR 601.2c: the number of targets is fixed before they are
// chosen).
//
//   - "Exile up to twice X target cards from graveyards" (Erebos's
//     Intervention, #5514): UpToTwiceXTargets, CountFromX with
//     game.TargetSpec.XFactor 2.
//   - "{1}, Remove X ki counters from this creature: Tap X target
//     creatures" (Waxmane Baku, #5602): TargetsCountedByTheCountersRemoved,
//     game.TargetSpec.CountFromCountersRemoved.
//   - "Return up to X target cards from your graveyard to your hand, where
//     X is the number of black permanents target opponent controls as you
//     cast this spell" (Reap, #5628): UpToXTargetsReadOffAnotherPick,
//     game.TargetSpec.MaxFromPick bound from the anchor clause's player
//     (CR 601.2b makes that choice first).

// UpToTwiceXTargets marks `spec` "up to twice X target …": the announced
// X times two is the ceiling, and zero targets is legal. A spell's clause
// only. Mutates and returns the receiver.
func UpToTwiceXTargets(spec *game.TargetSpec) *game.TargetSpec {
	spec.CountFromX, spec.UpToX, spec.XFactor = true, true, 2
	return spec
}

// TargetsCountedByTheCountersRemoved marks `spec` "X target …", X being
// the number of counters the activated ability's cost removes. Mutates
// and returns the receiver.
func TargetsCountedByTheCountersRemoved(spec *game.TargetSpec) *game.TargetSpec {
	spec.CountFromCountersRemoved = true
	return spec
}

// UpToXTargetsReadOffAnotherPick marks `spec` "up to X target …, where X
// is <rule> of target <player>", the player being the pick of the clause
// at `anchorSlot` of the same statement, which must come first. Mutates
// and returns the receiver.
func UpToXTargetsReadOffAnotherPick(spec *game.TargetSpec, anchorSlot int, rule game.PickCount) *game.TargetSpec {
	spec.Min, spec.Max = 0, 0
	spec.MaxFromPick, spec.MaxFromPickSlot = rule, anchorSlot
	return spec
}

// checkVariableTargetCounts is Register's guard for the three shapes: each
// is bound only where the engine binds it.
func checkVariableTargetCounts(spec Spec) {
	name := spec.Name
	clauses := func(t *game.TargetSpec, f func(i int, c *game.TargetClause)) {
		if t == nil {
			return
		}
		for i := 0; i < t.ClauseCount(); i++ {
			f(i, t.Clause(i))
		}
	}
	spell := func(t *game.TargetSpec, statement string) {
		clauses(t, func(i int, c *game.TargetClause) {
			if c.XFactor > 1 && !c.CountFromX {
				panic(fmt.Sprintf("effects.Register: %q %s clause %d multiplies an X it does not count by — build it with UpToTwiceXTargets", name, statement, i))
			}
			if c.CountFromCountersRemoved {
				panic(fmt.Sprintf("effects.Register: %q %s clause %d counts the counters removed on a spell — only an activated ability's cost removes them", name, statement, i))
			}
			if !c.MaxFromPick.IsZero() {
				if c.MaxFromPickSlot < 0 || c.MaxFromPickSlot >= i {
					panic(fmt.Sprintf("effects.Register: %q %s clause %d reads its ceiling off clause %d, which is not an earlier clause", name, statement, i, c.MaxFromPickSlot))
				}
				if a := t.Clause(c.MaxFromPickSlot); !a.Players || len(a.Zones) > 0 || a.Max != 1 {
					panic(fmt.Sprintf("effects.Register: %q %s clause %d reads its ceiling off clause %d, which is not a one-player clause", name, statement, i, c.MaxFromPickSlot))
				}
				if c.CountFromX || c.CountFromKicks || !c.MaxFrom.IsZero() {
					panic(fmt.Sprintf("effects.Register: %q %s clause %d has two target counts", name, statement, i))
				}
			}
		})
	}
	spell(spec.Targets, "target")
	if spec.Modes != nil {
		for _, o := range spec.Modes.Options {
			clauses(o.Targets, func(i int, c *game.TargetClause) {
				if !c.MaxFromPick.IsZero() {
					panic(fmt.Sprintf("effects.Register: %q mode clause %d reads its ceiling off another pick — only a card-level statement is bound", name, i))
				}
			})
			spell(o.Targets, "mode")
		}
	}
	other := func(t *game.TargetSpec, what string, removes bool) {
		clauses(t, func(i int, c *game.TargetClause) {
			if c.XFactor > 1 || !c.MaxFromPick.IsZero() {
				panic(fmt.Sprintf("effects.Register: %q %s clause %d has a spell-only target count", name, what, i))
			}
			if c.CountFromCountersRemoved && (!removes || c.CountFromX) {
				panic(fmt.Sprintf("effects.Register: %q %s clause %d counts the counters removed, but its cost removes no variable number of counters", name, what, i))
			}
		})
	}
	for _, a := range spec.Activated {
		rc := a.Cost.RemoveCounters
		other(a.Targets, "activated ability "+a.Label, rc != nil && rc.Variable)
	}
	for i, t := range spec.Triggered {
		other(t.Targets, fmt.Sprintf("trigger %d", i), false)
	}
}
