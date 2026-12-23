package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_calm_trade.go is Config.BlockCalmTrade (#7502): a chump gives way
// to a trade the same creature could make instead.
//
// A combat that leaves the bot at BlockChumpLife or below prices every
// point of damage a block saves at the desperate rate, whether or not the
// damage kills. judged-cb763da2-1393-s0: at 12 life facing a 5/5 and a
// 3/2, The Third Doctor (4/3) chumped the 5/5 and saved 5, over trading
// with the 3/2 and saving 3. The two extra points were priced above the
// 3/2's death, though the bot lived through this combat and the next
// attack at 7 life as well as at 9, and the Doctor was gone either way.
//
// With the switch on, when this combat leaves the bot alive with no block
// at all, a block that only keeps life (it kills nothing, keeps no crown,
// no planeswalker, and answers no poison or commander damage) is dropped
// when the same creatures can kill another attacker instead, and:
//
//   - the trade is worth more with the damage each one saves priced on the
//     evaluation's life curve alone (LifeCostValue), without the flat
//     DesperateDamage a point, so a 1/1 token's death does not buy a big
//     hit;
//   - the bot lives through the attacking player's next swing after the
//     trade; and
//   - no other opponent's next swing kills the bot after the trade and
//     not after the chump: that is the life the chump is needed for.
//
// The next swing is deadEitherWay's (block_next_attack.go), less what the
// two blocks kill.

// calmTrades lowers the value of each chump in cands that a trade beats to
// just under that trade's.
func (p *Policy) calmTrades(st *state, cands []blockCand, life, through int) {
	if !p.cfg.BlockCalmTrade || life-through <= 0 || st.view == nil {
		return
	}
	for i := range cands {
		c := &cands[i]
		if !c.chump {
			continue
		}
		for j := range cands {
			t := &cands[j]
			if !t.kills || t.v <= 0 || t.v >= c.v || t.calm <= c.calm || t.atk.InstanceID == c.atk.InstanceID ||
				!sameCards(c.adding, t.adding) || p.chumpLifeNeeded(st, c, t, life, through) {
				continue
			}
			c.v, c.lead = t.v-2*pairTie, 0
		}
	}
}

// chumpLifeNeeded reports whether the life chump c saves beyond trade t is
// what keeps the bot alive through an opponent's next swing, or t leaves
// the bot dead to the attacking player's.
func (p *Policy) chumpLifeNeeded(st *state, c, t *blockCand, life, through int) bool {
	after := func(b *blockCand) (int, []*protocol.CardView) {
		have := blockersOn(st, b.atk.InstanceID)
		gang := append(append([]*protocol.CardView(nil), have...), b.adding...)
		gone := append([]*protocol.CardView(nil), p.blockLosses(st, b.atk, gang)...)
		if b.kills {
			gone = append(gone, b.atk)
		}
		return life - through + max(p.lifeThrough(b.atk, have)-p.lifeThrough(b.atk, gang), 0), gone
	}
	chumpLife, chumpGone := after(c)
	tradeLife, tradeGone := after(t)
	for _, o := range st.opps {
		if o.Eliminated || st.swingAfter(o.ID, tradeGone) < tradeLife {
			continue
		}
		if o.ID == t.atk.Controller || st.swingAfter(o.ID, chumpGone) < chumpLife {
			return true
		}
	}
	return false
}

// sameCards reports whether a and b name the same creatures.
func sameCards(a, b []*protocol.CardView) bool {
	if len(a) != len(b) {
		return false
	}
	for _, c := range a {
		if !containsCard(b, c) {
			return false
		}
	}
	return true
}
