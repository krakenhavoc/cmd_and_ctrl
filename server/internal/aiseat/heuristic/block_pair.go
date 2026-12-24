package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_pair.go is Config.BlockPairKills (#6701): a double block that
// kills an attacker neither blocker kills alone.
//
// decideBlock declares one blocker at a time, each scored on its own
// against what already blocks (#1548's gang block). So the second Ogre
// on a Wurm is found once the first is there, but the first never is:
// alone it dies and kills nothing, so it scores below no block. In a
// judged window (judged-0ee25883-1043-s0) Aurelia, the Law Above (4/4
// flying, a commander) attacked into Angelic Field Marshal (3/3) and
// Righteous Valkyrie (2/4). Either alone dies for 4 life; together they
// deal 5, kill Aurelia, and lose one of the two. The bot took 4 more
// commander damage. In another (judged-9a6111c8-1255-s2) it blocked
// Annoyed Altisaur with Adeline, its 13-power commander, the only
// creature that killed the Altisaur alone, where Ranger-Captain of Eos
// and Ajani's Pridemate kill it together.
//
// With the switch on, a one-creature block of an attacker nothing blocks
// yet, which that creature does not kill alone, is also priced as the
// first half of a pair: for every other untapped creature offered a
// block on the same attacker, which does not kill it alone either and
// with the first does, the pair is scored as decideBlock scores a block
// (the damage it saves, the kill, less the creatures the attacker's
// damage kills among the two). The move scores the better of the single
// block and the best pair. The next window offers the partner as a gang
// block that kills, which decideBlock already prices. The pair is
// charged its partner's best single block on another attacker, when
// that is worth anything: a creature that would chump the other lethal
// attacker, or block it for free, is not spent on a kill here.

// pairBlockValue is the best score of blocking atk with first and one
// partner that together kill it, and that partner; nil when no pair
// kills. saved prices the damage a block saves, and alt what a partner's
// best block of another attacker is worth, and clamp what the clamps on
// the pair's dead pay (block_clamp_deaths.go).
//
// have is what already blocks atk: empty but under
// Config.BlockGangPairKills (#7729), where the pair joins it and is
// priced against what have alone does.
func (p *Policy) pairBlockValue(st *state, moves []legal.Move, atk *protocol.CardView, have []*protocol.CardView, first *protocol.CardView, saved func(int) float64, alt func(*protocol.CardView) float64, clamp func(have, pair []*protocol.CardView) float64) (float64, *protocol.CardView) {
	with := func(cs ...*protocol.CardView) []*protocol.CardView {
		return append(append(make([]*protocol.CardView, 0, len(have)+len(cs)), have...), cs...)
	}
	if gangKills(atk, with(first)) {
		return 0, nil
	}
	best, bestVal := (*protocol.CardView)(nil), 0.0
	seen := map[string]bool{first.InstanceID: true}
	for i := range moves {
		if moves[i].Kind != legal.KindBlock || moves[i].Type == legal.TypeDeclareBlockers {
			continue
		}
		a, adding := st.blockMove(moves[i])
		if a == nil || a.InstanceID != atk.InstanceID || len(adding) != 1 {
			continue
		}
		q := adding[0]
		if seen[q.InstanceID] || q.BlockingTarget != "" || len(q.BlockingTargets) > 0 {
			continue
		}
		seen[q.InstanceID] = true
		pair := with(first, q)
		// #7477: first strikers that kill it come before its counters.
		atk := st.beforeGrowth(atk, pair)
		if gangKills(atk, with(q)) || !gangKills(atk, pair) {
			continue
		}
		v := p.tradeKillValue(st, atk) - p.attackerDeathCost(st, atk, true) - (p.blockLossValue(st, atk, pair) - p.blockLossValue(st, atk, have)) - alt(q) + clamp(have, pair)
		if p.cfg.BlockDeathGrowth {
			v -= p.deathGrowthCost(st, blockDeaths(st, atk, have, pair, nil))
		}
		if s := connects(atk, have) - connects(atk, pair); s > 0 {
			v += saved(s)
		}
		if best == nil || v > bestVal {
			best, bestVal = q, v
		}
	}
	return bestVal, best
}
