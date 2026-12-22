package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// held_xdraw.go is #6770's and #6593's Config.InstantKeepsHeldX: an
// instant-speed cast, activation or mana sink waits when it would shrink
// the X of a draw held for the end step before the bot's turn (Pull from
// Tomorrow) by more cards than it is worth.
//
// #7084's guard (held_spend.go) leaves a held draw out: its hold price is
// its whole cast, and the end step still casts it. That holds for Fact or
// Fiction, which costs the same in any window. An X draw is different:
// the mana spent before the end step is cards it no longer draws, and
// the mana it would have drawn with is gone at the bot's untap (CR
// 502.3), so the next round does not give them back. In 24 all-heuristic
// games on curated table A (seed 150000 game 2375e93c, seat 0, round 9)
// simic-ramp held Pull from Tomorrow for X=9 (+7.20) through an
// opponent's main phase, then cast Return of the Wildspeaker's undeclared
// pump mode there (+1.80, no combat of its own that turn) and paid a
// Rhystic Study tax, and cast Pull for X=3 in the end step.
//
// So with the switch on, outside the bot's own main phase and the end
// step before its turn, a take (or a sink taken last) that leaves the
// held X draw only a smaller X waits when the draw's price at the X it
// keeps falls by more than the take's own price. A counterspell or
// removal worth more than the cards it costs is still cast.

// heldXLoss is what paying move moves[i] costs the X draw held as
// moves[held]: the draw's price at the largest X the bot's mana pays now
// less its price at the largest X the mana left after the move pays, and
// that smaller X. The bot's mana model may count fewer sources than the
// enumerator's offered X (a Treasure, a land that costs life), so both
// X values are read from the same model. ok is false when the move
// costs no mana, the held move is no X draw, or the draw keeps its X.
func (p *Policy) heldXLoss(st *state, moves []legal.Move, i, held int) (loss float64, x int, ok bool) {
	if !p.cfg.InstantKeepsHeldX || st.sorcerySpeed || st.beforeMyUntap || i < 0 || held < 0 || i == held {
		return 0, 0, false
	}
	card, cp, isDraw := isEndStepDraw(p.cfg, st, moves[held])
	if !isDraw || cp.XValue < 1 || castID(moves[i]) == cp.InstanceID {
		return 0, 0, false
	}
	xs := strings.Count(strings.ToUpper(card.ManaCost), "{X}")
	if xs == 0 {
		return 0, 0, false
	}
	cost, okc := p.moveCost(st, moves[i])
	if !okc || cost.total() == 0 {
		return 0, 0, false
	}
	dc, okd := st.planCastCost(moves[held], card, cp)
	if !okd || dc.generic < cp.XValue*xs {
		return 0, 0, false
	}
	base := st.manaAvailable(p.manaModel(st))
	left, okp := payMana(append([]manaUnit(nil), base...), cost, dc.colored)
	if !okp {
		return 0, 0, false
	}
	before, after := maxX(base, dc, cp.XValue, xs), maxX(left, dc, cp.XValue, xs)
	if before < 1 || after >= before {
		return 0, 0, false
	}
	return p.xDrawValue(st, moves[held], before) - p.xDrawValue(st, moves[held], after), after, true
}

// maxX is the largest X up to offered that units pay for a draw costing
// dc at the offered X, with xs X symbols; 0 when none does.
func maxX(units []manaUnit, dc manaCost, offered, xs int) int {
	for x := offered; x > 0; x-- {
		rc := dc
		rc.generic -= (offered - x) * xs
		if canPay(units, rc) {
			return x
		}
	}
	return 0
}

// xDrawValue is the held X draw m priced at X=x, never below nothing:
// at X=0 it is not cast this round.
func (p *Policy) xDrawValue(st *state, m legal.Move, x int) float64 {
	if x < 1 {
		return 0
	}
	mx, ok := withXValue(m, x)
	if !ok {
		return 0
	}
	v, _ := p.valueOf(st, mx)
	return max(v, 0)
}

// takeShrinksHeldX reports whether take (priced takeVal) waits for the
// held X draw moves[held], with the reason the pass gives.
func (p *Policy) takeShrinksHeldX(st *state, moves []legal.Move, take int, takeVal float64, held int) (string, bool) {
	loss, x, ok := p.heldXLoss(st, moves, take, held)
	if !ok || loss <= takeVal {
		return "", false
	}
	return fmt.Sprintf(", over %s (+%.2f), which leaves it X=%d (−%.2f)", moves[take].Label, takeVal, x, loss), true
}
