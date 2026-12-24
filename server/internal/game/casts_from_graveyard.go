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

// CardGraveyardUses counts what the card's own text does while it sits in
// a graveyard, beside a cast from there (#7566): each activated ability
// that functions from a graveyard (unearth, embalm, eternalize, scavenge,
// Skeleton Crew's return), each triggered ability that does (Bloodghast's
// landfall return), and dredge. A search that puts a card into its
// owner's graveyard (Entomb) reads it, so the searcher can tell a card
// that works from there from one that only sits there.
func CardGraveyardUses(c Card) int {
	if c.FaceDown {
		return 0
	}
	n := 0
	for _, a := range activatedAbilitiesOf(&c) {
		if AbilityFunctionsFromZone(a, ZoneGraveyard) {
			n++
		}
	}
	for _, t := range triggersOf(&c) {
		if slices.Contains(t.Zones, ZoneGraveyard) {
			n++
		}
	}
	if DredgeOf(&c) > 0 {
		n++
	}
	return n
}
