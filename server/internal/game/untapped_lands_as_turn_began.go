package game

import "github.com/google/uuid"

// untapped_lands_as_turn_began.go — how many untapped lands each player
// controlled as the turn began (S82 OLD b900): Power Surge's "this
// enchantment deals X damage to that player, where X is the number of
// untapped lands they controlled at the beginning of this turn." The count
// is taken as the turn begins, before its untap step, so a land tapped on
// the opponent's turn and untapped by this turn's untap step is not counted.
// It is recorded for every player on Player (carried by the snapshot).

// stampUntappedLandsAsTurnBeganLocked records every player's untapped lands
// as the turn began. Run from stampLifeAsTurnBeganLocked, once per turn that
// really begins. Caller must hold g.mu.
func (g *Game) stampUntappedLandsAsTurnBeganLocked() {
	counts := map[uuid.UUID]int{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.IsLand() && !c.Tapped {
			counts[c.Controller]++
		}
	}
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		p.UntappedLandsAsTurnBegan = counts[p.ID]
		p.UntappedLandsAsTurnBeganSeq = g.Turn.Seq
	}
}

// UntappedLandsAsTurnBeganForEffect is how many untapped lands `player`
// controlled as the current turn began. A game restored from a file written
// before the record existed, or read before any turn began, counts none.
//
// Caller must hold either lock.
func (g *Game) UntappedLandsAsTurnBeganForEffect(player uuid.UUID) int {
	for _, p := range g.Seats {
		if p == nil || p.ID != player {
			continue
		}
		if p.UntappedLandsAsTurnBeganSeq == g.Turn.Seq && p.UntappedLandsAsTurnBeganSeq != 0 {
			return p.UntappedLandsAsTurnBegan
		}
		return 0
	}
	return 0
}
