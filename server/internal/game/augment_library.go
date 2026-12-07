package game

import "github.com/google/uuid"

// augment_library.go — "search your library ... for a card with augment and
// combine it with that host" (Dr. Julius Jumblemorph, S82 GAP9 batch h004,
// #6479): S8-24's combine from a graveyard, from a library. The combine
// itself is combineAugmentFromZoneLocked's, unchanged: the card leaves the
// library as a new object and becomes part of the host, and neither card
// enters the battlefield. Data only: no field of Game, no snapshot change.

// CombineAugmentFromLibraryForEffect combines the augment card `augmentID`,
// in its owner's library, with the host `hostID` on the battlefield, for
// `actor`. False, and nothing changes, when the card is in no library, is not
// an augment card, or the host is gone or no longer a host.
//
// Caller must hold g.mu, inside a resolution.
func (g *Game) CombineAugmentFromLibraryForEffect(actor, augmentID, hostID uuid.UUID) bool {
	if !IsHostPtr(findBattlefieldCard(g, hostID)) {
		return false
	}
	for _, p := range g.Seats {
		if p != nil && p.Library != nil && p.Library.Contains(augmentID) {
			return g.combineAugmentFromZoneLocked(actor, augmentID, hostID, p.Library)
		}
	}
	return false
}
