package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// threaten_declared.go is Config.DeclaredThreatensAreBrief (#9417): a
// trigger whose row declares that it holds its pick until end of turn
// (TargetPurpose.Threatens) is no steal that lasts.
//
// StealLeavesWithOwner (owner_leaves.go) prices a lasting steal from the
// opponent this turn's attack already kills at nothing, and tells a lasting
// steal by a label with "gain control of" and no "until end of turn".
// Hideous Taskmaster's label, "gain control of up to one creature each
// opponent controls", leaves the duration out. So every creature of the two
// opponents the bot was about to kill was priced at 0.00, no target
// included, and it took the first listed: a tapped Kiora's Follower, not
// the untapped 6/6 beside it.
//
// The row's own declaration is read before its label. threaten.go then
// prices the pick by the swing it adds.

// declaredThreaten reports whether the row of src's that asks for a target
// declares a control change until end of turn.
func (p *Policy) declaredThreaten(src *protocol.CardView, key string) bool {
	if !p.cfg.DeclaredThreatensAreBrief {
		return false
	}
	pu := triggerRowTargets(src, key)
	return pu != nil && slices.ContainsFunc(*pu.Targets, func(e protocol.TargetPurposeView) bool { return e.Threatens })
}
