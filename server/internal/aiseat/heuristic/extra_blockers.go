package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// extra_blockers.go is Config.ExtraBodiesBlock (#7653): at low life a
// creature cast that brings more creatures with it is worth the attackers
// they stop.
//
// judged-36bbacb5-1410-s0: at 3 life, with no creature, facing a 17/17, a
// 13/13, a 9/9, a 3/5 and two Wolves among three opponents, the bot
// cast one 6/6. Prosperous Bandit with offspring and Haywire Mite are three
// blockers for the same mana, and with three no opponent's swing alone
// kills it.
//
// The price is the crack-back's (crack_back.go), which already decides what
// an attacker is worth at home: what the opponents' swing costs the bot
// with the cast creature home, less what it costs with the creatures it
// brings home too. Those are the copies an offspring cost buys and the
// tokens with a declared body. The first body is left out because every
// creature cast brings one. It applies at Weights.DangerLife or less, and
// each creature adds extraBlockerCap at most: a chump block buys a turn, and
// must not outbid a removal or a wipe that ends the attack.

// extraBlockerCap is the most one more creature is worth as a blocker,
// about the body of a 2/2.
const extraBlockerCap = 3.0

// extraBlockersValue is what the creatures card's cast brings beside
// itself are worth as blockers.
func (p *Policy) extraBlockersValue(st *state, card *protocol.CardView, cp castParams, ps purposeSet) float64 {
	if !p.cfg.ExtraBodiesBlock || card == nil || card.Unimplemented || !isCreature(card) || st.myEval == nil ||
		st.view == nil || st.myEval.Life > st.w.DangerLife || len(st.opps) == 0 {
		return 0
	}
	var extra []*protocol.CardView
	bring := func(body *protocol.CardView, n int) {
		if st.doomedTokenBody(p.cfg, body) {
			return
		}
		for ; n > 0; n-- {
			b := *body
			b.InstanceID = fmt.Sprintf("extra-blocker-%d", len(extra))
			b.Controller = st.me
			b.TypeLine = "Token Creature"
			extra = append(extra, &b)
		}
	}
	stay, all := 0, 0
	if p.cfg.PriceOffspring {
		stay, all = offspringPaid(card, cp)
	}
	if stay > 0 {
		bring(offspringBody(card), stay)
	}
	if ps.tokenBody != nil {
		bring(ps.tokenBody, ps.bodiedTokens*(1+all))
	}
	if len(extra) == 0 {
		return 0
	}
	home := homeBlockers(st)
	if !ps.doomedBody {
		home = append(home, p.countedBody(st, card))
	}
	cost := func(home []*protocol.CardView) float64 {
		eq, killers := p.crackBackThreat(st, home)
		return p.crackCost(st, eq, killers)
	}
	var v float64
	was := cost(home)
	for _, b := range extra {
		home = append(home, b)
		now := cost(home)
		v += min(max(was-now, 0), extraBlockerCap)
		was = now
	}
	return v
}
