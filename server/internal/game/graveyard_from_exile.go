package game

import "github.com/google/uuid"

// graveyard_from_exile.go — "put that card into its owner's graveyard" for a
// card an effect names wherever it is (Cola Bottling Plant's "each player puts
// each bottled card they own into their graveyard", S82 GAP7 batch f194,
// #6479): the ordinary zone move, so a replacement effect or a commander's
// choice is asked as for any other move to a graveyard.

// PutCardIntoGraveyardForEffect moves `cardID` from wherever it is into its
// owner's graveyard. The FIRE-AND-FORGET form: nil means no error, never "it is
// in the graveyard". Caller must hold g.mu in write mode (resolution frame).
func (g *Game) PutCardIntoGraveyardForEffect(cardID uuid.UUID) error {
	_, err := g.routeCardToZoneLocked(zoneRoute{CardID: cardID, Dst: ZoneGraveyard})
	return err
}
