package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tapped_flicker.go is #9691's Config.TappedFlickers: a flicker spares the
// teammate's creatures, and one that returns its pick tapped (Eldrazi
// Displacer) is also a tap.
//
// At a Two-Headed Giant table the bot spent its spare mana on Displacer's
// "{2}{C}: Exile another target creature, then return it to the battlefield
// tapped under its owner's control" at its teammate's Storm Crow, twice, at
// +0.40 (seed 12012506). flicker_picks.go (#7086) read only the bot's own
// creatures as its own, so the teammate's was an opponent's: a token, as both
// Storm Crows were, took cardTargetValue's price for a pump, and it is gone for
// good (CR 111.7). An opponent's untapped blocker was worth nothing.
//
// With the switch on:
//
//   - a flicker of the teammate's permanent, by a row or a spell, is priced as
//     one of the bot's own: a token at its loss, and anything else at what
//     ownFlickerValue says, never the flat own-permanent price;
//   - a row that returns its pick tapped charges an untapped creature of the
//     bot's team for the attack and the block it gives up (teamTapCost);
//   - such a row's pick of an opponent's untapped creature is worth what a tap
//     of it stops (tapStops, tap_spells.go). Not when the creature is in
//     combat, or has an enters trigger the flicker would hand back.
//
// Off, all of them are priced as before.

// flickersTapped reports whether row exiles its pick and returns it tapped.
// The wire says that a clause flickers, not how the pick comes back, so the
// row's text is read for it.
func flickersTapped(row *protocol.ActivatedAbilityView) bool {
	if row == nil || row.Purpose == nil || row.Purpose.Targets == nil {
		return false
	}
	for _, e := range *row.Purpose.Targets {
		if e.Flickers {
			return strings.Contains(strings.ToLower(row.Label), "to the battlefield tapped")
		}
	}
	return false
}

// ownTappedFlicker is v, ok, ownFlickerValue's price of the bot's own
// permanent c, less the tap it returns with.
func (p *Policy) ownTappedFlicker(st *state, c *protocol.CardView, v float64, ok bool) (float64, bool) {
	if !p.cfg.TappedFlickers || !st.flickerTaps || c.IsToken || c.Tapped || !isCreature(c) || inCombatNow(st, c) {
		return v, ok
	}
	if !ok {
		v = p.cfg.OwnPermanentTarget
	}
	return v - p.teamTapCost(st, c), true
}

// mateFlickerValue is a flicker of the teammate's permanent c. False with the
// switch off, or when c is not the teammate's.
func (p *Policy) mateFlickerValue(st *state, c *protocol.CardView) (float64, bool) {
	if !p.cfg.TappedFlickers || !st.mateCard(c) {
		return 0, false
	}
	if c.IsToken {
		return -st.permanentValue(c), true
	}
	if inCombatNow(st, c) {
		// It leaves the combat the team chose.
		return -p.cfg.CombatGrant, true
	}
	ns := st.asMine(p, c.InstanceID)
	own := ns.bf[c.InstanceID]
	v, ok := p.ownFlickerValue(ns, own)
	if !ok {
		v = 0
	}
	return p.ownTappedFlicker(ns, own, v, true)
}

// flickerTapValue is a flicker of opposing nontoken permanent c: the tap it
// returns with.
func (p *Policy) flickerTapValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.TappedFlickers || !st.flickerTaps || !isCreature(c) || inCombatNow(st, c) || p.flickerRefires(st, c) {
		return 0
	}
	return p.tapStops(st, []*protocol.CardView{c})
}
