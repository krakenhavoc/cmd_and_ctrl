package game

import "github.com/google/uuid"

// planar_ascend.go is ascend printed on a plane (The Golden City of
// Orazca, S82 gap7 f004, #6479):
//
//	"Ascend (If you control ten or more permanents, you get the city's
//	 blessing for the rest of the game.)"
//
// CR 702.131b gives ascend on a permanent its "any time" static reading.
// A face-up plane's abilities function from the command zone (CR 901.7)
// and "you" on it is the planar controller (CR 901.6), so the plane's
// ascend is the same static, read for its controller: any time the
// planar controller controls ten or more permanents, they get the
// blessing. The plane is a source of the keyword beside the battlefield
// in earnedDesignationSweepLocked's walk; the permanents counted are the
// battlefield's as before (the plane is not a permanent).

// planarEarnedDesignationKeysLocked marks, for each seat still waiting on
// the row's designation, the first face-up planar card with the row's
// keyword that the seat controls, unless a permanent already did.
//
// Caller must hold g.mu in write mode.
func (g *Game) planarEarnedDesignationKeysLocked(d *earnedDesignation, keyed *[MaxTableSeats]uuid.UUID, waiting *[MaxTableSeats]bool) {
	if g.PlanarFaceUp == nil {
		return
	}
	for i := range g.PlanarFaceUp.Cards {
		c := &g.PlanarFaceUp.Cards[i]
		if !HasKeyword(c, d.keyword) {
			continue
		}
		for s, p := range g.Seats {
			if s >= MaxTableSeats || !waiting[s] || p.ID != c.Controller {
				continue
			}
			if keyed[s] == uuid.Nil {
				keyed[s] = c.InstanceID
			}
			break
		}
	}
}
