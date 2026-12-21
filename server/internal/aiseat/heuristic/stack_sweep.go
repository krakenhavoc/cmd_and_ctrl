package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// stack_sweep.go is #7070's Config.PriceStackSweeps: removal at a
// permanent that a declared sweep on the stack is about to take.
//
// stack_doom.go reads only the stack items that target a permanent, so
// a wipe never counted. In 3-seat 56601 A (round 13) the bot cast
// Mortify at a Benthic Anomaly with its own Wrath of God on the stack,
// and the Doubling Season and Parallel Lives it could have taken stayed
// to multiply the tokens that killed it. In 56002 A it cast Anguished
// Unmaking at a mana value 5 creature under its own Austere Command's
// "creatures with mana value 4 or greater" mode.
//
// The share a sweep removes is sacrifice.go's stackSweepShare, which
// reads the way the spell was cast (an alternative cost, the chosen
// modes) and the sweep's class, kind and amount. A permanent it takes
// whole is worth nothing to removal, and a partial share (a bounce, a
// partial sweep) scales the price. Either side's sweep counts, as the
// stack's other reads do, betting on the stack resolving.

// sweepLeaves is the share of permanent c that the declared sweeps on
// the stack leave, 1 with the config off or none touching it.
func (st *state) sweepLeaves(cfg Config, c *protocol.CardView) float64 {
	if !cfg.PriceStackSweeps || c == nil || len(st.view.StackItems) == 0 {
		return 1
	}
	return 1 - min(max(st.stackSweepShare(c), 0), 1)
}
