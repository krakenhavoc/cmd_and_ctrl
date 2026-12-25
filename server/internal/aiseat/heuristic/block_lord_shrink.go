package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_lord_shrink.go is Config.BlockLordShrink (#8167): the blocking
// side of #8073's DamageLordShrink.
//
// blockLosses lets the attacker's damage kill the costliest set of
// blockers whose lethal damage fits in its power, each blocker's lethal
// damage read off its toughness now. A blocker pumped by an anthem lord
// that blocks beside it needs less than that: combat damage is dealt all
// at once (CR 510.2), and once the lord has died its bonus is gone, so a
// blocker whose marked damage reaches its toughness less the bonus dies
// at the next state-based check (CR 704.5g). bot109's seed 10900106,
// round 11: The Indomitable (6/6, trample) attacked, and the bot blocked
// with Master of the Pearl Trident (2/2, "Other Merfolk you control get
// +1/+1") and Svyelun of Sea and Sky (4/5 with Master's +1/+1). 2 + 5 is
// 7, more than 6, so the block read as losing one of them. The attacker
// put 2 on Master and 4 on Svyelun, and both died.
//
// With the switch on, the attacker may also kill a lord among the
// blockers first: that lord's lethal damage, then the costliest set of
// the other blockers it can kill with what is left, each one's lethal
// damage less the toughness that lord gives it (lordToughnessFrom, the
// declared anthems). The losses are whichever set costs the bot more,
// the plain one or a lord's.

// lordShrunkLosses is lost, the blockers atk's damage kills priced by
// val, or a costlier set that kills an anthem lord among blockers and
// the blockers its death shrinks into lethal.
func (st *state) lordShrunkLosses(atk *protocol.CardView, blockers, lost []*protocol.CardView, val func(*protocol.CardView) float64) []*protocol.CardView {
	if len(blockers) < 2 || len(blockers) > maxSubsetItems || hasKeyword(atk, "deathtouch") {
		return lost
	}
	if gone, _ := st.splitFlanked(blockers); len(gone) > 0 {
		return lost
	}
	power := assignable(atk, blockers)
	if power <= 0 {
		return lost
	}
	bestVal := 0.0
	for _, b := range lost {
		bestVal += val(b)
	}
	best := lost
	for _, lord := range blockers {
		k := lethalFrom(atk, lord)
		if k < 0 || k > power {
			continue
		}
		var rest []*protocol.CardView
		var cost []int
		var vals []float64
		shrinks := false
		for _, b := range blockers {
			if b == lord {
				continue
			}
			c := lethalFrom(atk, b)
			if n := st.lordToughnessFrom(lord, b); n > 0 && c >= 0 {
				shrinks = true
				// Lethal once the bonus goes; with no damage at all only
				// when the bonus was all that kept it alive.
				c = max(c-n, 1)
				if effectiveToughness(b)-n <= 0 {
					c = 0
				}
			}
			rest = append(rest, b)
			cost = append(cost, c)
			vals = append(vals, val(b))
		}
		if !shrinks {
			continue
		}
		v := val(lord)
		set := []*protocol.CardView{lord}
		for i, killed := range bestSubset(cost, vals, power-k) {
			if killed {
				v += vals[i]
				set = append(set, rest[i])
			}
		}
		if v > bestVal {
			best, bestVal = set, v
		}
	}
	return best
}
