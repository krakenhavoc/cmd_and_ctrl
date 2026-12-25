package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// refunded_draw.go is Config.RefundedDrawNow (#7150): a draw instant whose
// lands pay for it is cast in the bot's own main phase.
//
// Frantic Search untaps up to three lands. In judged-f4392d75-2282-s3 it
// was +0.10, two cards for two and itself, and the bot passed at 10 life
// facing a lethal board, though Talrand, Sky Summoner makes a flying
// blocker for the cast and Veyran a second one. Two rules worked against
// it, both right for other instants:
//
//   - the main phase holds a draw instant for the end step before the bot's
//     turn (eot_draws.go), to keep its mana open. This one gives the mana
//     back, so waiting keeps nothing open;
//   - an instant earns no credit for the bot's own cast triggers
//     (cast_engines.go), since it sets them off just the same later. This
//     one gives nothing up by setting them off now, and cast now the token
//     is there to block. An instant or sorcery's trigger is counted once
//     more for each instant_sorcery_extra_triggers.
//
// A once_per_turn row adds nothing: the view does not say whether it has
// fired.

// drawPaysItself reports whether the lands draw card untaps give back at
// least its cost and leave eotDrawSpare mana for what it finds.
func (p *Policy) drawPaysItself(st *state, card *protocol.CardView, cp castParams, cost manaCost) bool {
	if !p.cfg.RefundedDrawNow {
		return false
	}
	c := &planCandidate{card: card, cost: cost, refund: p.landRefundOf(st, castPurpose(card, cp))}
	w := newRefundWalk([]*planCandidate{c}, []int{0})
	if w == nil {
		return false
	}
	left, ok := w.pay(st.manaAvailable(p.manaModel(st)), c, nil)
	if !ok {
		return false
	}
	back := len(left)
	left = w.untap(left, c, nil)
	return len(left)-back >= cost.total() && len(left) >= eotDrawSpare
}

// refundedDrawPayoffs is what the bot's battlefield pays for casting m, a
// draw instant that pays for itself, in its own main phase.
func (p *Policy) refundedDrawPayoffs(st *state, m legal.Move) float64 {
	if !p.cfg.RefundedDrawNow || !st.sorcerySpeed {
		return 0
	}
	card, cp, ok := isEndStepDraw(p.cfg, st, m)
	if !ok {
		return 0
	}
	cost, ok := st.planCastCost(m, card, cp)
	if !ok || !p.drawPaysItself(st, card, cp, cost) {
		return 0
	}
	var v float64
	extra := 0
	for _, b := range st.bf {
		if b.Controller != st.me || b.Unimplemented {
			continue
		}
		if b.Purpose != nil {
			extra += b.Purpose.InstantSorceryExtraTriggers
		}
		for i := range b.AbilityRows {
			if r := &b.AbilityRows[i]; castEngineRow(r) && !r.Purpose.OncePerTurn && castKindMatches(card, r.Purpose.CastSpells) {
				v += st.castFiring(p.cfg, r.Purpose)
			}
		}
	}
	return v * float64(1+extra)
}
