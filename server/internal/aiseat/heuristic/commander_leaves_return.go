package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// commander_leaves_return.go is Config.CommanderSkipsLeavesReturns
// (#8481), a limit on #7784's CommanderAwaitsReturn.
//
// The delayed_triggers queue also holds CR 610.3 "until" returns: "exile
// target nonland permanent until this leaves the battlefield" (Grasp of
// Fate, Aligned Hedron Network, Gelatinous Cube). Such a record has no
// `at` and no `on`: it is due when its source leaves the battlefield.
// When the source is an opponent's permanent, that return waits on the
// opponent's own enchantment or creature leaving, which it may never do.
// In seed 11111000 an opponent's Mirrormade copied Grasp of Fate and
// exiled Aminatou, Veil Piercer in round 5. The bot left her there for a
// return that never came, and she was never cast again.
//
// A Saga is the exception: it leaves by itself after its last chapter (a
// state-based action), so Summon: Ixion's exile is a return that comes. A
// source the bot controls is its own to remove, so that one waits too.

// leavesReturnStuck reports whether the delayed record d is an "until it
// leaves the battlefield" return whose source is on the battlefield under
// an opponent's control and is not a Saga.
func (st *state) leavesReturnStuck(d *protocol.DelayedTriggerView) bool {
	if d.At != "" || len(d.On) > 0 || d.Source == "" {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.InstanceID != d.Source {
			continue
		}
		if c.Controller == st.me {
			return false
		}
		return !strings.Contains(c.TypeLine, "Saga")
	}
	return false
}
