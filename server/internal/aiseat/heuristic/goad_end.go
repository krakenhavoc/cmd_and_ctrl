package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// goad_end.go is #7535's Config.GoadEndNoThreat.
//
// A goad schedules a legacy "goad — the goad ends" trigger for its
// goader's next turn. In this engine the goads it names have already
// ended when it resolves, so it does nothing, but the creatures it lists
// ride in the item's targets. Every reader of the stack took it for an
// opponent's ability aimed at them: after Agitator Ant, Walking Ballista
// was "dying anyway" and fired its last counter at a player. The wire
// marks the item (ends_only_expired_goads), and the bot reads no target
// in it, as smart auto-pass does (#7228).

// withoutGoadEndTargets is v with the targets of every such item
// dropped. The caller's stack is not written.
func withoutGoadEndTargets(v protocol.GameView) protocol.GameView {
	copied := false
	for i := range v.StackItems {
		if !v.StackItems[i].EndsOnlyExpiredGoads {
			continue
		}
		if !copied {
			v.StackItems = slices.Clone(v.StackItems)
			copied = true
		}
		v.StackItems[i].Targets = nil
	}
	return v
}
