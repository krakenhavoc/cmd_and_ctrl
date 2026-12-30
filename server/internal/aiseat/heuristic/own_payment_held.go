package heuristic

import (
	"fmt"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_payment_held.go is #10246, under Config.TaxKeepsRemoval: on its own
// turn the bot does not pay its own "you may pay" trigger with the mana its
// instant removal needs on the opponents' turns, unless the payment buys
// more.
//
// taxAgainstRemoval (tax_held_removal.go) keeps that mana from an
// opponent's tax, and ownDrawAgainstHeld (may_pay_draw.go) from the bot's
// own draw on an opponent's turn. The bot's own payment with any other
// effect met no guard and took the default yes. At 9 life facing nine
// Vampires the bot held {2}{G} for Beast Within through both main phases,
// then in its end step paid Killer Service's {2} for a 4/4 Rhino with it
// and never cast Beast Within (judged-2988ac82-1707-s1).
//
// The removal is priced as taxAgainstRemoval prices it: holdRemovalShare
// of its best cast at an opposing creature. The payment is priced by the
// creature tokens its row declares (tokenBodyValue each). A row that
// declares nothing the bot can price keeps the default answer.

// ownPaymentAgainstRemoval answers the bot's own mana "you may pay" on its
// own turn when paying would leave instant removal uncastable. ok is false
// when it has nothing to say.
func (p *Policy) ownPaymentAgainstRemoval(st *state, ch *protocol.PendingChoiceView) (decline bool, why string, ok bool) {
	if !p.cfg.TaxKeepsRemoval || !p.cfg.HoldInstantRemoval || !st.myTurn || beforeMainStep(st.step) || st.seat == nil ||
		ch == nil || ch.Kind != choicePayUnless || ch.Chooser != st.me || ch.AcceptDraws > 0 ||
		ch.PayCost == "" || ch.PayCards != nil || len(ch.PayEither) > 0 || ch.PayEnergy != nil || ch.PayLife != nil ||
		ch.PayDamage != nil || ch.PayNothing || ch.TapCost != nil || ch.PhyrexianSymbols > 0 || ch.AnyPlayerOffer != nil {
		return false, "", false
	}
	src := st.bf[ch.Source]
	if src == nil || src.Controller != st.me {
		return false, "", false
	}
	gain, priced := p.ownPaymentGain(st, src, ch)
	if !priced {
		return false, "", false
	}
	tax := parseManaCost(ch.PayCost, 0)
	base := st.manaAvailable(p.manaModel(st))
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		v, mana, ok := p.heldRemovalPrice(st, c)
		if !ok || !costLeavesHeld(base, tax, mana) {
			continue
		}
		if keep := holdRemovalShare * v; keep > gain {
			return true, fmt.Sprintf("may pay: keep the mana for %s on their turns (+%.2f) over the payment (+%.2f)", c.Name, keep, gain), true
		}
	}
	return false, "", false
}

// ownPaymentGain is what the payment's row on src buys: the creature
// tokens it declares, each at tokenBodyValue. priced is false when no row
// of src matches the prompt or the row declares no token body.
func (p *Policy) ownPaymentGain(st *state, src *protocol.CardView, ch *protocol.PendingChoiceView) (gain float64, priced bool) {
	key := strings.ToLower(ch.AutoAnswerKey)
	if key == "" {
		return 0, false
	}
	for i := range src.AbilityRows {
		r := &src.AbilityRows[i]
		if r.Kind != "triggered" || r.Label == "" || !strings.Contains(key, strings.ToLower(r.Label)) {
			continue
		}
		body := tokenBody(r.Purpose)
		if body == nil {
			return 0, false
		}
		return float64(r.Purpose.CreatureTokens) * st.tokenBodyValue(p.cfg, body), true
	}
	return 0, false
}
