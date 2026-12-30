package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// leftover_alt_discard.go is Config.LeftoverAltDiscardCasts (#7983).
//
// AltDiscardByCard prices a land that an alternative cost discards (Radical
// Idea's jump-start) by what the land is worth, as an additional cost's
// discard is. But costsOnlyManaAndTaps (windows.go) read any alt_cost_ids
// as a cost the price leaves out, so such a cast never got
// LeftoverThreshold in the end step before the bot's turn. In judged65's
// window (seed 6565305, round 10) the jump-start pitching Dunes of the Dead
// was priced +1.00 with only lands in hand at 11 lands: above passing, but
// under InstantThreshold (1.50) on every opponent's turn, and kept out of
// the one window built for it. #6756 (LeftoverDiscardCasts) already lets
// Thrill of Possibility's discard of a spare land take that bar.
//
// With the switch on, a cast whose only non-mana cost is an alternative
// cost that discards, every card of which is a land altDiscardByCard
// prices card by card, takes the leftover bar. A spell pitched to it keeps
// fuelValue in the price and the normal bar.

// nonManaCastKeysBesidesAltCost is nonManaCastKeys without alt_cost_ids.
var nonManaCastKeysBesidesAltCost = func() []string {
	var out []string
	for _, k := range nonManaCastKeys {
		if k != "alt_cost_ids" {
			out = append(out, k)
		}
	}
	return out
}()

// leftoverAltDiscardCast reports whether m is such a cast.
func (p *Policy) leftoverAltDiscardCast(st *state, m legal.Move) bool {
	if !p.cfg.LeftoverAltDiscardCasts || m.Kind != legal.KindCast || paramsSet(m.Params, nonManaCastKeysBesidesAltCost) {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castSource(cp.InstanceID)
	if card == nil || len(cp.AltCostIDs) == 0 {
		return false
	}
	for _, id := range cp.AltCostIDs {
		if !p.altDiscardByCard(st, card, cp, id) {
			return false
		}
	}
	return true
}
