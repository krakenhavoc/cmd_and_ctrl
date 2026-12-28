package heuristic

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tap_offer.go is Config.PriceTapOffers (#7617): an opponent's "you may tap
// that permanent. If you don't, I create a token" is answered by what the
// tap costs against what the token is worth.
//
// Charismatic Conqueror asks it of every creature and artifact that enters
// untapped. The prompt is a confirm, whose accept is a flat yes, so the bot
// tapped whatever it had just cast: a 6/6 reach Kodama of the East Tree at
// 23 life facing three boards (judged-ce8cc171-1023-s1), and Winter, a
// deathtouch blocker, on the turn before a 10/10 and a 17/17 could attack
// (judged-3d2d1a20-1544-s1). Each saved the opponent from a 1/1.
//
// The tap costs:
//
//   - a creature that could block an opposing one and live or kill it, what
//     an activation that taps it pays: the flat blocker and, before the
//     bot's attack, the attack it gives up (tapCreatureCost);
//   - any other creature, the attack alone;
//   - at least the crack-back with it tapped less the crack-back with it
//     home, until the bot's next untap (tapKeepExtra, tap_keep.go);
//   - a mana source, on the bot's own turn, one mana.
//
// The tokens are priced at the opposition weights (giftsValue). The
// bot taps when the tap costs no more, so a creature with nothing to block,
// or one that is about to untap, still denies the token.
//
// The card declares both halves on the prompt (AcceptTaps, DeclineTokens:
// effects.MayChoice), so no wording is read.

// tapOfferSubject is the bot's untapped permanent an opponent's tap offer
// is about, nil when ch is no such offer.
func (st *state) tapOfferSubject(ch *protocol.PendingChoiceView) *protocol.CardView {
	if ch == nil || ch.Kind != choiceConfirm || ch.Chooser != st.me || ch.AcceptTaps == "" || ch.DeclineTokens <= 0 {
		return nil
	}
	src, c := st.bf[ch.Source], st.bf[ch.AcceptTaps]
	if src == nil || src.Controller == st.me || c == nil || c.Controller != st.me || c.Tapped {
		return nil
	}
	return c
}

// tapOfferAnswer scores one answer to an opponent's tap offer; ok is false
// for any other prompt.
func (p *Policy) tapOfferAnswer(st *state, ch *protocol.PendingChoiceView, yes bool) (float64, string, bool) {
	if !p.cfg.PriceTapOffers {
		return 0, "", false
	}
	c := st.tapOfferSubject(ch)
	if c == nil {
		return 0, "", false
	}
	if p.tapLoopSpent(st, ch) {
		// #9254 (tap_offer_loop.go): only the tap ends this loop.
		if yes {
			return 1, "tap offer: declined all turn, the tap ends the loop", true
		}
		return 0.25, "tap offer: declining keeps the loop going", true
	}
	cost := p.offeredTapCost(st, c)
	token := -p.giftsValue(st, map[string]*giftAmounts{st.bf[ch.Source].Controller: {tokens: ch.DeclineTokens}}, nil)
	if yes == (cost <= token) {
		return 1, fmt.Sprintf("tap offer: the tap costs %.2f, the tokens %.2f", cost, token), true
	}
	return 0.25, fmt.Sprintf("tap offer: the tap costs %.2f, the tokens %.2f", cost, token), true
}

// offeredTapCost is what tapping the bot's own c now costs it until its
// next untap.
func (p *Policy) offeredTapCost(st *state, c *protocol.CardView) float64 {
	var v float64
	if isCreature(c) {
		v = p.tapCreatureCost(st, c)
		if v > 0 && !st.worthwhileBlocker(c) {
			v = max(v-tappedBlocker, 0)
		}
		v += p.tapKeepExtra(st, []*protocol.CardView{c}, v, nil, nil)
	}
	// A creature's {T} ability waits for its summoning sickness (CR 302.6).
	if st.myTurn && repeatableMana(c) > 0 && (!isCreature(c) || !c.SummoningSick || hasKeyword(c, "haste")) {
		v += st.w.ManaSource
	}
	return v
}

// worthwhileBlocker reports whether the bot's c could block some opposing
// creature that may attack the bot, and live or kill it.
func (st *state) worthwhileBlocker(c *protocol.CardView) bool {
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller == st.me || !isCreature(a) || combatPower(a) <= 0 || hasKeyword(a, "defender") || st.goadedAway(a) {
			continue
		}
		if couldBlock(st, st.me, a, c) && (!kills(a, c) || kills(c, a)) {
			return true
		}
	}
	return false
}
