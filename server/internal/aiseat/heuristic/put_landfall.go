package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// put_landfall.go is Config.PutSeesLandSubtype (#6764): a land the bot is
// offered to put from its hand is priced by the landfall rows that land
// triggers.
//
// landfallValue prices a land nobody has named yet, so a row that pays only
// for a land subtype (Titania, Nature's Force's Forest; Hazezon, Shaper of
// Sand's Desert) counts at the share of the bot's lands that have it. In a
// put the land is named: judged35's `judged-a747fe19-2654-s1` offered a
// Desert and five other lands beside Hazezon, and the average priced them
// all alike, under the card a "no" draws. The Desert is two 1/1s, which is
// more than the card; the Mountain is not.

// putLandfallValue is what the bot's landfall rows pay for land c entering
// under its control: the rows that pay for any land, and in full the rows
// that pay for a subtype c has (searchSubtypePayoff). With the switch off,
// or where rows are not read by subtype at all, it is landfallValue.
func (p *Policy) putLandfallValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PutSeesLandSubtype || !p.cfg.LandfallPayoffKinds || !p.cfg.PriceLandfallPayoffs || st.view == nil {
		return p.landfallValue(st, 1)
	}
	var v float64
	cards := st.view.Battlefield.Cards
	for i := range cards {
		src := &cards[i]
		if src.Controller != st.me {
			continue
		}
		for _, r := range src.AbilityRows {
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.LandfallPayoff == nil || r.Purpose.LandfallPayoff.LandSubtype != "" {
				continue
			}
			l := r.Purpose.LandfallPayoff
			v += st.landfallRowValue(p.cfg, l) + st.landfallDoublingValue(p.cfg, src, l)
		}
	}
	return v*float64(st.landfallTriggers(p.cfg)) + st.searchSubtypePayoff(p.cfg, c)
}
