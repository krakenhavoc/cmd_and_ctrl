package game

import "github.com/google/uuid"

// ownership_exchange.go — exchanging ownership of two cards (Timmerian
// Fiends; S82 seam, #5458; ADR 0229).
//
//	108.3  … Legal ownership of a card in the game is irrelevant to the game
//	       rules except for the rules for ante. (See rule 407.)
//	407.3  A few cards have the text "Remove this card from your deck before
//	       playing if you're not playing for ante." These are the only cards
//	       that can add or remove cards from the ante zone or change a card's
//	       owner.
//	701.12a A spell or ability may instruct players to exchange something …
//	       When such a spell or ability resolves, if the entire exchange
//	       can't be completed, no part of the exchange occurs.
//	400.3  If an object would go to any library, graveyard, or hand other
//	       than its owner's, it goes to its owner's corresponding zone.
//
// Card.Owner was fixed from the deal on; an ante card is the one thing that
// changes it, permanently ("This change in ownership is permanent"). The
// owner's decision (2026-11-30): Timmerian Fiends is built with its "may
// ante" always declined, as every ante instruction is on C2 (#5724), so the
// exchange always happens. Ownership is plain Card data, so a snapshot, an
// undo and a clone carry the new owner as they carried the old one.

// ExchangeOwnershipAndPutIntoGraveyardsForEffect is Timmerian Fiends'
// "exchange ownership of that artifact and Timmerian Fiends. Put the artifact
// card into your graveyard and Timmerian Fiends from anywhere into that
// player's graveyard."
//
// The exchange (CR 701.12a) happens only when both cards are in the game:
// the artifact on the battlefield and the other card anywhere a card can be
// found. Each then has the other's owner (two cards with one owner exchange
// nothing). Then the artifact goes from the battlefield to its owner's
// graveyard, and the other card from wherever it is to its owner's
// graveyard (CR 400.3: a card goes only to its owner's graveyard, which after
// the exchange is the graveyard the card names). An artifact no longer on the
// battlefield is not moved, and neither is anything else. It reports whether
// the exchange happened.
//
// Caller must hold g.mu (write).
func (g *Game) ExchangeOwnershipAndPutIntoGraveyardsForEffect(actor, artifact, other uuid.UUID) (bool, error) {
	a := findBattlefieldCard(g, artifact)
	if a == nil {
		return false, nil
	}
	b, bZone := g.findCardAndZoneLocked(other)
	exchanged := false
	if b != nil && bZone != "" {
		if a.Owner != b.Owner {
			a.Owner, b.Owner = b.Owner, a.Owner
			g.layerVersion.Add(1)
		}
		exchanged = true
	}
	if _, err := g.routeCardToZoneLocked(zoneRoute{CardID: artifact, Dst: ZoneGraveyard, Actor: actor}); err != nil {
		return exchanged, err
	}
	if !exchanged {
		return false, nil
	}
	c, kind := g.findCardAndZoneLocked(other)
	if c == nil {
		return true, nil
	}
	if kind == ZoneGraveyard {
		if z := g.findCardZoneLocked(other); z != nil && z.Owner == c.Owner {
			return true, nil
		}
	}
	_, err := g.routeCardToZoneLocked(zoneRoute{CardID: other, Dst: ZoneGraveyard, Actor: actor})
	return true, err
}
