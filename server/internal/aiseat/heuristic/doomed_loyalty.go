package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_loyalty.go is #7620's Config.SpendDoomedLoyalty: loyalty the bot
// will not live to use again is not charged for.
//
// costValue charges a minus ability its counters, and the whole
// planeswalker with the last of them, whatever is about to happen. At 11
// life against twelve Soldiers and a 16-power Artist, Garruk, Primal
// Hunter on 3 loyalty priced "draw four cards" at −1.80 and made a 3/3
// that could stop one attacker of the swarm (judged-bfd727c2-2471-s3).
//
// In the bot's own main phase each opponent whose swing alone kills the
// bot, against every blocker it has at home and one more (crack_back.go),
// is a share of the table that ends the game before the next activation. A
// minus ability is given back that share of its loyalty cost, the way
// doomedShare gives back counters on a permanent the stack is removing.
//
// It is given back only to an ability whose effect the bot can read (a
// declared purpose, a declared target entry, or a stun): costValue's rule that an
// ultimate it cannot evaluate is not fired stands. One more blocker is
// counted because the other use of the turn's activation is often a
// token: where that body stops the kill, the loyalty is not lost.

// spareBlocker is the one body more the swing is measured against.
var spareBlocker = protocol.CardView{TypeLine: "Creature", Power: 1, Toughness: 1}

// tableDoom is the share of the opponents whose swing alone kills the bot
// before its next turn, one more blocker or not.
func (p *Policy) tableDoom(st *state) float64 {
	if len(st.opps) == 0 {
		return 0
	}
	extra := spareBlocker
	extra.Controller = st.me
	_, killers := p.crackBackThreat(st, append(homeBlockers(st), &extra))
	return float64(killers) / float64(len(st.opps))
}

// doomedLoyaltyBack is the part of m's loyalty cost SpendDoomedLoyalty
// gives back.
func (p *Policy) doomedLoyaltyBack(st *state, src *protocol.CardView, m legal.Move) float64 {
	if !p.cfg.SpendDoomedLoyalty || src == nil || src.Controller != st.me || !st.sorcerySpeed || m.Cost == nil || m.Cost.Loyalty >= 0 {
		return 0
	}
	cost, refused := p.costValue(st, src, legal.MoveCost{Loyalty: m.Cost.Loyalty})
	if refused || cost >= 0 {
		return 0
	}
	return -cost * p.tableDoom(st)
}
