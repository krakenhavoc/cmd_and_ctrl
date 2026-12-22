package game

import "slices"

// CardCastsFromGraveyard reports whether the card's own text lets its owner
// cast it from the graveyard: an unconditional ZoneGraveyard declaration,
// or a flashback cost (#7147). A zone it opens only while a condition holds
// does not count.
func CardCastsFromGraveyard(c Card) bool {
	if c.FaceDown {
		return false
	}
	if CatalogCastableZones != nil && slices.Contains(CatalogCastableZones(CatalogKey(c)), ZoneGraveyard) {
		return true
	}
	return HasFlashback(c)
}
