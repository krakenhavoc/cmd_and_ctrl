package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// lasting_marks.go is #7635's Config.PriceLastingMarks: a pick whose clause
// declares a lasting change (target purpose `lasting`) and so removes
// nothing.
//
// An undeclared pick of an opponent's permanent is priced as removal. A
// row that only puts a named counter on it is not: Bounty Board's bounty
// counter pays out only if the creature dies later, to every opponent of
// its controller, and the bot spent its last two mana on one at Zinnia,
// Valley's Voice at +3.26 over casting Charismatic Conqueror at +2.49
// (judged-b62ff169-441-s2). A menace or an indestructible counter there is
// worse still, a gift.
//
// Nothing on the wire says what a mark pays or how likely it is to, so it
// is worth what the bot's own pick of a helpful effect is, "a little"
// (OwnPermanentTarget), and a trace of the creature's worth to choose
// between targets:
//
//   - a harm at an opponent's permanent is worth that, so the row still
//     has a use for mana nothing else wants;
//   - a harm at the bot's own, or a benefit at an opponent's, costs it;
//   - a benefit at the bot's own keeps the ordinary price.
//
// With Config.TeamLosses a harm at the teammate's permanent costs it too
// (#8620): Bounty Board's payout goes to every opponent of the creature's
// controller, so on the teammate's creature it pays the other team
// (CR 810.8a, team_losses.go).

// lastingMarkTiebreak is the share of a permanent's worth that orders the
// targets of a mark.
const lastingMarkTiebreak = 0.02

// lastingMarkValue prices pick t by its declared lasting change. ok is
// false for a pick that declares none, one off the battlefield, and with
// the switch off.
func (p *Policy) lastingMarkValue(st *state, t targetRef, e *protocol.TargetPurposeView) (float64, bool) {
	if !p.cfg.PriceLastingMarks || e == nil || e.Lasting == "" {
		return 0, false
	}
	// #8557 (lasting_shrinks.go): -1/-1 counters, priced by whether they
	// kill, or with that switch off as the removal they were priced as.
	if lastingShrink(e) != nil {
		return 0, false
	}
	c := st.bf[t.ID]
	if c == nil {
		return 0, false
	}
	own, harm := c.Controller == st.me, e.Lasting == "harm"
	if own && !harm {
		return 0, false
	}
	v := p.cfg.OwnPermanentTarget + lastingMarkTiebreak*st.permanentValue(c)
	if own || !harm || p.teamLossCard(st, c) {
		return -v, true
	}
	return v, true
}
