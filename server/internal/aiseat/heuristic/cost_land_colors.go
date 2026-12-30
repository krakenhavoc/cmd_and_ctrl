package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// cost_land_colors.go is bot52's Config.CostSacrificeLandColors: a land
// that a cast's or an activation's cost sacrifices is priced by the
// colours it makes (land_give_up.go's landGiveUpColors), as a land given
// up to a payoff, an Annihilator or an edict already is.
//
// The enumerator offers one move per land a cost can sacrifice, and
// sacrificeCost prices every land of one mana alike, so the first one
// offered went. The price is relative to the bot's cheapest land, so a
// cost that can only give up redundant basics is priced as before. In bot52's games Harrow gave up Command Tower beside
// three Forests (seed 52004, turn 6, m3c-tricky-terrain) and Sunpetal
// Grove beside three Mountains (seed 52007, turn 12, otc-desert-bloom).

// costLandColors is the colour price of the bot's own lands among ids,
// a cost's sacrifices, above that of its cheapest land that makes a
// colour: a redundant basic costs nothing more than sacrificeCost already
// charges, and a land whose colours the bot needs costs the difference.
// A land that makes no colour (a Tron piece, a fetch, Reliquary Tower) is
// priced as before: landGiveUpColors reads it as an unneeded colour, the
// cheapest of all. A Tron piece adds tronPieceLoss. Zero with the switch
// off.
func (p *Policy) costLandColors(st *state, ids []string) float64 {
	if !p.cfg.CostSacrificeLandColors {
		return 0
	}
	var v float64
	floor := -1.0
	for _, id := range ids {
		c := st.bf[id]
		if c == nil || c.Controller != st.me || !isLand(c) || len(producedColors(c)) == 0 {
			continue
		}
		if floor < 0 {
			for _, l := range st.bfCards() {
				if l.Controller == st.me && isLand(l) && len(producedColors(l)) > 0 {
					if x := p.landGiveUpColors(st, l); floor < 0 || x < floor {
						floor = x
					}
				}
			}
		}
		v += max(0, p.landGiveUpColors(st, c)-floor)
	}
	for _, id := range ids {
		if c := st.bf[id]; c != nil && c.Controller == st.me && isLand(c) {
			v += st.tronPieceLoss(c)
		}
	}
	return v
}

// tronPieceLoss is what giving up Tron piece c costs past its own mana:
// the extra its row makes with the other two pieces (tronOutput), at
// ManaSource each, when the bot has both on the battlefield or in hand.
// Zero for any other land. On the seed 52004 board (Omo), Urza's Mine
// out and Urza's Tower in hand, Urza's Power Plant tied a Forest and was
// given up first.
func (st *state) tronPieceLoss(c *protocol.CardView) float64 {
	n, needs := tronOutput(c)
	if n <= 1 || st.seat == nil {
		return 0
	}
	for _, t := range needs {
		found := false
		for _, b := range st.bfCards() {
			if b.Controller == st.me && b.InstanceID != c.InstanceID && hasSubtypeWord(b, t) {
				found = true
				break
			}
		}
		for i := range st.seat.Hand.Cards {
			found = found || hasSubtypeWord(&st.seat.Hand.Cards[i], t)
		}
		if !found {
			return 0
		}
	}
	return float64(n-1) * st.w.ManaSource
}
