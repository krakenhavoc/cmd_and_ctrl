package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_sweep.go is Config.StackTriggerSweeps (#7803, judged56): a
// triggered stack item's declared sweep counts wherever a spell's does.
//
// stackSweepShare and itemDooms read a sweep only from a spell on the
// stack, so a permanent's own sweep trigger doomed nothing. In seed
// 7960305 (round 9) the bot cast Bane of Progress with Lobelia untapped
// and Forger's Foundry its only artifact, and passed while the enters
// trigger ("destroy all artifacts and enchantments") was on the stack:
// the Foundry died for nothing where Lobelia's {T}, sacrifice an
// artifact, drained each opponent for 2. With the trigger read, the
// Foundry is dying anyway and the sacrifice costs nothing.

// triggerSweep is the sweep triggered stack item it declares, nil with
// the config off, for any other item, or when it declares none. Its
// source is read on the battlefield; a source that has left is not
// seen.
func (st *state) triggerSweep(it *protocol.StackItemView) *protocol.SweepView {
	if !st.triggerSweeps || it == nil || it.Kind != "triggered" {
		return nil
	}
	return aiseat.TriggeredItemSweep(st.bf[it.SourceCardID], it)
}
