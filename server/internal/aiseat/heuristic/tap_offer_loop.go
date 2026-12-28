package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_offer_loop.go is the tap-offer half of Config.StopOptionalLoops
// (#9254): a loop the bot keeps going by saying no.
//
// Charismatic Conqueror asks an opponent to tap each artifact or creature
// that enters untapped, and makes a Vampire when they don't. With one on
// each side, the Vampire a declined tap makes is a creature entering under
// the other Conqueror, whose offer goes to the first one's controller, and
// so on. tap_offer.go prices each offer alone, the Vampire was always
// cheaper than the blocker, and a precon game made Vampires until its wall
// (LCC deal 790545, turn 12, over 800 permanents).
//
// As in optional_loop.go, no rule and no breaker stops it: every time round
// holds a player's decision (CR 104.4b, 732.2a). So the policy counts its
// own declines this turn, and past optionalLoopCap it answers "tap it",
// which makes no token. Only the bot's answer changes: a person facing the
// same offers is asked each time and may decline for ever, and the bot's tap
// ends the loop alone.
//
// The prompt names the permanent that entered, so its words are not the
// same all the way round. The count is by the asking card's name and
// controller, which are.
//
// The cap covers the bot's own answers and nothing else.

// tapOfferKey names a tap offer by the card that asks and who controls it.
func (st *state) tapOfferKey(ch *protocol.PendingChoiceView) string {
	src := st.bf[ch.Source]
	return src.Controller + "|" + src.Name
}

// tapLoopSpent reports whether the policy already declined this card's tap
// offers optionalLoopCap times this turn. ch is a tap offer
// (tapOfferSubject).
func (p *Policy) tapLoopSpent(st *state, ch *protocol.PendingChoiceView) bool {
	h := p.tapNoThisTurn
	if !p.cfg.StopOptionalLoops || h == nil || h.seat != st.me || h.turn != st.turn {
		return false
	}
	return h.counts[st.tapOfferKey(ch)] >= optionalLoopCap
}

// noteTapNo counts the decision when it declines a tap offer. A new turn
// forgets the last one's.
func (p *Policy) noteTapNo(st *state, moves []legal.Move, d aiseat.Decision) {
	if h := p.tapNoThisTurn; h != nil && (h.seat != st.me || h.turn != st.turn) {
		p.tapNoThisTurn = nil
	}
	if !p.cfg.StopOptionalLoops || d.Index < 0 || d.Index >= len(moves) || moves[d.Index].Kind != legal.KindChoice {
		return
	}
	cp := decode[choiceParams](moves[d.Index].Params)
	ch := st.choices[cp.ChoiceID]
	if st.tapOfferSubject(ch) == nil || cp.Apply == nil || *cp.Apply {
		return
	}
	if p.tapNoThisTurn == nil {
		p.tapNoThisTurn = &turnPickCounts{seat: st.me, turn: st.turn, counts: map[string]int{}}
	}
	p.tapNoThisTurn.counts[st.tapOfferKey(ch)]++
}
