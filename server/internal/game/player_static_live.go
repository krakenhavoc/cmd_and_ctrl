package game

import "github.com/google/uuid"

// player_static_live.go — S82 GAP10 seam S10-06 (#6479): whether a player
// holds a live stored statement with a given clause.
//
// Preston's Stage's "magic trick" counts a creature spell cast with the
// flash its own chaos ability granted (the owner's Q23 reading), so its
// trigger asks whether the caster still holds that grant as the spell is
// cast. A pure read of the plain-data PlayerStatic records (#1197): no new
// route from Game to a func.

// PlayerHasLiveStaticForEffect reports whether `player` holds a stored
// PlayerStatic whose clause is `label` and whose duration has not ended.
//
// Caller must hold g.mu.
func (g *Game) PlayerHasLiveStaticForEffect(player uuid.UUID, label string) bool {
	p := g.playerByIDLocked(player)
	if p == nil {
		return false
	}
	for _, st := range p.Statics {
		if st.Label == label && !g.durationExpiredLocked(st.Duration, false) {
			return true
		}
	}
	return false
}
