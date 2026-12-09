package game

import (
	"github.com/google/uuid"
)

// two_card_spell.go — S82 S11-15 (#6479), owner answer Q30 (a): B.F.M.
// (Big Furry Monster), one creature printed across two cards.
//
//	"You must cast both B.F.M. cards to put B.F.M. onto the battlefield.
//	 If one B.F.M. card leaves the battlefield, sacrifice the other."
//
// No rule in the pinned Comprehensive Rules covers it. The owner adopted
// this reading (docs/rulings/un-readings.md, Q30): B.F.M. is one permanent
// made of two cards. You cast the two cards together as one spell, both
// from your hand, paying both mana costs; it is one 99/99 object
// represented by both cards; and when it leaves, both cards go to the
// same zone, so the sacrifice never finds a lone half.
//
// The shape is S8-18's combined object (combined.go), built as the spell
// is cast rather than by a later effect:
//
//   - Each half names the other (CardDef.CastsTogetherWith, by oracle ID)
//     and the type line the two print together (CastsTogetherTypeLine).
//   - The half with the mana cost is the one cast; the other has none, and
//     a card with no mana cost cannot be cast (CR 118.6), so it is only
//     ever cast inside its partner. The card's own cast condition (the
//     effects package's) refuses the cast unless both halves are in the
//     caster's hand.
//   - The cast is the ordinary one, priced by the cast card's mana cost
//     (the other half adds none). Once the card is on the stack (CR
//     601.2a), the other half leaves the hand and is combined into it
//     (castTogetherLocked): one creature spell with both cards'
//     characteristics, under the one name and the printed type line.
//     Countered, it separates (each card to its owner's graveyard, as a
//     combined spell does); it resolves into one combined permanent,
//     which separates into both cards when it leaves.
//   - A half can enter the battlefield only as the combined object: an
//     entry of a lone half is refused (entryRefusalLocked), the "you must
//     cast both" half of the text.
//
// Everything is data on the catalog definition, read by catalog key. No
// route from Game to a func.

// CatalogCastsTogetherWith returns the oracle ID of the card the card
// with this catalog key is cast together with, and the type line the two
// print together; "" for every other card. Populated from
// effects.Spec.CastsTogetherWith. A nil hook names none.
var CatalogCastsTogetherWith func(key string) (partner, typeLine string)

// castsTogetherOf is CatalogCastsTogetherWith for a card.
func castsTogetherOf(c *Card) (partner, typeLine string) {
	if CatalogCastsTogetherWith == nil || c == nil {
		return "", ""
	}
	key := BaseCatalogKey(catalogKeyOf(c))
	if key == "" {
		return "", ""
	}
	return CatalogCastsTogetherWith(key)
}

// CastsTogetherPartnerInHandForEffect returns a card in `player`'s hand
// that `card` is cast together with, other than `card` itself, or
// uuid.Nil when there is none (or `card` is cast alone).
//
// Caller must hold g.mu.
func (g *Game) CastsTogetherPartnerInHandForEffect(player uuid.UUID, card Card) uuid.UUID {
	partner, _ := castsTogetherOf(&card)
	if partner == "" {
		return uuid.Nil
	}
	p := g.playerByIDLocked(player)
	if p == nil || p.Hand == nil {
		return uuid.Nil
	}
	for i := len(p.Hand.Cards) - 1; i >= 0; i-- {
		c := &p.Hand.Cards[i]
		if c.InstanceID != card.InstanceID && c.OracleID == partner {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

// castTogetherLocked combines the other half, from the caster's hand,
// into the spell `spellID` just put on the stack. Nothing happens for a
// spell cast alone, or when no other half is in the hand (a cast the cast
// condition did not gate, such as a sandbox one: that half can then never
// enter the battlefield alone). Called by the cast once the card is on
// the stack (CR 601.2a).
//
// Caller must hold g.mu.
func (g *Game) castTogetherLocked(playerID, spellID uuid.UUID) {
	spell, ok := g.stackCardLocked(spellID)
	if !ok {
		return
	}
	_, typeLine := castsTogetherOf(spell)
	partner := g.CastsTogetherPartnerInHandForEffect(playerID, *spell)
	p := g.playerByIDLocked(playerID)
	if partner == uuid.Nil || p == nil {
		return
	}
	name := spell.Name
	if !g.combineIntoStackCardLocked(spellID, p.Hand, partner) {
		return
	}
	spell, ok = g.stackCardLocked(spellID)
	if !ok {
		return
	}
	// One object with one name and the type line the cards print
	// together, not each card's name joined.
	spell.Name = name
	if typeLine != "" {
		spell.TypeLine = typeLine
	}
	for i := range spell.MergedFrom {
		if spell.MergedFrom[i].InstanceID == spellID {
			spell.MergedFrom[i].Name = name
			if typeLine != "" {
				spell.MergedFrom[i].TypeLine = typeLine
			}
		}
	}
	g.layerVersion.Add(1)
}

// castsTogetherEntryRefusal refuses the entry of a half that is not the
// combined object: "You must cast both ... to put it onto the
// battlefield."
func castsTogetherEntryRefusal(q EntryQuery) (entryRefusal, bool) {
	if partner, _ := castsTogetherOf(&q.Card); partner == "" || q.Card.Combined || q.WouldBe().Combined {
		return entryRefusal{}, false
	}
	return entryRefusal{reason: "You must cast both cards to put it onto the battlefield — " + q.Card.Name, source: q.Card.InstanceID}, true
}

// castsTogetherEntryLocked reports whether the card entering is a half
// cast together with another (B.F.M.), so the entry gate asks about it
// even when nothing on the battlefield declares a restriction.
//
// Caller must hold g.mu.
func (g *Game) castsTogetherEntryLocked(id uuid.UUID) bool {
	if CatalogCastsTogetherWith == nil {
		return false
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return false
	}
	partner, _ := castsTogetherOf(&c)
	return partner != ""
}
