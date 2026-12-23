package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// search_landfall.go: the landfall a searched land sets off after its own
// (#7224, Config.SearchLaterLandfall).
//
// Every land a search puts down is one landfall, whichever it is. Two
// kinds bring another:
//
//   - A fetch land, when it is cracked. A search's options carry no
//     ability rows, so the bot could not tell Prismatic Vista from any
//     land with no mana row. With Tatyova, Tireless Tracker and Field of
//     the Dead out, Titania's Command took Island and Tropical Island over
//     Island and Vista (judged21, seed 175209).
//   - A bounce land, when the land it returns is the turn's land drop
//     (bounceLandDrop's case, which credited the mana source alone).

// searchLandfallValue is what that second landfall pays the bot: a
// fetch's as fetchLandfallValue prices the crack, less the life the crack
// costs. Zero for any other card, with no payoff out, and never below
// zero: a fetch need not be cracked.
func (p *Policy) searchLandfallValue(st *state, ch *protocol.PendingChoiceView, c *protocol.CardView) float64 {
	if !p.cfg.SearchLaterLandfall || c == nil || c.Purpose == nil {
		return 0
	}
	if st.bounceLandDrop(p.cfg, ch, c) > 0 {
		return max(p.landfallValue(st, 1)-p.landsHorizonCost(st, 1, false, p.cfg.PriceLandfallPayoffs, nil), 0)
	}
	n := c.Purpose.FetchesLands
	v := p.landfallValue(st, n)
	if v <= 0 {
		return 0
	}
	v -= p.landsHorizonCost(st, n, true, p.cfg.PriceLandfallPayoffs, nil)
	if life := c.Purpose.FetchLife; life > 0 {
		v -= st.w.LifeCostValue(st.myLife(), life)
	}
	return max(v, 0)
}
