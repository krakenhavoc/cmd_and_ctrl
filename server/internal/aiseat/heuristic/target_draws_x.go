package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// #7959: "Target player draws X cards" (Blue Sun's Zenith, Braingeyser,
// Here Comes a New Hero!) declared no target purpose, so its player
// target was priced like any undeclared target, as harm to that player,
// and the bot handed an opponent the cards: all 10 casts in bot69's
// audit games targeted an opponent, with the bot's own seat the
// lowest-priced target. The entry now declares DrawsIsX, and with
// Config.PriceTargetDrawsX it is read as Draws of the X the move
// announces, so giftsValue prices it as it prices Sign in Blood's draw:
// worth the cards to the bot, the opposition weights' share of their
// worth against an opponent (and a kill where the draw decks them).
// Off (`heuristic-without:PriceTargetDrawsX`), the entry is left as it
// was declared, which no amount reads.

// entryAtDrawsX is a target entry with its drawn X resolved: an entry
// declared DrawsIsX draws the X the move announces. Every other entry,
// and every entry with on false, is returned as it is. A copy, so the
// card's own view is untouched.
func entryAtDrawsX(e *protocol.TargetPurposeView, x int, on bool) *protocol.TargetPurposeView {
	if !on || e == nil || !e.DrawsIsX {
		return e
	}
	out := *e
	out.Draws = max(x, 0)
	out.DrawsIsX = false
	return &out
}
