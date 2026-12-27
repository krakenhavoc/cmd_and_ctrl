package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// counter_forgone_gift.go is Config.CounterNetsRemovalGift (#9102,
// bot253): a counter at an opponent's removal aimed at a permanent of the
// bot's saves the permanent less what the removal would have given the
// bot for it.
//
// Some removal pays the controller of what it takes, and the catalog
// declares it as the target entry's `returns` (#2679): Pongify's and
// Rapid Hybridization's 3/3, Beast Within's 3/3, Stroke of Midnight's
// 1/1, Swords to Plowshares' life, Path to Exile's land. NetRemoval takes
// that gift off the bot's own removal (net_removal.go), but
// counterThreatOf credited the save with the permanent's whole price. In
// bot253's audit Force of Negation, pitching a blue card, kept Baleful
// Strix (a 1/1 that had drawn its card) from Pongify's 3/3 Ape at +1.03,
// and Swan Song kept Ornithopter of Paradise from Stroke of Midnight's
// 1/1 at +1.00 while it handed the caster a 2/2 flier.
//
// The gift is priced as returnValue prices it for the removal's own
// caster, and it is never more than the save it is taken from: a counter
// at such removal saves nothing, not less than nothing.

// counterForgoneGift is what spell c, an opponent's on the stack as item
// it, gives the bot for its permanent bc picked in target slot `slot`,
// capped at `saved`, the price the caller credits the save with. Zero
// with the switch off or when the spell declares no return there.
func (st *state) counterForgoneGift(cfg Config, c *protocol.CardView, it *protocol.StackItemView, bc *protocol.CardView, slot int, saved float64) float64 {
	if !cfg.CounterNetsRemovalGift || c == nil || it == nil || bc == nil || saved <= 0 {
		return 0
	}
	ps := stackItemPurposes(c, it)
	if len(ps) == 0 && c.Purpose != nil {
		ps = []*protocol.PurposeView{c.Purpose}
	}
	var gift float64
	for _, p := range ps {
		if e := entryAt(p, slot); e != nil && e.Returns != nil {
			gift = max(gift, st.returnValue(bc, e.Returns))
		}
	}
	return min(max(gift, 0), saved)
}
