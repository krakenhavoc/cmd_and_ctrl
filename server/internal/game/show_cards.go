package game

import "github.com/google/uuid"

// show_cards.go — "target opponent chooses two of those cards" over cards
// found in a library and not revealed (The Karst, Enchanted; S9-13,
// #6479). The chooser has to see the cards it chooses among, and nobody
// else does: CR 701.20b's look, granted to one other player.

// ShowCardsToPlayerForEffect makes `viewer` a knower of each of `ids`
// wherever it is now (a library, a hand), and returns the ones it found.
// No event names them: only the viewer learns the cards, as with
// LookAtHandCardsForEffect. A card a later shuffle or zone change
// un-knows is forgotten as usual.
//
// Caller must hold g.mu (write).
func (g *Game) ShowCardsToPlayerForEffect(viewer uuid.UUID, ids []uuid.UUID) []uuid.UUID {
	if viewer == uuid.Nil {
		return nil
	}
	var out []uuid.UUID
	for _, id := range ids {
		z := g.findCardZoneLocked(id)
		if z == nil {
			continue
		}
		for i := range z.Cards {
			if z.Cards[i].InstanceID == id {
				z.Cards[i].AddKnower(viewer)
				out = append(out, id)
				break
			}
		}
	}
	return out
}
