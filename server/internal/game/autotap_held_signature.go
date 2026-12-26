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
// ORDERING ONLY (#1212): the same cost from the same candidates.

// heldSignatureShutLocked reports whether `c` is a signature spell the
// held judge should leave out of a payment by `controller` for `paid`:
// they control no Oathbreaker of their own, and `paid` is not one.
//
// Caller must hold g.mu.
func (g *Game) heldSignatureShutLocked(controller, paid uuid.UUID, c *Card) bool {
	if !c.SignatureSpell() || g.controlsOwnOathbreakerLocked(controller) {
		return false
	}
	return !g.paysForOwnOathbreakerLocked(controller, paid)
}

// paysForOwnOathbreakerLocked reports whether `paid` is `controller`'s own
// Oathbreaker: a commander card of theirs, not their signature spell, in
// their command zone or hand (the zones a cast of it pays from).
//
// Caller must hold g.mu.
func (g *Game) paysForOwnOathbreakerLocked(controller, paid uuid.UUID) bool {
	p := g.playerByIDLocked(controller)
	if p == nil || paid == uuid.Nil {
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
