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

// The other rows that fire once, as the creature is cast or turned face up,
// are left out the same way (#7619).

// rowSpent reports whether a row of a permanent on the battlefield has had
// its one chance to trigger (AbilityRowView.Spent). Enters says it too, for a
// view older than Spent.
func rowSpent(r *protocol.AbilityRowView) bool { return r.Spent || r.Enters }

// spentEntersDropped is c without the rows that rowSpent marks,
// or c itself when it has none or the switch is off.
func (p *Policy) spentEntersDropped(c *protocol.CardView) *protocol.CardView {
	if !p.cfg.BlockDropsSpentEnters {
		return c
	}
	return spentRowsDropped(c)
}

// spentRowsDropped is c without the rows that rowSpent marks, or c itself
// when it has none.
func spentRowsDropped(c *protocol.CardView) *protocol.CardView {
	if c == nil {
		return c
	}
	n := 0
	for i := range c.AbilityRows {
		if rowSpent(&c.AbilityRows[i]) {
			n++
		}
	}
	if n == 0 {
		return c
	}
	left := *c
	left.AbilityRows = make([]protocol.AbilityRowView, 0, len(c.AbilityRows)-n)
	for i := range c.AbilityRows {
		if r := &c.AbilityRows[i]; !rowSpent(r) {
			left.AbilityRows = append(left.AbilityRows, *r)
		}
	}
	return &left
}
