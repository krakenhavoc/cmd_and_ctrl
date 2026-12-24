package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kill_piece_first.go is Config.DeferCastsKillPiece (#7576): when
// DevelopAfterKill defers the window's cast to the second main phase,
// the best other cast on offer that adds to this turn's kill is made
// first, in place of the land drop or the pass to combat.
//
// developAfterKill judges only the decision the window would make. Once
// that cast is deferred, swingFirst played a land or passed, and every
// other cast waited with it. On seed 7740207 (turn 32) the bot deferred
// Disrupt Decorum (+19.0) with its swing killing a seat on 3, passed to
// combat, and cast Thundermaw Hellkite (haste, flying 5/5) after
// combat: five flying damage at a second seat on 12 with no flier
// went unspent, and both cards were still paid for in the second main
// phase. On seed 7740607 (turn 22) Captain Lannery Storm waited behind
// Krenko's Command under Purphoros.
//
// The test is the rule's own: a cast that killPieceOf reads as a piece
// of a kill line (a haste body, burn or a drain, a pump, blocker
// removal, a creature under a creature-enter damage payoff) is one
// developAfterKill would never defer. It is taken only when it clears
// the bar and the deferred card can still be paid for from what is left
// after it, so the deferral keeps what it kept.

// killPieceFirst returns the best kill piece on offer other than d's
// cast (deferred, at deferredCost), or false when none fits.
func (p *Policy) killPieceFirst(st *state, moves []legal.Move, d aiseat.Decision, b lethalBoard, deferred *protocol.CardView, deferredCost manaCost) (aiseat.Decision, bool) {
	if !p.cfg.DeferCastsKillPiece || len(st.generalVals) != len(moves) {
		return d, false
	}
	units := st.manaAvailable(p.manaModel(st))
	best, bestVal := -1, p.cfg.PassThreshold
	for i := range moves {
		m := moves[i]
		if i == d.Index || m.Kind != legal.KindCast || st.generalVals[i] <= bestVal {
			continue
		}
		cp := decode[castParams](m.Params)
		card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
		if card == nil || isLand(card) || card.InstanceID == deferred.InstanceID {
			continue
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok || p.killPieceOf(st, i, m, card, cp, cost, b) == nil {
			continue
		}
		left, ok := payMana(units, cost, nil)
		if !ok {
			continue
		}
		if _, ok := payMana(left, deferredCost, nil); !ok {
			continue
		}
		best, bestVal = i, st.generalVals[i]
	}
	if best < 0 {
		return d, false
	}
	return aiseat.Decision{Index: best, Reason: fmt.Sprintf("%s adds to the kill; %s waits for the second main phase (+%.2f)", moves[best].Label, deferred.Name, bestVal)}, true
}
