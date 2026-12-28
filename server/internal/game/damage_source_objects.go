package game

import (
	"strings"

	"github.com/google/uuid"
)

// damage_source_objects.go — #9707: the sources of damage a player may
// choose (CR 609.7a) that the card index can't find.
//
//   - "A face-up object in the command zone" that is not a commander: an
//     emblem, a vanguard, a conspiracy, a scheme or a rank
//     (Player.Emblems), and a face-up planar card. A hidden agenda is face
//     down and is not one.
//   - "Any object referred to by an object on the stack … (even if that
//     object is no longer in the zone it used to be in)": a token that has
//     ceased to exist (CR 704.5d). Its last-known record is all there is.
//
// The index leaves them out so that nothing can move, cast or target them.
// Choosing a source does none of that.

// faceUpCommandObjectLocked is the face-up command-zone object `id` outside
// the card index, or nil. The pointer is valid under the caller's lock.
//
// Caller must hold g.mu.
func (g *Game) faceUpCommandObjectLocked(id uuid.UUID) *Card {
	if id == uuid.Nil {
		return nil
	}
	var found *Card
	g.forEachCommandSourceLocked(func(c *Card) bool {
		if c.InstanceID == id && !c.FaceDown {
			found = c
		}
		return found == nil
	})
	return found
}

// vanishedPermanentLocked is the last-known record of a permanent that is
// in no zone any more: a token that has ceased to exist, or a permanent
// that is phased out.
//
// Caller must hold g.mu.
func (g *Game) vanishedPermanentLocked(id uuid.UUID) (PermanentInfo, bool) {
	if g.findCardZoneLocked(id) != nil {
		return PermanentInfo{}, false
	}
	return g.departedDamageSourceLocked(id, nil)
}

// DamageSourceObjectLocked is how a choose_source candidate outside the
// card index looks to the table: a copy to show and to name, never to act
// on. Every seat knows it, because each was public. A permanent that was
// face down as it last existed is not named (CR 708.2). False for a card
// the index finds, and for an ID that is neither.
//
// Caller must hold g.mu (read or write).
func (g *Game) DamageSourceObjectLocked(id uuid.UUID) (Card, bool) {
	var out Card
	if c := g.faceUpCommandObjectLocked(id); c != nil {
		out = *c
		if out.IsEmblem() {
			if label, ok := g.emblemLabelLocked(id); ok {
				out.Name = label
			}
		}
	} else if rec, ok := g.vanishedPermanentLocked(id); ok {
		out = vanishedPermanentCard(id, rec)
	} else {
		return Card{}, false
	}
	// A fresh set: the copy shares its map with the real object.
	out.KnownBy = nil
	for _, p := range g.Seats {
		if p != nil {
			out.AddKnower(p.ID)
		}
	}
	return out, true
}

// vanishedPermanentCard is a last-known record as a card to look at. The
// record has no owner, so its controller stands in.
func vanishedPermanentCard(id uuid.UUID, rec PermanentInfo) Card {
	ch := rec.Characteristic
	c := Card{InstanceID: id, Owner: rec.Controller, Controller: rec.Controller, ObjectEpoch: rec.Epoch}
	if rec.Copiable != nil && ch.Name != "" {
		c.setPrintedValues(rec.Copiable.Clone())
	}
	c.Name = ch.Name
	if c.Name == "" {
		c.Name = "A face-down permanent"
	}
	if c.TypeLine == "" {
		c.TypeLine = strings.Join(append(copyStrings(ch.Supertypes), ch.Types...), " ")
		if len(ch.Subtypes) > 0 {
			c.TypeLine += " — " + strings.Join(ch.Subtypes, " ")
		}
	}
	c.Colors = copyStrings(ch.Colors)
	c.Power, c.Toughness = rec.Power, rec.Toughness
	return c
}
