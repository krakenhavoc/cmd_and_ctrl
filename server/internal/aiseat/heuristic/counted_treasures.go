package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counted_treasures.go is #6655's Config.PriceCountedTreasures: an enters
// trigger that makes a Treasure for each permanent of a kind the
// opponents control is priced by that count.
//
// Dockside Extortionist was a 1/2 body with one triggered row, so on turn
// 2 the bot cast Timber Paladin, a bare 1/1, over three Treasures
// (judged-0a82d23b-266-s3). The card declares what it counts
// (Purpose.EntersTreasuresPer), and each Treasure is worth TokenWeight,
// as a declared printed count of tokens is. With nothing to count, the
// row that was priced as live is worth nothing.

// countedTreasures is how many Treasures c's enters trigger would make on
// this board, 0 for a card that declares none.
func (p *Policy) countedTreasures(st *state, c *protocol.CardView) int {
	if !p.cfg.PriceCountedTreasures || c == nil || c.Unimplemented || c.Purpose == nil || c.Purpose.EntersTreasuresPer == "" {
		return 0
	}
	kinds := strings.Split(c.Purpose.EntersTreasuresPer, ",")
	n := 0
	for _, b := range st.bfCards() {
		if b.Controller != st.me && slices.ContainsFunc(kinds, func(k string) bool { return isType(b, k) }) {
			n++
		}
	}
	return n
}

// countedTreasuresValue is what the trigger adds to c's cast price.
func (p *Policy) countedTreasuresValue(st *state, c *protocol.CardView) float64 {
	if n := p.countedTreasures(st, c); n > 0 {
		return p.cfg.TokenWeight * float64(n)
	}
	if !p.cfg.PriceCountedTreasures || c == nil || c.Unimplemented || c.Purpose == nil || c.Purpose.EntersTreasuresPer == "" {
		return 0
	}
	row := st.w.RowTriggered
	if isCreature(c) {
		row *= st.w.SickCreature // as resolvedValueFor priced it
	}
	return -row
}
