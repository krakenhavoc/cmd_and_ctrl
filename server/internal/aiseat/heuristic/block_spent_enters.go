package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_spent_enters.go is Config.BlockDropsSpentEnters (#7637): a creature
// in a block is not priced for the enters trigger it has already used.
//
// A block prices a creature card by its board value, which adds a triggered
// row's worth for each trigger on it (blockerLoss, blockKillValue). "When
// this creature enters" fired as the creature came in and does nothing on
// the battlefield, so a Gray Merchant of Asphodel whose drain is spent is a
// 2/4. The engine marks such a row (AbilityRowView.Enters). With the switch
// on both sides of a block leave it out. A card that can enter again
// (blink, a bounce) is not read: the block prices what the body does where
// it stands.

// spentEntersDropped is c without the rows that trigger only as it enters,
// or c itself when it has none or the switch is off.
func (p *Policy) spentEntersDropped(c *protocol.CardView) *protocol.CardView {
	if !p.cfg.BlockDropsSpentEnters || c == nil {
		return c
	}
	n := 0
	for i := range c.AbilityRows {
		if c.AbilityRows[i].Enters {
			n++
		}
	}
	if n == 0 {
		return c
	}
	left := *c
	left.AbilityRows = make([]protocol.AbilityRowView, 0, len(c.AbilityRows)-n)
	for _, r := range c.AbilityRows {
		if !r.Enters {
			left.AbilityRows = append(left.AbilityRows, r)
		}
	}
	return &left
}
