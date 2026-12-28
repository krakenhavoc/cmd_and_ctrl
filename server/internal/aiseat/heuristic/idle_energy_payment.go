package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_energy_payment.go is Config.EnergyBuysUsableJumpStart (#9416): "you
// may pay {E}{E}" to give an instant or sorcery card in the bot's graveyard
// jump-start is declined when no such card could be cast with it this turn.
//
// An energy payment is priced by the counters it spends (ADR 0129 §7) and
// never below the decline, whatever it buys. With no cards in hand the bot
// paid Filigree Racer's {E}{E} on two turns running for a Beast Within it
// could not cast: jump-start costs a discard on top of the card's mana cost
// (CR 702.133a), and the grant ends with the turn. The energy stays with the
// bot, so a payment that buys nothing is declined.
//
// The payment is still made whenever one card could be cast. Which card the
// trigger then picks (#8178), whether the cast is worth the discard, and
// the price of a counter are not read here.

// jumpStartPaymentText is how a may-pay question says it grants jump-start:
// "pay {E}{E} to give an instant or sorcery card in your graveyard
// jump-start until end of turn?".
const jumpStartPaymentText = " to give an instant or sorcery card in your graveyard jump-start"

// idleJumpStartPayment reports a may-pay of the bot's own energy for a
// jump-start it could not use this turn: nothing in hand to discard, or no
// instant or sorcery in its graveyard it has the mana for, a counterspell
// aside.
func (p *Policy) idleJumpStartPayment(st *state, ch *protocol.PendingChoiceView) bool {
	if !p.cfg.EnergyBuysUsableJumpStart || ch == nil || ch.PayEnergy == nil || ch.Chooser != st.me || ch.AnyPlayerOffer != nil || st.seat == nil {
		return false
	}
	if !strings.Contains(strings.ToLower(ch.Reason), jumpStartPaymentText) {
		return false
	}
	hand := len(st.seatHand())
	if hand == 0 {
		return true
	}
	mana := st.openManaOf(st.me)
	for _, run := range st.seat.ManaPool {
		mana += run.Count
	}
	if hand > 1 {
		// The land it would play can't be the card it discards.
		mana += p.landDropManaToCome(st)
	}
	for _, c := range st.myGraveyardCards() {
		if !isType(c, "instant") && !isType(c, "sorcery") {
			continue
		}
		if c.Purpose != nil && c.Purpose.TargetsSpell {
			// Nothing to aim at unless an opponent answers this turn.
			continue
		}
		if manaValue(castCost(c), 0) <= mana {
			return false
		}
	}
	return true
}
