package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pick_adjust.go is where #7627's switches on a target the bot picks for
// its own trigger meet: each reads the price choiceValue gave the pick and
// says what the pick is worth instead. Every one lives in its own file.

// ownPick is a pick_target the bot answers for itself, and the cards on
// the battlefield it picks. ok is false for any other move.
func (st *state) ownPick(m legal.Move) (ch *protocol.PendingChoiceView, picks []*protocol.CardView, ok bool) {
	if st.view == nil || m.Type == legal.TypeDiscardSelection {
		return nil, nil, false
	}
	cp := decode[choiceParams](m.Params)
	ch = st.choices[cp.ChoiceID]
	if ch == nil || ch.Kind != choicePickTarget || ch.PickTarget == nil || (ch.PickTarget.ChosenFor != "" && ch.PickTarget.ChosenFor != st.me) {
		return nil, nil, false
	}
	targets := cp.Targets
	if cp.Target != nil {
		targets = append(append([]targetRef(nil), targets...), *cp.Target)
	}
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil {
			// A player, or a card elsewhere: the price stands.
			return ch, nil, false
		}
		picks = append(picks, c)
	}
	return ch, picks, len(picks) > 0
}

// adjustPick is what answer m is worth once #7627's switches have read
// the pick, given v, choiceValue's price for it.
func (p *Policy) adjustPick(st *state, m legal.Move, v float64, why string) (float64, string) {
	ch, picks, ok := st.ownPick(m)
	if !ok {
		return v, why
	}
	v, why = p.attackerShieldPick(st, ch, picks, v, why)
	v, why = p.leavingPick(st, ch, picks, v, why)
	return p.wardChargedPick(st, picks, v, why)
}
