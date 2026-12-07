package game

import "github.com/google/uuid"

// max_life.go — a player's maximum life total (You Compleat Me, a Mystery
// Booster 2 playtest card):
//
//	"If your life total is greater than 10, it becomes 10. For the rest of
//	 the game, your maximum life total is 10. ..."
//
// The Comprehensive Rules have no maximum life total, so the clause is read
// as printed: from now on the player's life total is never raised above the
// cap. It is plain data on the player (Player.MaxLife, 0 for none), carried
// by Clone and the snapshot, and it lasts for the rest of the game, so it
// outlives the sorcery that set it. Two caps keep the lower one.
//
// THE ONE PLACE IT IS READ is the life window, which every life gain
// already runs through (life_tail.go, #482): a catalog gain, lifelink
// (CR 702.15b), a drain's gain half, a "life total becomes N" that would
// raise it (CR 119.5), an exchange or a redistribution of life totals, the
// sandbox verb. A gain is cut down to what the cap leaves room for twice:
// before the CR 614 window, so an "if you would gain life" replacement sees
// the gain that can really happen, and as the change lands, so a doubler
// cannot carry the total past the cap. A gain the cap leaves no room for is
// a gain of 0 life, and CR 119.9 / 119.10 say "If a player gains 0 life, no
// life gain event has occurred": nothing is gained, no replacement applies
// and no "whenever you gain life" triggers. A loss is never touched.

// LimitMaxLifeTotalForEffect makes `max` the most life `player` can have for
// the rest of the game. A lower cap already in place stands. A player who
// has left the game, or a cap below 1, sets nothing.
//
// Caller must hold g.mu in write mode.
func (g *Game) LimitMaxLifeTotalForEffect(player uuid.UUID, max int) {
	p := g.playerByIDLocked(player)
	if p == nil || p.Eliminated || max < 1 {
		return
	}
	if p.MaxLife == 0 || max < p.MaxLife {
		p.MaxLife = max
	}
}

// MaxLifeTotalForEffect is `player`'s maximum life total, 0 for none.
//
// Caller must hold g.mu (read or write).
func (g *Game) MaxLifeTotalForEffect(player uuid.UUID) int {
	if p := g.playerByIDLocked(player); p != nil {
		return p.MaxLife
	}
	return 0
}

// capLifeGainLocked cuts a life gain `ev` down to the room its player's
// maximum life total leaves, never below 0. A loss, or a player with no
// maximum, is left alone.
//
// Caller must hold g.mu.
func (g *Game) capLifeGainLocked(ev *ReplacementEvent) {
	if ev == nil || ev.Kind != RepEventLife || ev.LifeDelta <= 0 {
		return
	}
	p := g.playerByIDLocked(ev.LifePlayer)
	if p == nil || p.MaxLife <= 0 {
		return
	}
	room := p.MaxLife - p.Life
	if room < 0 {
		room = 0
	}
	if ev.LifeDelta > room {
		ev.LifeDelta = room
	}
}
