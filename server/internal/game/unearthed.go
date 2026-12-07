package game

import "github.com/google/uuid"

// unearthed.go — S9-14 (#6479): the "it was unearthed" fact (Card.Unearthed).

// MarkUnearthedForEffect marks a card in a graveyard as about to be returned
// by unearth (CR 702.84a), so the permanent it becomes was unearthed. Called
// by the unearth ability just before the return; a card not in a graveyard is
// left alone.
//
// Caller must hold g.mu in write mode.
func (g *Game) MarkUnearthedForEffect(cardID uuid.UUID) {
	z := g.FindCardZoneForEffect(cardID)
	if z == nil || z.Kind != ZoneGraveyard {
		return
	}
	for i := range z.Cards {
		if z.Cards[i].InstanceID == cardID {
			z.Cards[i].Unearthed = true
			return
		}
	}
}

// WasUnearthedForEffect reports whether the card is marked unearthed where
// it is now: an unearthed permanent, or the card that permanent became in
// exile.
//
// Caller must hold g.mu.
func (g *Game) WasUnearthedForEffect(cardID uuid.UUID) bool {
	c, ok := g.LookupCardForEffect(cardID)
	return ok && c.Unearthed
}
