package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// waitmain_hand.go is #6700's Config.WaitForMainFromHand: waitmain.go's
// gate for the two instant-speed plays from hand it did not see.
//
// waitsForMain reads "instant speed" off the card (an instant, or a
// printed flash) and an activation off a battlefield permanent. Two kinds
// of play in the bot's own upkeep and draw step are neither, and spent
// the main phase's mana as before the gate:
//
//   - a cast another permanent lets the bot make at instant speed.
//     `judged-5484c787-1416-s0`: Kianne, Corrupted Memory gave the bot's
//     even spells flash, and it cast Thelonite Hermit in its upkeep for
//     four of its six mana. A cast offered before the main phase is at
//     instant speed whatever the card prints (CR 307.1, CR 302.1), and
//     from hand the main phase offers it with no permission at all;
//   - an ability that discards its own card from hand: cycling and
//     channel. `judged-0c5ca041-443-s3`: Shark Typhoon cycled for X=3 in
//     the draw step, tapping out, with a land in hand that made the six
//     mana to cast it.
//
// Both must cost mana. A play the main phase would not offer, or offers
// too late, is not held:
//
//   - a miracle cast (CR 702.94a), whose window closes when the bot
//     passes. An instant with miracle was held by the gate above;
//   - an activation its label says is only for the bot's upkeep;
//   - in the upkeep, an answer from hand aimed at a permanent that
//     punishes the bot's draw, as removesDrawPunisher has it for a cast.
//
// Only the hand is read. The top card of the library may be another card
// after the draw, an exile play has its own duration, and most upkeep-only
// abilities outside the battlefield are a graveyard's.

// handPlayWaitsForMain reports whether m is a play from hand that costs
// mana and waits for the bot's main phase.
func (p *Policy) handPlayWaitsForMain(st *state, m legal.Move) bool {
	if !p.cfg.WaitForMainFromHand || !p.beforeMain(st) {
		return false
	}
	switch m.Kind {
	case legal.KindCast:
		cp := decode[castParams](m.Params)
		if st.handCard(cp.InstanceID) == nil || m.Cost == nil || !costsMana(m.Cost.Mana) {
			return false
		}
		return !(p.cfg.KeepAnswers && p.removesDrawPunisher(st, m))
	case legal.KindActivate:
		ap := decode[activateParams](m.Params)
		c := st.handCard(ap.SourceCardID)
		if c == nil {
			return false
		}
		for i := range c.ZoneAbilities {
			row := &c.ZoneAbilities[i]
			if row.Index != ap.AbilityIndex {
				continue
			}
			return row.DiscardSelf && !row.SorcerySpeed && costsMana(row.ManaCost) &&
				!p.answersDrawPunisher(st, ap)
		}
	}
	return false
}

// closesBeforeMain reports whether m is a play the main phase will not
// offer, so that the gate must not hold it: a miracle cast, or an
// activation that only the bot's upkeep allows.
func (p *Policy) closesBeforeMain(st *state, m legal.Move) bool {
	if !p.cfg.WaitForMainFromHand {
		return false
	}
	switch m.Kind {
	case legal.KindCast:
		return decode[castParams](m.Params).AlternativeCost == "miracle"
	case legal.KindActivate:
		ap := decode[activateParams](m.Params)
		if src := st.bf[ap.SourceCardID]; src != nil {
			row := activatedRow(src, ap.AbilityIndex)
			return row != nil && strings.Contains(strings.ToLower(row.Label), "only during your upkeep")
		}
	}
	return false
}

// answersDrawPunisher reports whether an activation in the bot's upkeep
// targets an opposing permanent with a row that fires on the bot's draw.
func (p *Policy) answersDrawPunisher(st *state, ap activateParams) bool {
	if !p.cfg.KeepAnswers || !st.myTurn || st.step != "upkeep" {
		return false
	}
	for _, t := range ap.Targets {
		if bc := st.bf[t.ID]; t.Kind == "card" && bc != nil && bc.Controller != st.me && firesOnOpponentDraw(bc) {
			return true
		}
	}
	return false
}

// handCard is the card in the bot's hand with this ID, or nil.
func (st *state) handCard(id string) *protocol.CardView {
	if st.seat == nil {
		return nil
	}
	for i := range st.seat.Hand.Cards {
		if st.seat.Hand.Cards[i].InstanceID == id {
			return &st.seat.Hand.Cards[i]
		}
	}
	return nil
}

// costsMana reports whether a mana cost string asks for any mana.
func costsMana(cost string) bool { return cost != "" && cost != "{0}" }
