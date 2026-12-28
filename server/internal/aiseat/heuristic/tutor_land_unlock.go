package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// tutor_land_unlock.go is Config.TutorLandUnlocksHand (#9126): a tutor to
// hand or top prices a land it offers by what that land adds to the hand
// the bot holds.
//
// tutorPickBase priced a land as libraryPickValue does, a flat
// Weights.ManaSource*1.5 plus its colour fit, whatever the hand was
// waiting for. A spell is priced at its keep value, cut by
// DistanceDiscount for each mana it is short. So a mana-screwed bot
// tutored a cheap spell it could cast now and left the hand stuck: Demonic
// Tutor on two Swamps on turn five, no land in hand, holding a three-, a
// five- and a six-drop, took a castable 2/2 (2.91) over the Swamp (1.61)
// that casts the three-drop next turn and brings the others a turn nearer.
//
// With the switch on, a land is worth at least landKeepValue with the land
// put in the hand: for each held spell, its keep value with the land as
// one more drop less its value without, the same price a land in hand
// keeps against a discard. A hand that is castable, or already holds its
// next drops, gains nothing from it, so the old price stands. A spare land
// (rampSpare: RampWantCap sources, or the next drops in hand) is left as
// it was.

// tutoredLandUnlock is what land, taken into the bot's hand, adds to the
// spells it holds. Zero with the switch off or the land a spare.
func (st *state) tutoredLandUnlock(cfg Config, land *protocol.CardView, sources int) float64 {
	if !cfg.TutorLandUnlocksHand || land == nil || st.seat == nil || st.rampSpare(cfg, sources) {
		return 0
	}
	var v float64
	st.withHandIn(land, func() { v = st.landKeepValue(cfg, land, sources) })
	return v
}

// withHandIn runs f with c added to the bot's own hand, as seatHand and
// st.seat see it. The view itself is not changed: st.seat is a copy for
// the call, as withHandOut has it.
func (st *state) withHandIn(c *protocol.CardView, f func()) {
	orig := st.seat
	cp := *orig
	cp.Hand.Cards = append(append(make([]protocol.CardView, 0, len(orig.Hand.Cards)+1), orig.Hand.Cards...), *c)
	st.seat = &cp
	defer func() { st.seat = orig }()
	f()
}
