package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// spare_rock_hand.go is #7276's Config.SpareRockHandNeed.
//
// spareManaSource (#5085, spare_mana.go) calls a mana rock spare when
// the bot's other sources cover manaWant: the single dearest card in its
// hand or command zone. A hand of several four- and five-drops needs
// more than its dearest card, and so does a hand still holding a mana
// rock it can cast now. #3615 judged27 found six activate windows, rounds
// 4–7, where Mind Stone or Commander's Sphere was cashed in for a card
// (a card, 1.20, less SpareManaSourceCost, 0.50) while the hand still
// wanted the mana: three four-drops beside five lands
// (judged-770c1b56-723-s0), Izoni at {2}{B}{B}{G}{G} beside a four-drop
// (judged-27e4ee25-938-s2), a castable Talisman (judged-d381aa57-1064-s1)
// or Thought Vessel (judged-48e4bed4-1210-s3).
//
// With the switch on, a rock is spare only when
//   - the other sources cover the two dearest cards in hand or the
//     command zone together (commander tax included), the mana for this
//     turn's and next turn's plays, and
//   - no mana permanent in hand is castable in this window: the rock
//     that develops the bot's mana comes first, and the draw can wait
//     for the next window, when the new rock may make the old one spare.
//
// The want is not capped when SpareRockFullWant is on, and capped at
// RampWantCap with it off, as manaWant is. A hand of one card reads as
// before.

// spareRockHandWant is the mana the bot's two dearest nonland cards in
// hand or command zone cost together.
func (p *Policy) spareRockHandWant(st *state) int {
	if st.seat == nil {
		return 0
	}
	first, second := 0, 0
	skip := p.spareWantSkips(st)
	consider := func(c *protocol.CardView, tax int) {
		if isLand(c) || (skip != nil && skip(c)) {
			return
		}
		mv := manaValue(c.ManaCost, 0) + tax
		switch {
		case mv > first:
			first, second = mv, first
		case mv > second:
			second = mv
		}
	}
	for i := range st.seat.Hand.Cards {
		consider(&st.seat.Hand.Cards[i], 0)
	}
	for i := range st.seat.Command.Cards {
		c := &st.seat.Command.Cards[i]
		consider(c, 2*st.seat.CommanderCasts[c.InstanceID])
	}
	want := first + second
	if !p.cfg.SpareRockFullWant {
		want = min(want, p.cfg.RampWantCap)
	}
	return want
}

// manaRockInHandFirst reports whether a nonland mana permanent in the
// bot's hand comes before the draw `rock` is given up for: one of this
// window's moves casts it or, with Config.HandRockNextTurn on, the bot's
// `others` mana could next turn (hand_rock_next.go).
//
// With Config.HandRockMatchesMana on (#7412, strength9) the castable rock
// counts against `rock`, the rock a cost gives up, only when it makes at
// least as much mana a turn. The gate holds the draw so the new rock is
// cast first and takes the old one's place; one that makes less cannot.
// On the precon M3C table (seed 560004, second seating, turn 8)
// m3c-creative-energy held Dreamstone Hedron ({C}{C}{C}) and its "draw
// three cards" for a castable Commander's Sphere ({C}) beside nine other
// sources, never cast the Sphere, and drew a turn late, a land drop
// short. A Talisman or Thought Vessel against a one-mana rock (#7276's
// judged27 windows) still comes first.
func (p *Policy) manaRockInHandFirst(st *state, rock *protocol.CardView, others int) bool {
	castable := st.castableFromHand()
	hand := st.seatHand()
	for i := range hand {
		c := &hand[i]
		if isLand(c) || repeatableMana(c) <= 0 {
			continue
		}
		if !castable[c.InstanceID] && !p.handRockNextTurn(c, others) {
			continue
		}
		if p.cfg.HandRockMatchesMana && rock != nil && repeatableMana(c) < repeatableMana(rock) {
			continue
		}
		return true
	}
	return false
}
