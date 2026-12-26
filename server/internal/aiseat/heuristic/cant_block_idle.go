package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cant_block_idle.go is #7627's Config.CantBlockNeedsBlocker: "target
// creature can't block this turn" does nothing on a creature that could
// not block this turn anyway.
//
// With PriceCantBlock off (it ships off, #4977) temporaryHarmValue reads
// a can't-block with no -N/-N as removal of its pick, whatever the pick
// is. Duct Crawler's "{1}{R}: Target creature can't block this creature
// this turn" was worth +16.89 on a Custodi Soulbinders that was already
// tapped, at a player with no untapped creature (judged52's
// judged-99c88904-1027-s3), and +9.03 on a tapped Gravewaker
// (judged-eb72e924-965-s3). Both positions pass only because the bot
// holds the activation for a later window, where the same price spends
// it.
//
// With the switch on such a pick is worth nothing when
//
//   - it is tapped: only an untapped creature can block (CR 509.1a), and
//     no untap step comes before the end of this turn;
//   - it already can't block (the `cant_block` restriction);
//   - this turn's blockers are already declared, or its combat is over
//     (CR 509.1: blocks are declared as the step begins).
//
// A declared -N/-N is still priced by whether it kills, and with
// PriceCantBlock on cant_block.go prices the pick before this is read
// (its openedAttack already skips a tapped pick).

// idleCantBlock reports whether pump is a bare can't-block that changes
// nothing on c this turn.
func (p *Policy) idleCantBlock(st *state, c *protocol.CardView, pump *protocol.PumpView) bool {
	if !p.cfg.CantBlockNeedsBlocker || c == nil || pump == nil || !pump.CantBlock {
		return false
	}
	if pump.Power != 0 || pump.Toughness != 0 || len(pump.Keywords) > 0 || len(pump.OneOf) > 0 || pump.CantBeBlocked {
		return false
	}
	return c.Tapped || hasRestriction(c, "cant_block") || blocksDeclaredStep(st.step) || combatOverStep(st.step)
}
