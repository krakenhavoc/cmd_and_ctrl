package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// exile_land_hold.go is Config.HoldExileLand (#8031): Bojuka Bog is kept
// in hand while no graveyard is worth exiling and another land can be
// played instead.
//
// The land drop priced Bog as any tapped land, plus landDropExileValue,
// which is zero until an opposing graveyard holds a creature card of mana
// value 4 or more. On a turn with mana to spare the idle-tapland rule put
// it ahead of a basic, so in bot81's 24 games four of seven early Bogs had
// another land in hand: esper-control played it on turn 1 into four empty
// graveyards (seed 8181102) over Underground River, and mono-black played
// it on turn 6 into three cards over Fabled Passage with Meren of Clan Nel
// Toth on the battlefield (8181201). Its exile is the deck's one answer to
// a reanimator's graveyard, spent on nothing.
//
// With the switch on, such a land pays exileLandHoldCost on the drop when
// another land is in hand and every living opponent that shows a
// reanimation engine (reanimatorSeat: a reanimating row on its
// battlefield or its commander's, Meren's experience return included) has
// a graveyard not yet worth exiling: below exileLandHoldBar by
// graveyardHateValue, the price the trigger's target is chosen by, and no
// creature card of mana value landDropExileMinMV or more. A dredge card in
// any opposing graveyard is an engine there already (#6900), so it ends
// the hold too. Another seat's graveyard does not end the
// hold: no engine of its own brings those cards back (8181201's Acidic
// Slime sat in mono-green-stompy's graveyard while Meren's was empty).
// The only land in hand, an engine's graveyard worth it, or a table with
// no engine is priced as before: there the tapped Bog on an idle turn is
// the tempo play the strength suite's tapland-first positions ask for,
// ahead of a shockland that can enter untapped later.

// exileLandHoldBar is the graveyard a Bog drop is worth spending on, in
// graveyardHateValue's units (0.3 a card, 0.3 more for a creature card):
// five cards, or three creature cards.
const exileLandHoldBar = 1.5

// exileLandHoldCost puts the held drop below any other land drop's price
// (LandValue and the up to +0.5 the ordering rules add), and keeps it
// above PassThreshold.
const exileLandHoldCost = 1.0

// exileLandHold is what the drop of land c pays for spending its
// graveyard exile on nothing (see above): exileLandHoldCost or zero.
func (p *Policy) exileLandHold(st *state, c *protocol.CardView) float64 {
	if !p.cfg.HoldExileLand || !exilesGraveyardRow(c) || st.seat == nil {
		return 0
	}
	other := false
	for i := range st.seat.Hand.Cards {
		h := &st.seat.Hand.Cards[i]
		if h.InstanceID != c.InstanceID && isLand(h) {
			other = true
			break
		}
	}
	if !other {
		return 0
	}
	engines := 0
	for i := range st.view.Seats {
		s := &st.view.Seats[i]
		if s.ID == st.me || s.Eliminated {
			continue
		}
		if dredgeCard(s) {
			return 0
		}
		if !st.reanimatorSeat(s) {
			continue
		}
		engines++
		if st.graveyardHateValue(p.cfg, []targetRef{{Kind: "player", ID: s.ID}}) >= exileLandHoldBar || bigCreatureCard(s) {
			return 0
		}
	}
	if engines == 0 {
		return 0
	}
	return exileLandHoldCost
}

// bigCreatureCard reports whether seat s's graveyard holds a creature
// card of mana value landDropExileMinMV or more, the reanimation target
// landDropExileValue prices.
func bigCreatureCard(s *protocol.PlayerView) bool {
	for j := range s.Graveyard.Cards {
		g := &s.Graveyard.Cards[j]
		if isCreature(g) && manaValue(g.ManaCost, 0) >= landDropExileMinMV {
			return true
		}
	}
	return false
}

// reanimatorSeat reports whether opposing seat s shows a reanimation
// engine: a permanent it controls or a commander in its command zone with
// a row that returns a creature card from a graveyard to the battlefield
// (rowsReanimate, or Meren of Clan Nel Toth's experience return).
func (st *state) reanimatorSeat(s *protocol.PlayerView) bool {
	for _, b := range st.bfCards() {
		if b.Controller == s.ID && reanimatorRows(b) {
			return true
		}
	}
	for j := range s.Command.Cards {
		if reanimatorRows(&s.Command.Cards[j]) {
			return true
		}
	}
	return false
}

// dredgeCard reports whether seat s's graveyard holds a dredge card.
func dredgeCard(s *protocol.PlayerView) bool {
	for j := range s.Graveyard.Cards {
		if s.Graveyard.Cards[j].Dredge > 0 {
			return true
		}
	}
	return false
}

// reanimatorRows is rowsReanimate, plus a target that returns within
// experience counters (Meren of Clan Nel Toth).
func reanimatorRows(c *protocol.CardView) bool {
	if rowsReanimate(c) {
		return true
	}
	for i := range c.AbilityRows {
		pp := c.AbilityRows[i].Purpose
		if pp == nil || pp.Targets == nil || c.Unimplemented {
			continue
		}
		for _, t := range *pp.Targets {
			if t.ReturnsWithinExperience {
				return true
			}
		}
	}
	return false
}
