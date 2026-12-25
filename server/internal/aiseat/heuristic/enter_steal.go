package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_steal.go is Config.PriceEnterSteals (#7654): a permanent whose
// enters trigger takes control of a target permanent is priced with what
// it takes.
//
// With 6 mana the bot cast Thieving Skydiver unkicked beside a two-drop
// over the same card kicked for X=4, which takes an opponent's Thran
// Dynamo (judged-6bcbd4d5-803-s1). Both casts were priced as the 2/1 body,
// so the kicker's mana bought nothing. The card now declares
// `enters_steals`, inside `kicked` when the trigger needs the kicker, and
// `enters_steals_up_to_x` when X bounds the target's mana value.
//
// A steal is worth both of its halves on the best opposing target: the
// removal price (targetsValue), and the permanent on the bot's side at its
// board value with the ramp premium a mana source brings. The second half
// is weighed by RemovalConfidence, as the first already is: the trigger
// can be answered, and many of these last only while the creature does.
// A target the trigger can't take is left out: hexproof, shroud, a ward the
// bot can't pay after the cast, and a permanent that leaves with an owner
// the bot's attack kills this turn.

// entersStealsValue is what the enters steal this cast declares is worth.
func (p *Policy) entersStealsValue(st *state, card *protocol.CardView, cp castParams) float64 {
	_, v := p.bestEnterSteal(st, card, cp)
	return v
}

// bestEnterSteal is the permanent the enters steal this cast declares
// takes, and what taking it is worth. Nil and 0 when it takes nothing.
func (p *Policy) bestEnterSteal(st *state, card *protocol.CardView, cp castParams) (*protocol.CardView, float64) {
	if !p.cfg.PriceEnterSteals || card == nil || card.Purpose == nil || st.view == nil {
		return nil, 0
	}
	pp := enterStealPurpose(card, len(cp.OptionalCosts) > 0)
	if pp == nil {
		return nil, 0
	}
	kinds := strings.Split(pp.EntersSteals, ",")
	spent := manaValue(card.ManaCost, 0) + cp.XValue
	var taken *protocol.CardView
	best := 0.0
	for i := range st.view.Battlefield.Cards {
		t := &st.view.Battlefield.Cards[i]
		if t.Controller == st.me || st.passesAway(t) || !anyType(t, kinds) ||
			(pp.EntersStealsUpToX && manaValue(t.ManaCost, 0) > cp.XValue) ||
			hasKeyword(t, "hexproof") || hasKeyword(t, "shroud") ||
			st.wardUnpayableAfter(t, p.cfg.FaceDownWard, spent, 1) || p.ownerDiesThisTurn(st, t) {
			continue
		}
		mine := *t
		mine.Tapped = false
		gain := st.w.permanentValue(&mine) + p.rampFor(st, card, repeatableMana(&mine))
		if v := st.targetsValue(p.cfg, []targetRef{{Kind: "card", ID: t.InstanceID}}) + p.cfg.RemovalConfidence*gain; v > best {
			taken, best = t, v
		}
	}
	return taken, best
}

// enterStealPurpose is the purpose that declares card's enters steal: the
// card's own, or its kicker's on a kicked cast. Nil when neither does.
func enterStealPurpose(card *protocol.CardView, kicked bool) *protocol.PurposeView {
	if card == nil || card.Purpose == nil {
		return nil
	}
	if card.Purpose.EntersSteals != "" {
		return card.Purpose
	}
	if k := card.Purpose.Kicked; kicked && k != nil && k.EntersSteals != "" {
		return k
	}
	return nil
}
