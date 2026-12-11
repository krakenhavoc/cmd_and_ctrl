package game

import "github.com/google/uuid"

// planar_counters.go — counters on a face-up plane (ADR 0216 slice 4,
// #4870). Aplan Mortarium's "At the beginning of your upkeep, put an
// exposure counter on Aplan Mortarium. Then you lose life equal to the
// number of exposure counters on it." puts counters on a card in the
// command zone (CR 901.4). The planar containers are outside the card
// index (ADR 0216 §3), so AddCounterForEffect, which finds a card by
// its zone, never reaches one; this is the door for the one plane that
// counts on itself.
//
// The counters are plain Card.Counters on the face-up card, carried by
// the snapshot with the planar zones like any card field. A plane
// turned face down by a planeswalk is a new object (CR 901.7a), so
// planeswalkAwayFromLocked clears them. No counter event is emitted:
// every "counters are put on" reader of the catalog watches a permanent
// or a player, and a plane is neither (CR 311.2).

// PutCountersOnFaceUpPlanarCardForEffect puts `n` counters of `kind` on
// the face-up planar card `id` and reports how many of that kind it has
// now. ok is false, and nothing is put, when no face-up planar card has
// that ID (it was planeswalked away from: a new object, CR 901.7a) and
// no permanent has it either (a plane's row lent to a permanent).
//
// Caller must hold g.mu (write).
func (g *Game) PutCountersOnFaceUpPlanarCardForEffect(id uuid.UUID, kind string, n int) (int, bool) {
	if kind == "" {
		return 0, false
	}
	var cards []Card
	if up := g.planarFaceUpLocked(); up != nil {
		cards = up.Cards
	}
	for i := range cards {
		c := &cards[i]
		if c.InstanceID != id {
			continue
		}
		if n > 0 {
			if c.Counters == nil {
				c.Counters = map[string]int{}
			}
			c.Counters[kind] += n
		}
		return c.Counters[kind], true
	}
	// S82 GAP12 (#6479): the same row lent to a permanent (Polis the
	// Planeshifter has all abilities of a plane, game.TextBoxPartDef)
	// has the permanent as its source, so "put a counter on <this>"
	// puts it on the permanent, through the ordinary placement
	// (replacements apply, CR 122.6), and the count read back is the
	// permanent's.
	if c := findBattlefieldCard(g, id); c != nil {
		if n > 0 {
			if _, err := g.AddCounterByMustSettleNowForEffect(c.Controller, id, kind, n); err != nil {
				return 0, false
			}
		}
		if c := findBattlefieldCard(g, id); c != nil {
			return c.Counters[kind], true
		}
	}
	return 0, false
}

// CountersOnPlanarSourceForEffect is how many counters of `kind` the
// source `id` of a plane's ability has: the face-up planar card, or the
// permanent the same row is lent to (S82 GAP12, Polis the Planeshifter).
// Zero when neither has that ID.
//
// Caller must hold g.mu.
func (g *Game) CountersOnPlanarSourceForEffect(id uuid.UUID, kind string) int {
	if up := g.planarFaceUpLocked(); up != nil {
		for i := range up.Cards {
			if up.Cards[i].InstanceID == id {
				return up.Cards[i].Counters[kind]
			}
		}
	}
	if c := findBattlefieldCard(g, id); c != nil {
		return c.Counters[kind]
	}
	return 0
}

// planarCardLocked finds a planar card by instance ID among the face-up
// cards and the planar deck, nil if it is in neither. The planar zones
// are outside the card index, so LookupCardForEffect never reaches one.
//
// Caller must hold g.mu.
func (g *Game) planarCardLocked(id uuid.UUID) *Card {
	if g.Planechase == nil || id == uuid.Nil {
		return nil
	}
	for _, z := range []*Zone{g.PlanarFaceUp, g.PlanarDeck} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if z.Cards[i].InstanceID == id {
				return &z.Cards[i]
			}
		}
	}
	return nil
}
