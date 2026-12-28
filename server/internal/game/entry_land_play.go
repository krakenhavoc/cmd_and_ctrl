package game

import "github.com/google/uuid"

// entry_land_play.go — S82 gap batch d133 (#5465): "if it was played from your
// hand" asked inside a CR 614 entry window.

// EntryLandPlayedFromHandForEffect reports whether the permanent an entry event
// is bringing in is a land being PLAYED from its player's hand (CR 305.1,
// 305.2): the land drop, not a land an effect puts onto the battlefield from a hand (that land
// was not played). Fetching Garden's "enters tapped if it was played from your
// hand" reads it.
//
// Caller must hold g.mu (read or write).
func (g *Game) EntryLandPlayedFromHandForEffect(ev *ReplacementEvent) bool {
	if ev == nil || !ev.landPlay {
		return false
	}
	owner := uuid.Nil
	if c := g.findCardByIDLocked(ev.CardID); c != nil {
		owner = c.Owner
	}
	return FromOwnHand(ev.landPlayer, owner, ev.OldZone)
}
