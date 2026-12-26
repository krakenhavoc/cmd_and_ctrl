package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_ramp.go is Config.CastWaitsForOwnRamp (#8397): a cast waits while
// one of the bot's own items on the stack makes Treasures or untapped lands
// as it resolves.
//
// #6696's CastWaitsForOwnStack (cast_own_stack.go) holds a cast while the
// stack holds only the bot's own items and one of its abilities adds mana
// ("add {") or draws, #7015 added a land search and #8035 a rock or dork
// spell. Treasures and untapped lands from a spell add the turn's mana just
// as well, and none of them was read. In bot150's scan (seed 1505001, turn
// 7, seat 3) the bot cast Rain of Riches, then Starstorm for X=4 in
// response, with nothing of anyone else's on the stack: the two Treasures
// the Rain makes were not there to pay for X, and the Starstorm was not the
// turn's first spell cast with Treasure mana, so it lost the cascade the
// Rain gives. Holding the cast for the spell alone is not enough, since the
// Rain's entry trigger ("create two Treasure tokens") is next on the stack
// and the regexp in cast_own_stack.go reads no Treasure. Priority comes back
// once each item resolves (CR 117.3b), with the same casts on offer and the
// new mana.
//
// What is read:
//
//   - a permanent spell whose entry row declares `enters_treasures` (only
//     Treasures it is sure to make untapped, #7871) or whose card declares
//     `enters_treasures_per` (Dockside Extortionist);
//   - an instant or sorcery that declares `lands_untapped` (Harrow, Nature's
//     Lore); a Rampant Growth's tapped land adds nothing this turn;
//   - that permanent's entry trigger, once it is on the stack: the item's
//     label ends with the label of the source's `enters` row that declares
//     `enters_treasures` ("Rain of Riches — create two Treasure tokens").
//
// Other Treasure triggers are left alone. A combat-damage Treasure (Malcolm,
// Professional Face-Breaker) comes with the turn's casts already planned,
// and the strength suite's windfall-discarding-a-spare-land wants Unexpected
// Windfall cast with two of Malcolm's on the stack.
//
// No Treasure is counted while a permanent makes the bot's artifacts enter
// tapped (Kismet, Root Maze, plan_treasures.go's artifactsEnterTapped).

// itemAddsRamp reports whether stack item it, the bot's own, makes
// Treasures or untapped lands for it as it resolves.
func (st *state) itemAddsRamp(it *protocol.StackItemView) bool {
	if it.Kind != "spell" {
		return it.Kind == "triggered" && st.entryTreasureTrigger(it)
	}
	c := st.stackCard(it.SourceCardID)
	if c == nil || isLand(c) {
		return false
	}
	if isPermanentSpell(c) {
		return st.entersWithTreasures(c)
	}
	return c.Purpose != nil && c.Purpose.LandsUntapped > 0
}

// entryTreasureTrigger reports whether triggered item it is its source's
// entry row that makes untapped Treasures.
func (st *state) entryTreasureTrigger(it *protocol.StackItemView) bool {
	src := st.bf[it.SourceCardID]
	if src == nil {
		return false
	}
	label := strings.ToLower(it.Label)
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Enters && r.EntersTreasures > 0 && r.Label != "" && strings.HasSuffix(label, strings.ToLower(r.Label)) {
			return !st.artifactsEnterTapped()
		}
	}
	return false
}

// entersWithTreasures reports whether permanent card c makes Treasures as
// it enters, and they arrive untapped.
func (st *state) entersWithTreasures(c *protocol.CardView) bool {
	n := c.Purpose != nil && c.Purpose.EntersTreasuresPer != ""
	for i := range c.AbilityRows {
		n = n || c.AbilityRows[i].EntersTreasures > 0
	}
	return n && !st.artifactsEnterTapped()
}
