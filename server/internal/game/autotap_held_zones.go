package game

import "github.com/google/uuid"

// autotap_held_zones.go — tap47 (#8165): the held cards a player can cast
// from outside the hand.
//
// heldCardsFor judged the hand and the command zone alone, so a card the
// player could still cast from their graveyard (flashback, escape, a
// Gravecrawler's own permission) or from exile under a permission (a
// foretold card, a creature on an adventure, an impulse draw) was never
// asked about. With a Mountain and three Islands, a {1} was paid with the
// Mountain whenever it came first in the board's order, and Faithless
// Looting's flashback {2}{R} in the graveyard was left uncastable; listed
// last, the Mountain was kept. A player paying by hand keeps it either way.
//
// Each such card is weighed at what casting it out of that zone would cost
// now: the cheapest mana price among the offers the engine would accept
// from there (CastOffersForLocked, the list the legal-move enumerator and
// the view read), priced as the cast prices it (priceCastLocked). ORDERING
// ONLY, under ADR 0136's held-cards rules, as for a card in hand: nothing
// more is spent to keep one castable.

// heldOffHandZones is the payer's cards outside the hand and the command
// zone that the held judge weighs: their own graveyard always (a card's
// own text opens it), and exile only while some permission is live (every
// exile cast rides one, cast_zones.go).
//
// Caller must hold g.mu.
func (g *Game) heldOffHandZones(p *Player) []*Zone {
	out := []*Zone{p.Graveyard}
	if g.Exile != nil && g.AnyCastPermissionsForEffect() {
		out = append(out, g.Exile)
	}
	return out
}

// heldOffHandOpenLocked reports whether `controller` may cast `c` out of
// `zone` (their graveyard or exile) at all: a live permission, or the
// card's own declaration for a card in its owner's graveyard. The same
// two questions castMovesFromZone asks.
//
// Caller must hold g.mu.
func (g *Game) heldOffHandOpenLocked(controller uuid.UUID, c *Card, zone ZoneKind) bool {
	if g.AnyCastPermissionsForEffect() && g.CastPermissionForLocked(controller, *c, zone) != nil {
		return true
	}
	return zone == ZoneGraveyard && c.Owner == controller && g.CardCastableFromAnyFaceLocked(*c, zone)
}

// heldOffHandCostLocked is heldCostLocked for a card in `controller`'s
// graveyard or in exile: the cheapest mana price among the casts the
// engine offers out of that zone, X as zero. ok is false when no offer
// prices, so the printed cost (Faithless Looting's {R}, which is payable
// only from the hand) never stands in.
//
// Caller must hold g.mu.
func (g *Game) heldOffHandCostLocked(controller uuid.UUID, c *Card, zone ZoneKind) (ParsedCost, bool) {
	var perm *CastPermission
	if g.AnyCastPermissionsForEffect() {
		perm = g.CastPermissionForLocked(controller, *c, zone)
	}
	var best ParsedCost
	found := false
	for _, offer := range g.CastOffersForLocked(controller, *c, zone, perm) {
		params := CastSpellParams{FromZone: string(zone)}
		if offer != nil {
			params.AlternativeCost = offer.Key
		}
		price, err := g.priceCastLocked(controller, *c, params)
		if err != nil {
			continue
		}
		if !found || price.Total.ManaValue() < best.ManaValue() {
			best, found = price.Total, true
		}
	}
	return best, found
}
