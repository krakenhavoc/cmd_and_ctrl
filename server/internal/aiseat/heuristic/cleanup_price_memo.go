package heuristic

import (
	"reflect"
	"unsafe"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_price_memo.go — #9914: the cleanup discard's price of each card
// in hand, worked out once a state.
//
// cleanupDiscardsWithout (cleanup_release.go) ranks the card a cast takes
// out of hand against every other card in it, and it is asked once for
// every cast on offer, by the release check and again by each hold that
// defers to it (holdsRemoval, holdsFlash, holdsFuel). In an end step with
// a 22-card hand and 31 casts that was about 680 cleanupPrice calls, each
// a full handKeepValue, and one decision took 1.4 to 2.9 seconds (seed
// 5006, turn 12, the Esper seat).
//
// A card's price depends on the state and the card, never on the move, so
// it is kept by instance ID. The state is changed in place in places
// (withHandOut swaps the bot's seat, draw_tax.go lends mana, the bounce,
// hold and cycling pricers set flags and maps for a call), and a copy of
// the state shares the pointer, so the memory answers only while every
// field it was made under is unchanged (cleanupPriceInputs): the owner,
// the view, the seat and its hand, and each field a pricer sets in place,
// maps by identity and size. Anything else and it starts afresh.

// cleanupPriceMemo is one state's cleanup prices, by instance ID.
type cleanupPriceMemo struct {
	in     cleanupPriceInputs
	prices map[string]float64
}

// cleanupPriceInputs is what a cleanup price reads that can change under
// one state: the fields set in place outside newState.
type cleanupPriceInputs struct {
	cfg    *Policy
	owner  *state
	view   *protocol.GameView
	seat   *protocol.PlayerView
	hand   *protocol.CardView // &seat.Hand.Cards[0]
	nhand  int
	myEval *SeatEval

	myMana, moveDraws, startLife                       int
	step, cleanupKept, asked                           string
	myTurn, sorcerySpeed, leftover                     bool
	handRowPricing, heldPricing, targetsStay           bool
	choiceWindow, drawAtEndStep, pricedAfterCombat     bool
	flickerTaps, beforeMyUntap, beforeMyMain           bool
	grantPay                                           *grantPay
	restrictClasses                                    *manaClasses
	threat                                             *TableThreat
	searchPickLast                                     *protocol.CardView
	searchPicked                                       *protocol.CardView // &searchPicked[0]
	nsearchPicked                                      int
	bounced, altPaid, leaving, noBlock, attackOffers   mapID
	graveyard, choices, bf, mine, sweptBefore, heldUp  mapID
	landUnlocks, landSpend, enterSeen, borrowed, exile mapID
	stack, countersAt                                  mapID
}

// mapID names a map by identity and size: a map filled or emptied in
// place changes its size, and one swapped for another its identity.
type mapID struct {
	p unsafe.Pointer
	n int
}

func idOf(m any) mapID {
	v := reflect.ValueOf(m)
	if !v.IsValid() || v.IsNil() {
		return mapID{}
	}
	return mapID{p: v.UnsafePointer(), n: v.Len()}
}

// cleanupPriceKey is st's cleanupPriceInputs as they stand.
func (p *Policy) cleanupPriceKey(st *state) cleanupPriceInputs {
	k := cleanupPriceInputs{
		cfg: p, owner: st, view: st.view, seat: st.seat, myEval: st.myEval,
		myMana: st.myMana, moveDraws: st.moveDraws, startLife: st.startLife,
		step: st.step, cleanupKept: st.cleanupKept, asked: st.asked,
		myTurn: st.myTurn, sorcerySpeed: st.sorcerySpeed, leftover: st.leftover,
		handRowPricing: st.handRowPricing, heldPricing: st.heldPricing, targetsStay: st.targetsStay,
		choiceWindow: st.choiceWindow, drawAtEndStep: st.drawAtEndStep, pricedAfterCombat: st.pricedAfterCombat,
		flickerTaps: st.flickerTaps, beforeMyUntap: st.beforeMyUntap, beforeMyMain: st.beforeMyMain,
		grantPay: st.grantPay, restrictClasses: st.restrictClasses, threat: st.threat,
		searchPickLast: st.searchPickLast, nsearchPicked: len(st.searchPicked),
		bounced: idOf(st.bounced), altPaid: idOf(st.altPaid), leaving: idOf(st.leaving),
		noBlock: idOf(st.noBlock), attackOffers: idOf(st.attackOffers),
		graveyard: idOf(st.graveyard), choices: idOf(st.choices), bf: idOf(st.bf), mine: idOf(st.mine),
		sweptBefore: idOf(st.sweptBefore), heldUp: idOf(st.heldUp),
		landUnlocks: idOf(st.landUnlocks), landSpend: idOf(st.landSpend), enterSeen: idOf(st.enterSeen),
		borrowed: idOf(st.borrowed), exile: idOf(st.exile), stack: idOf(st.stack), countersAt: idOf(st.countersAt),
	}
	if st.seat != nil {
		k.nhand = len(st.seat.Hand.Cards)
		if k.nhand > 0 {
			k.hand = &st.seat.Hand.Cards[0]
		}
	}
	if len(st.searchPicked) > 0 {
		k.searchPicked = st.searchPicked[0]
	}
	return k
}

// cleanupPriceMemoCheck makes every remembered price be worked out again
// and compared (tests only).
var cleanupPriceMemoCheck bool

// cleanupPriceOnce is cleanupPrice, from st's memory when it holds it.
func (p *Policy) cleanupPriceOnce(st *state, id string) float64 {
	if !p.cfg.CleanupPriceOnce {
		return p.cleanupPrice(st, id)
	}
	want := p.cleanupPriceKey(st)
	m := st.cleanupPrices
	if m == nil || m.in != want {
		m = &cleanupPriceMemo{in: want, prices: map[string]float64{}}
		st.cleanupPrices = m
	}
	if v, ok := m.prices[id]; ok {
		if cleanupPriceMemoCheck {
			if fresh := p.cleanupPrice(st, id); fresh != v {
				panic("cleanup price memo: " + id + " moved under one state")
			}
		}
		return v
	}
	v := p.cleanupPrice(st, id)
	// The price may have set something in place on its way (a memo of its
	// own or a flag it restores): keep it only if the inputs stand.
	if p.cleanupPriceKey(st) == want {
		m.prices[id] = v
	}
	return v
}
