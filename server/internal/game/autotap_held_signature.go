package game

import "github.com/google/uuid"

// autotap_held_signature.go — tap67 (#8600): an Oathbreaker table's
// signature spell, as the held-card judge weighs it.
//
// heldCardsFor weighs every card in the command zone. A signature spell
// there can be cast only while its caster controls their own Oathbreaker
// on the battlefield (signatureSpellRefusalLocked, ADR 0249), so with the
// Oathbreaker in the command zone the judge kept a source for a spell the
// cast gate refuses, tied it with a card in hand that can be cast, and
// left board order to decide. The one exception is paying for the
// Oathbreaker itself: once it resolves the signature spell can be cast
// this turn, so its colours are still worth keeping.
//
// tap72 (#8663): with partner Oathbreakers (#8561) each signature spell
// needs its own Oathbreaker, so the judge reads the spell's pairing
// (signatureSpellOathbreakerLocked), as the cast gate does: with one
// partner out it leaves out the other's spell, and casting one partner
// keeps only that partner's spell.
//
// ORDERING ONLY (#1212): the same cost from the same candidates.

// heldSignatureShutLocked reports whether `c` is a signature spell the
// held judge should leave out of a payment by `controller` for `paid`:
// they control no Oathbreaker of their own that unlocks it (its own, for
// a partner deck's spell), and `paid` is not one.
//
// Caller must hold g.mu.
func (g *Game) heldSignatureShutLocked(controller, paid uuid.UUID, c *Card) bool {
	if !c.SignatureSpell() {
		return false
	}
	want := g.signatureSpellOathbreakerLocked(c)
	if g.controlsOathbreakerLocked(controller, want) {
		return false
	}
	return !g.paysForOwnOathbreakerLocked(controller, paid, want)
}

// paysForOwnOathbreakerLocked reports whether `paid` is `controller`'s own
// Oathbreaker: a commander card of theirs, not their signature spell, in
// their command zone or hand (the zones a cast of it pays from). When
// `want` is set it must be that Oathbreaker (a partner deck's spell's).
//
// Caller must hold g.mu.
func (g *Game) paysForOwnOathbreakerLocked(controller, paid, want uuid.UUID) bool {
	p := g.playerByIDLocked(controller)
	if p == nil || paid == uuid.Nil || (want != uuid.Nil && paid != want) {
		return false
	}
	for _, z := range []*Zone{p.Command, p.Hand} {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			if c.InstanceID == paid {
				return c.IsCommander && !c.SignatureSpell() && !c.IsToken() && c.CommanderPlayer() == controller
			}
		}
	}
	return false
}
