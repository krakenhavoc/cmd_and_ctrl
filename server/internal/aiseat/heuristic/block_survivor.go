package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_survivor.go is Config.BlockSurvivorOverChump (#7141): a chump
// gives way to a block the same creatures live through.
//
// It is BlockCalmTrade's case (block_calm_trade.go) with a survivor in
// place of a kill. A combat that leaves the bot at BlockChumpLife or
// below prices every point a block saves at the desperate rate, so at 20
// life Trostani, its commander (2/5), died in front of a 9/9 rather than
// stop a 4/4 trampler and live (judged-1e56464e-1816-s0), and at 19 a 2/4
// chumped a 7/10 rather than hold a 3/3 (judged-0ca9eb6f-2096-s0). The
// points saved were not what kept the bot alive, and the creature was
// gone from the next combat as well.
//
// With the switch on, when this combat leaves the bot alive with no block
// at all, a chump that loses every creature in it is dropped for the same
// creatures' block of another attacker that loses none of them, when the
// survivor is worth more on the evaluation's life curve alone, and there
// is no opponent whose next swing kills the bot after the survivor and
// not after the chump. Both swings are swingAfter's, which counts the
// survivor among the blockers and the dead chump not.

// survivorsOverChumps lowers the value of each chump in cands that a
// surviving block beats to just under that block's.
func (p *Policy) survivorsOverChumps(st *state, cands []blockCand, life, through int) {
	if !p.cfg.BlockSurvivorOverChump || life-through <= 0 || st.view == nil {
		return
	}
	lost := func(b *blockCand) (all, none bool) {
		gone := p.blockLosses(st, b.atk, b.adding)
		all = true
		for _, c := range b.adding {
			all = all && containsCard(gone, c)
		}
		return all, len(gone) == 0
	}
	for i := range cands {
		c := &cands[i]
		if !c.chump {
			continue
		}
		if all, _ := lost(c); !all {
			continue
		}
		for j := range cands {
			t := &cands[j]
			if t.v <= 0 || t.v >= c.v || t.calm <= c.calm || t.atk.InstanceID == c.atk.InstanceID ||
				len(blockersOn(st, t.atk.InstanceID)) > 0 || !sameCards(c.adding, t.adding) {
				continue
			}
			if _, none := lost(t); none && !p.chumpAloneLives(st, c, t, life, through) {
				c.v, c.lead = t.v-2*pairTie, 0
			}
		}
	}
}

// chumpAloneLives reports whether some opponent's next swing leaves the
// bot alive after chump c and dead after the surviving block t.
func (p *Policy) chumpAloneLives(st *state, c, t *blockCand, life, through int) bool {
	lives := func(b *blockCand, seat string) bool {
		var gone []*protocol.CardView
		gone = append(gone, p.blockLosses(st, b.atk, b.adding)...)
		if b.kills {
			gone = append(gone, b.atk)
		}
		left := life - through + max(p.lifeThrough(b.atk, nil)-p.lifeThrough(b.atk, b.adding), 0)
		return st.swingAfter(seat, gone) < left
	}
	for _, o := range st.opps {
		if !o.Eliminated && lives(c, o.ID) && !lives(t, o.ID) {
			return true
		}
	}
	return false
}
