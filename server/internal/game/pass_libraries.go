package game

import "github.com/google/uuid"

// pass_libraries.go — "each player passes their library to the player to their
// left" (Wheel of Not Ideal, Unknown Event, gap7 f181, #6479).
//
// Every library's cards move, in order, to the library of the player `to` names
// for that library's holder; all the moves are simultaneous, so a library is
// never passed on twice. A card keeps its owner (CR 108.3) and its place in the
// order, and nobody knows a library's cards (CR 401.2), so none is revealed. A
// player who has left the game neither passes nor receives a library: `to`
// should name living players only.

// PassLibrariesForEffect moves each library listed in `to` (holder → receiver)
// to its receiver at once. It reports whether any library moved.
//
// Caller must hold g.mu in write mode (resolution frame).
func (g *Game) PassLibrariesForEffect(to map[uuid.UUID]uuid.UUID) bool {
	moved := map[uuid.UUID][]Card{}
	for from, dst := range to {
		pf, pd := g.playerByIDLocked(from), g.playerByIDLocked(dst)
		if pf == nil || pd == nil || pf.Library == nil || pd.Library == nil || from == dst {
			continue
		}
		moved[dst] = pf.Library.Cards
	}
	if len(moved) == 0 {
		return false
	}
	// Empty every passing library first, then fill each receiver, so a library that
	// is both passed and received ends up holding only what it was given.
	for from, dst := range to {
		if _, ok := moved[dst]; !ok {
			continue
		}
		if pf := g.playerByIDLocked(from); pf != nil && pf.Library != nil && from != dst {
			pf.Library.Cards = nil
		}
	}
	for dst, cards := range moved {
		g.playerByIDLocked(dst).Library.Cards = cards
	}
	for _, p := range g.Seats {
		if p != nil && p.Library != nil {
			for i := range p.Library.Cards {
				p.Library.Cards[i].KnownBy = nil
			}
		}
	}
	g.layerVersion.Add(1)
	return true
}
