package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_returns.go is Config.BlockKillReturns (#7637): killing an attacker
// that comes back by itself is not worth a card.
//
// Bloodghast returns from the graveyard whenever its owner plays a land. The
// bot traded a Goblin token for one at 30 life (judged-21452f36-1882-s1),
// pricing the kill as a card gone for good. The card now says so on the
// trigger (Purpose.ReturnsSource on a triggered row, the word an activated
// graveyard row already uses, #7009). With the switch on, a block that kills
// such an attacker gains nothing for the kill: it is back for its
// controller's next attack. The damage the block saves, and what the blocker
// costs, are priced as before. A token of it does not come back.

// returnsByItself reports whether c, once dead, comes back to the
// battlefield on a trigger of its own.
func returnsByItself(c *protocol.CardView) bool {
	if c == nil || c.IsToken || c.Unimplemented {
		return false
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.ReturnsSource == "battlefield" {
			return true
		}
	}
	return false
}
