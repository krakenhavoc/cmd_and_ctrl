package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// leaving_home.go is Config.HomeSkipsLeaving (#9988): a creature of the
// bot's that a waiting delayed trigger removes this turn is not a blocker
// at home.
//
// In look24's seed 2424000 (round 8) mono-red-aggro sat on 3 life and
// unearthed Molten Gatekeeper for "its attack this turn and its enters
// effect". In declare attackers it passed, and the hasty 2/3 never
// attacked: the attack reserve and keepValue counted it as a body at home
// for the crack-back. Unearth's delayed trigger exiles it at the end step,
// and the view says so (delayed_triggers[].removes), so it blocks nothing
// and its attack costs nothing.
//
// With the switch on, leavesHome (goad_crack.go) reports such a creature,
// as it reports one that owes an attack or goes back to its owner first:
// homeBlockers leaves it out, so reserveBodies, the crack-back and
// keepValue don't count it, and the reserve doesn't hold it back. The read
// is host_leaves.go's leavingHow (#7865): a trigger at the end step, end
// of combat or cleanup that exiles, sacrifices or returns the creature.
// Only the battlefield and the delayed triggers, which every seat sees,
// are read.

// leavesBeforeBlocks reports whether c, a creature of the bot's, is taken
// off the battlefield by a waiting delayed trigger before any opponent's
// combat.
func (st *state) leavesBeforeBlocks(c *protocol.CardView) bool {
	return st.readLeaving && c != nil && c.Controller == st.me && st.leavingHow(c) != ""
}
