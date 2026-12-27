package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chalice_counters.go is Config.ReadsManaValueCounters (#9047): the bot
// reads which of its own spells a Chalice of the Void counters.
//
// Chalice of the Void: "Whenever a player casts a spell with mana value
// equal to the number of charge counters on this artifact, counter that
// spell." In judged111's seed 11110201 the bot had its own Chalice on one
// counter and cast Wayfarer's Bauble into it, for nothing. The view said
// only "Counter that spell". The row now declares `counters_mana_value`.
//
// With the switch:
//
//   - a cast whose mana value is the count is declined, whoever controls the
//     Chalice. An X spell counts the X it is cast for, a face-down spell has
//     mana value 0, and a commander's tax is no part of its mana value;
//   - a spell the view says can't be countered (`cant_be_countered`) is cast
//     as before;
//   - a Chalice cast for X is charged a card (Weights.Hand) for each card of
//     the bot's own, in hand or in the command zone, that it would counter
//     from then on. What the opponents hold is not public, so nothing is
//     added for it.

// chaliceCountered is what a cast a Chalice counters is worth: below
// passing, as a cast its target's ward counters.
const chaliceCountered = tapsNoneDeclined

// spellManaValue is the mana value of card as the spell cast cp makes of
// it.
func spellManaValue(card *protocol.CardView, cp castParams) int {
	if castFaceDown(cp) {
		return 0
	}
	cost := card.ManaCost
	if card.Layout == "transform" && card.ActiveFace > 0 && len(card.Faces) > 0 {
		// A transforming card's back face has its front's mana value.
		cost = card.Faces[0].ManaCost
	}
	return manaValue(cost, cp.XValue)
}

// countedManaValue is the mana value c counters each spell of, and whether
// it counters any.
func countedManaValue(c *protocol.CardView) (int, bool) {
	if c == nil || c.Unimplemented {
		return 0, false
	}
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.CountersManaValue == "source_charge_counters" {
			return c.Counters["charge"], true
		}
	}
	return 0, false
}

// manaValueCountered reports whether a permanent on the battlefield
// counters each spell of mana value mv.
func (st *state) manaValueCountered(mv int) bool {
	if st.view == nil {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if n, ok := countedManaValue(c); ok && n == mv && !c.PhasedOut {
			return true
		}
	}
	return false
}

// castCantBeCountered is the view's answer for cast cp: the card's own, or
// that of the other face it casts.
func (st *state) castCantBeCountered(cp castParams) bool {
	c := st.castSource(cp.InstanceID)
	if c == nil {
		return false
	}
	if cp.Face > 0 && cp.Face != c.ActiveFace && cp.Face < len(c.Faces) {
		return c.Faces[cp.Face].CantBeCountered
	}
	return c.CantBeCountered
}

// castCounteredByMV reports whether cast cp of card is countered for its
// mana value.
func (p *Policy) castCounteredByMV(st *state, card *protocol.CardView, cp castParams) bool {
	return p.cfg.ReadsManaValueCounters && card != nil && st.manaValueCountered(spellManaValue(card, cp)) && !st.castCantBeCountered(cp)
}

// chaliceLockout is how many of the bot's own known cards the permanent
// cast m makes would counter: nonland cards in hand and in the command zone
// whose mana value is its X, the cast card aside. A card with {X} in its
// cost can be cast for another X, and one another Chalice already counters
// loses nothing more.
func (p *Policy) chaliceLockout(st *state, m legal.Move) int {
	if !p.cfg.ReadsManaValueCounters || st.seat == nil {
		return 0
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if _, ok := countedManaValue(card); !ok || !entersWithXCharge(card) {
		return 0
	}
	n := 0
	for _, zone := range [][]protocol.CardView{st.seat.Hand.Cards, st.seat.Command.Cards} {
		for i := range zone {
			c := frontHalfOf(&zone[i])
			if c.InstanceID == cp.InstanceID || c.ManaCost == "" || isLand(c) || c.CantBeCountered || strings.Contains(c.ManaCost, "{X}") {
				continue
			}
			if mv := manaValue(c.ManaCost, 0); mv == cp.XValue && !st.manaValueCountered(mv) {
				n++
			}
		}
	}
	return n
}

// entersWithXCharge reports whether c enters with X charge counters on it.
func entersWithXCharge(c *protocol.CardView) bool {
	if c.Purpose == nil || c.Purpose.EntryCounters == nil {
		return false
	}
	for _, e := range *c.Purpose.EntryCounters {
		if e.Kind == "charge" && e.AmountIsX {
			return true
		}
	}
	return false
}

// chargeChaliceLockout takes the bot's own cards that cast m would shut off
// from its price.
func (p *Policy) chargeChaliceLockout(st *state, m legal.Move, v float64, reason string) (float64, string) {
	n := p.chaliceLockout(st, m)
	if n == 0 {
		return v, reason
	}
	return v - st.w.Hand*float64(n), reason + " (it counters my own cards)"
}
