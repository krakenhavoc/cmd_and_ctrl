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

// OwnershipExchangeLeg is one of the two cards an ownership exchange names
// (ADR 0229 and its 2026-11-30 amendment): where it must be for the exchange
// to start, and the zone it is then put into, which is always its OWNER's
// zone of that kind (CR 400.3), so after the exchange the other player's.
type OwnershipExchangeLeg struct {
	// Card is the card's instance ID.
	Card uuid.UUID
	// From is the zone the card must be in for anything to happen. The
	// zero value is "anywhere a card can be found", which is only ever
	// allowed on the second leg.
	From ZoneKind
	// To is the zone the card is put into: ZoneGraveyard or ZoneHand.
	To ZoneKind
}

// ExchangeOwnershipAndPutForEffect exchanges ownership of two cards and puts
// each into its new owner's zone, the shape every ante card that changes an
// owner prints (CR 407.3): Timmerian Fiends' "exchange ownership of that
// artifact and Timmerian Fiends. Put the artifact card into your graveyard and
// Timmerian Fiends from anywhere into that player's graveyard", and Tempest
// Efreet's "exchange ownership of the revealed card and Tempest Efreet. Put the
// revealed card into your hand and Tempest Efreet from anywhere into that
// player's graveyard".
//
// Nothing happens unless the first card is in its From zone. The exchange
// (CR 701.12a) then happens only when the second card is in the game too
// (anywhere a card can be found, or its From zone when it names one); two
// cards with one owner exchange nothing. Then the first card is put into its
// owner's To zone, and, only if the exchange happened, the second card into
// its owner's To zone. A card already in that zone stays where it is (a
// revealed card whose exchange did not happen is already in its owner's hand).
// It reports whether the exchange happened.
//
// Caller must hold g.mu (write).
func (g *Game) ExchangeOwnershipAndPutForEffect(actor uuid.UUID, first, second OwnershipExchangeLeg) (bool, error) {
	a, aZone := g.findCardAndZoneLocked(first.Card)
	if a == nil || first.From == "" || aZone != first.From {
		return false, nil
	}
	b, bZone := g.findCardAndZoneLocked(second.Card)
	exchanged := false
	if b != nil && bZone != "" && (second.From == "" || bZone == second.From) {
		if a.Owner != b.Owner {
			a.Owner, b.Owner = b.Owner, a.Owner
			g.layerVersion.Add(1)
		}
		exchanged = true
	}
	if err := g.putIntoOwnersZoneLocked(actor, first.Card, first.To); err != nil {
		return exchanged, err
	}
	if !exchanged {
		return false, nil
	}
	return true, g.putIntoOwnersZoneLocked(actor, second.Card, second.To)
}

// putIntoOwnersZoneLocked puts a card into its owner's zone of kind `to`,
// unless it is already there or has left the game.
//
// Caller must hold g.mu (write).
func (g *Game) putIntoOwnersZoneLocked(actor, card uuid.UUID, to ZoneKind) error {
	c, kind := g.findCardAndZoneLocked(card)
	if c == nil {
		return nil
	}
	if kind == to {
		if z := g.findCardZoneLocked(card); z != nil && z.Owner == c.Owner {
			return nil
		}
	}
	_, err := g.routeCardToZoneLocked(zoneRoute{CardID: card, Dst: to, Actor: actor})
	return err
}

// ExchangeOwnershipAndPutIntoGraveyardsForEffect is Timmerian Fiends'
// "exchange ownership of that artifact and Timmerian Fiends. Put the artifact
// card into your graveyard and Timmerian Fiends from anywhere into that
// player's graveyard": ExchangeOwnershipAndPutForEffect with the artifact on
// the battlefield and both cards bound for graveyards. An artifact no longer
// on the battlefield is not moved, and neither is anything else.
//
// Caller must hold g.mu (write).
func (g *Game) ExchangeOwnershipAndPutIntoGraveyardsForEffect(actor, artifact, other uuid.UUID) (bool, error) {
	return g.ExchangeOwnershipAndPutForEffect(actor,
		OwnershipExchangeLeg{Card: artifact, From: ZoneBattlefield, To: ZoneGraveyard},
		OwnershipExchangeLeg{Card: other, To: ZoneGraveyard})
}
