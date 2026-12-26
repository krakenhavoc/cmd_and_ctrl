package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// idle_graveyard_cast.go is Config.ChargeIdleGraveyardCasts, #6655's
// idle_return.go for an enters trigger that lets the bot cast a card it
// picks from a graveyard (TargetPurpose.CastsThisTurn, #6699).
//
// Dire Fleet Daredevil's "exile target instant or sorcery card from an
// opponent's graveyard. You may cast it this turn" was priced as a live
// row whatever the graveyards held. With no instant or sorcery in any
// opponent's graveyard the trigger is removed from the stack (CR 603.3d),
// so the bot cast the Daredevil as a 2/1 first striker over Commander's
// Sphere and Embrace the Unknown, with its mana stalled and a land short
// (judged-6c41bead-485-s1, #8424). The cast is worth less by the row's own
// value and by the spell the trigger would take on a later turn,
// discounted one turn (handTurnDiscount), as an Eternal Witness with an
// empty graveyard is.
//
// The row says where its pick comes from only in its label, so the label
// is read: "an opponent's graveyard" narrows the graveyards to the
// opponents', and "instant or sorcery" narrows the cards. Without them
// any nonland card in any graveyard keeps the row live.
//
// It is a charge, not a refusal: with nothing better to do with the mana
// a body worth playing is still cast. A commander is not charged.

// idleGraveyardCastCost is what casting c now gives up when its enters
// trigger has no graveyard card to cast, 0 for every other card.
func (p *Policy) idleGraveyardCastCost(st *state, c *protocol.CardView) float64 {
	if !p.cfg.ChargeIdleGraveyardCasts || c == nil || c.Unimplemented || c.IsCommander || st.seat == nil ||
		!(isCreature(c) || isPermanentSpell(c)) {
		return 0
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "triggered" || r.Dies || r.Exert != "" || !castsFromGraveyard(r) {
			continue
		}
		if st.graveyardHoldsCast(r.Label) {
			return 0
		}
		row := st.w.RowTriggered
		if isCreature(c) {
			row *= st.w.SickCreature // as resolvedValueFor priced it
		}
		return row + handTurnDiscount*st.w.Hand
	}
	return 0
}

// castsFromGraveyard reports whether a row's declared target lets its
// controller cast the graveyard card it picks.
func castsFromGraveyard(r *protocol.AbilityRowView) bool {
	if r.Purpose == nil || r.Purpose.Targets == nil {
		return false
	}
	for _, t := range *r.Purpose.Targets {
		if t.CastsThisTurn {
			return true
		}
	}
	return false
}

// graveyardHoldsCast reports whether a graveyard the label names holds a
// card of the kind it names.
func (st *state) graveyardHoldsCast(label string) bool {
	l := strings.ToLower(label)
	opponents := strings.Contains(l, "opponent's graveyard")
	spells := strings.Contains(l, "instant or sorcery")
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if opponents && s.ID == st.me {
			continue
		}
		for j := range s.Graveyard.Cards {
			c := &s.Graveyard.Cards[j]
			if isLand(c) {
				continue
			}
			if !spells || isType(c, "instant") || isType(c, "sorcery") {
				return true
			}
		}
	}
	return false
}
