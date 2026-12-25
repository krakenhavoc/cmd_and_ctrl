package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// sacrifice_self_return.go is Config.SacrificeSeesReturn (#8144, bot106):
// a creature that brings itself back from the graveyard costs little to
// sacrifice.
//
// Bloodghast's landfall row declares that it returns itself
// (Purpose.SelfReturn, #7242). The discard path already credits that
// (DiscardSeesReturn, discard_return.go), and so do the block path
// (BlockKillReturns) and the clamp (#7619). A sacrifice still charged the
// whole body. Under The Eldest Reborn the bot gave up Viscera Seer, its
// only outlet, and kept Bloodghast (seed 10630002, turn 7). On its own turn
// it played its land with Carrion Feeder out and Bloodghast beside it,
// instead of sacrificing Bloodghast first for the land to bring back
// (turns 4 and 5).
//
// With the switch on, sacrificing a nontoken permanent the bot owns and
// controls, whose row returns it for a price the bot can pay
// (returnsItself), costs 1 − FuelRecast of what it cost before. That is
// the share a card cast again from the graveyard keeps everywhere else,
// and the share a discard of it is credited. An exile on the stack is not
// a sacrifice's concern here: exiledAnyway already prices the permanent
// at nothing.

// sacrificeReturnKeep is the share of c's sacrifice price the bot still
// pays: 1 − FuelRecast for a permanent that returns itself, else 1.
func (st *state) sacrificeReturnKeep(cfg Config, c *protocol.CardView) float64 {
	if !cfg.SacrificeSeesReturn || c == nil || c.IsToken || c.Controller != st.me || c.Owner != st.me || !st.returnsItself(c) {
		return 1
	}
	return 1 - min(max(cfg.FuelRecast, 0), 1)
}
