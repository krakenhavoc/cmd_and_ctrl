package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// passing_control.go is Config.PricePassingControl (#6924): a permanent
// whose control passes to the next player each upkeep is priced as the
// opponent's threat it becomes, even while the bot holds it.
//
// Alexios, Deimos of Kosmos ("at the beginning of each player's upkeep,
// that player gains control of Alexios") was priced by whoever held it
// at the moment. In #3615's round 13 lost games the bot held it, read it
// as its own creature, and passed on Beast Within at it (E 13001 sw
// round 10); the next upkeep it came back as an opponent's 8/8 trampler
// and killed the bot. The card now declares ControlPassesEachUpkeep.
//
// With the switch on, a removal pick of such a permanent the bot
// controls is priced as a pick of an opponent's: cardTargetValue and
// damageCardValue give it the removal price, a harmful pick of it is not
// charged as the loss of the bot's own permanent (pricedTargetsHarm,
// castRemovesOwn, ownRemovalReturnValue), and what the removal gives its
// controller (Beast Within's 3/3) is the bot's gain. Everything else
// (attacks, blocks, the board's strength) still reads it as the bot's
// creature while it holds it, as it is.

// passesAway reports whether c is a permanent of the bot's whose
// control passes on at the next upkeep, priced as an opponent's.
func (st *state) passesAway(c *protocol.CardView) bool {
	return st.passingControl && c != nil && c.Controller == st.me && !c.Unimplemented &&
		c.Purpose != nil && c.Purpose.ControlPassesEachUpkeep
}
