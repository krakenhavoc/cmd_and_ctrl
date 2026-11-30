package game

import "github.com/google/uuid"

// coolness.go — a player's coolness (Rainbow Dash, S82 #5458):
//
//	"Whenever a creature you control with flying and/or haste attacks, you
//	 get 20% cooler. (You start at 0% coolness.)
//	 Sonic Rainboom — {T}: If you're at least 100% cool, add {W}{U}{B}{R}{G},
//	 draw a card, and reset your coolness."
//
// A per-player percentage on Player.Coolness, public like life and speed
// and shown on the player panel. It is not a counter: CR 122.1 says a
// counter is a marker placed on an object or player, and coolness is
// neither placed nor removed as one, so proliferate, "remove a counter"
// and Solemnity's "players can't get counters" never see it. It has no
// ceiling: a player can be 140% cool.

// AddCoolnessForEffect makes `player` `pct` percent cooler. A player who
// has left the game (or is not in it) gets nothing.
//
// Caller must hold g.mu in write mode.
func (g *Game) AddCoolnessForEffect(player uuid.UUID, pct int) {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated || pct == 0 {
		return
	}
	p.Coolness += pct
	if p.Coolness < 0 {
		p.Coolness = 0
	}
}

// ResetCoolnessForEffect is "reset your coolness": back to 0%.
//
// Caller must hold g.mu in write mode.
func (g *Game) ResetCoolnessForEffect(player uuid.UUID) {
	if p := g.playerByIDLocked(player); p != nil {
		p.Coolness = 0
	}
}

// CoolnessForEffect is `player`'s coolness, 0 for a player not in the game.
//
// Caller must hold g.mu.
func (g *Game) CoolnessForEffect(player uuid.UUID) int {
	if p := g.playerByIDLocked(player); p != nil {
		return p.Coolness
	}
	return 0
}
