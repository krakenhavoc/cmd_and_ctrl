package heuristic

import (
	"reflect"
	"unsafe"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_price_memo.go — #9914: each card's cleanup price, worked out
// once per decision.
//
// cleanupDiscardsWithout (cleanup_release.go) is asked once for each
// cast move, and every time it prices the cast card and every other card
// in hand. In the bot's own end step with a big hand that was most of the
// decision: seed 5006 of `--seed 5000 --lockstep --rotate` on curated
// table 1, turn 12, Esper control holding 22 cards with 31 casts, spent
// about 80% of a 1.1–2.9 s decision in some 700 handKeepValue reads of
// the same 22 cards. A card's price depends on the state and the card,
// never on the move asked about.
//
// The memory belongs to one state and is dropped when anything the price
// reads could have moved (cleanupPriceInputs). The state's own
// construction (keptAtCleanup runs before the evaluations are filled
// in), a move's own pricing (moveDraws, altPaid, bounced), a forecast
// with another seat or view, and the windows that set a flag for one
// question all show up there, so an answer is only handed out again to a
// state that would compute the same one.

// mapKey names one map by identity and size: a map built afresh, or one
// written into, is a different key.
type mapKey struct {
	at unsafe.Pointer
	n  int
}

func keyOfMap[M ~map[K]V, K comparable, V any](m M) mapKey {
	if m == nil {
		return mapKey{}
	}
	return mapKey{at: reflect.ValueOf(m).UnsafePointer(), n: len(m)}
}

// cleanupPriceInputs is what a cleanup price reads that can change while
// one state is alive.
type cleanupPriceInputs struct {
	// owner is the state itself: a copy (a forecast, the plan's next
	// board) starts its own memory.
	owner                                   *state
	p                                       *Policy
	view                                    *protocol.GameView
	seat                                    *protocol.PlayerView
	hand                                    int
	myEval                                  *SeatEval
	evals, altPaid, bounced, heldUp         mapKey
	heldPickBest, punisherCardBest, bf      mapKey
	mine, stack, graveyard, exile           mapKey
	myMana, moveDraws                       int
	cleanupKept, asked, step                string
	myTurn, drawAtEndStep, handRowPricing   bool
	heldPricing, choiceWindow, sorcerySpeed bool
	searchPickLast                          *protocol.CardView
	opps                                    int
}

// cleanupPriceMemo is one state's cleanup prices, by instance ID, and
// what they were worked out from.
type cleanupPriceMemo struct {
	in     cleanupPriceInputs
	prices map[string]float64
}

func (p *Policy) cleanupPriceInputs(st *state) cleanupPriceInputs {
	in := cleanupPriceInputs{
		owner: st, p: p, view: st.view, seat: st.seat, myEval: st.myEval,
		evals: keyOfMap(st.evals), altPaid: keyOfMap(st.altPaid), bounced: keyOfMap(st.bounced),
		heldUp: keyOfMap(st.heldUp), heldPickBest: keyOfMap(st.heldPickBest),
		punisherCardBest: keyOfMap(st.punisherCardBest), bf: keyOfMap(st.bf),
		mine: keyOfMap(st.mine), stack: keyOfMap(st.stack), graveyard: keyOfMap(st.graveyard), exile: keyOfMap(st.exile),
		myMana: st.myMana, moveDraws: st.moveDraws,
		cleanupKept: st.cleanupKept, asked: st.asked, step: st.step,
		myTurn: st.myTurn, drawAtEndStep: st.drawAtEndStep, handRowPricing: st.handRowPricing,
		heldPricing: st.heldPricing, choiceWindow: st.choiceWindow, sorcerySpeed: st.sorcerySpeed,
		searchPickLast: st.searchPickLast, opps: len(st.opps),
	}
	if st.seat != nil {
		in.hand = len(st.seat.Hand.Cards)
	}
	return in
}

// cleanupPrice is cleanupPriceNow, from st's memory when it holds it.
func (p *Policy) cleanupPrice(st *state, id string) float64 {
	in := p.cleanupPriceInputs(st)
	m := st.cleanupPrices
	if m == nil || m.in != in {
		m = &cleanupPriceMemo{in: in, prices: map[string]float64{}}
		st.cleanupPrices = m
	}
	if v, ok := m.prices[id]; ok {
		return v
	}
	v := p.cleanupPriceNow(st, id)
	// Pricing a card can itself set and restore a flag (a held draw's
	// end-step read); keep the answer only if the inputs are as they were.
	if p.cleanupPriceInputs(st) == in {
		m.prices[id] = v
	}
	return v
}
