package game

import "github.com/google/uuid"

// PutFromLibraryIntoGraveyardForEffect puts one card from `owner`'s library
// into `owner`'s graveyard as a plain zone change (CR 400.3): "put it into
// your graveyard" (Candles of Leng). It is not a mill (CR 701.17a), so a
// mill replacement or "whenever you mill" trigger does not see it. The move
// goes through the shared exit path, so a commander's CR 903.9 prompt and
// every zone-change replacement still apply.
//
// Caller must hold g.mu.
func (g *Game) PutFromLibraryIntoGraveyardForEffect(owner, cardID uuid.UUID) error {
	return g.moveCardByRefLocked(
		ZoneRef{Kind: ZoneLibrary, Owner: owner},
		ZoneRef{Kind: ZoneGraveyard, Owner: owner},
		cardID, false, false)
}
