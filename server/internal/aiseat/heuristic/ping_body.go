package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ping_body.go is #7362's Config.PingsKeepTheBody (data37): a ping at a
// player paid with the +1/+1 counters of the bot's own creature is made
// only as part of a kill (pingFinish, #6610) or from a creature the bot
// is about to lose (doomedFire, #6682).
//
// Each counter was priced on its own: the damage at the player against
// one counter's power and toughness, and the last counter against what is
// left of a 1/1. Close to death, the player's life is dear, so every ping
// priced above a pass, and the sum was a whole creature traded for damage
// that killed no one. On precon deal 937511 B, turn 10, the bot (7 life)
// swung a 7/7 Walking Ballista at a seat on 15, which went to 8, then
// fired all seven counters at it (+2.25 each, the last +0.94): the seat
// was left at 1 and the bot had no blocker. On 937308 B, turn 7, a 1/1
// Ballista shot its last counter at a seat on 9 (+1.36).
//
// With the switch on, such a ping is held (valueInResponse) unless the
// source is dying anyway. A ping at a creature or a planeswalker keeps its
// price; a ping that finishes a seat is taken before pricing, by
// pingFinish.

// pingKeepsBody reports whether the activation of src's row index at
// targets is a ping at a player paid with counters from the bot's own
// creature, from a creature that is not dying: one to hold. A kill never
// reaches it (pingFinish decides first).
func (p *Policy) pingKeepsBody(st *state, src *protocol.CardView, index int, targets []targetRef) bool {
	if !p.cfg.PingsKeepTheBody || src == nil || src.Controller != st.me || !isCreature(src) {
		return false
	}
	if len(targets) != 1 || targets[0].Kind != "player" || targets[0].ID == st.me {
		return false
	}
	row := rowAt(src, index)
	if pingEntry(row) <= 0 {
		return false
	}
	if row.CounterCostKind != "+1/+1" {
		return false
	}
	if _, counters := pingTimes(src, row); !counters {
		return false
	}
	return p.doomedShare(st, src) <= 0
}
