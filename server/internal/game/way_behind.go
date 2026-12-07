package game

import "github.com/google/uuid"

// way_behind.go — "you are way behind" (Knight of Lost Causes, S82 GAP6,
// #5465):
//
//	"(You are way behind if, at any point during this turn, an opponent had
//	 10 or more life than you, controlled at least three more creatures than
//	 you, or had at least three more cards in hand than you.)"
//
// "At any point during this turn" is a latch on the turn's tally
// (PlayerTurnTally.WayBehind): the table is looked at as the turn begins
// and after every event, which is every moment anything on it changes, and
// a player found way behind stays so until the turn ends. The creatures are
// counted through the layers (CR 613), and a player who has left the game
// is nobody's opponent (CR 800.4a).

// WayBehind reports whether `player` has been way behind at any point
// during this turn.
//
// Caller must hold g.mu.
func (g *Game) WayBehind(player uuid.UUID) bool {
	return player != uuid.Nil && g.TurnTally.Players[player].WayBehind
}

// noteWayBehindLocked sets the latch for every player who is way behind
// right now. It drops no cached layer resolution itself: the latch moves
// only when a life total, a hand or the battlefield does, or as a turn
// begins, and a static that reads it declares DependsOnLifeTotal and
// DependsOnHandSize, so the layer listener's own bumps for those (and its
// unconditional ones for battlefield moves and a new step) cover it. The
// turn tally's listener runs ahead of the layer listener, so the latch is
// set before that bump.
//
// Caller must hold g.mu.
func (g *Game) noteWayBehindLocked() {
	if len(g.Seats) < 2 {
		return
	}
	creatures := map[uuid.UUID]int{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.IsCreature() {
			creatures[c.Controller]++
		}
	}
	for _, you := range g.Seats {
		if you == nil || you.Eliminated || g.TurnTally.Players[you.ID].WayBehind {
			continue
		}
		for _, opp := range g.Seats {
			if opp == nil || opp == you || opp.Eliminated {
				continue
			}
			if opp.Life-you.Life >= 10 ||
				creatures[opp.ID]-creatures[you.ID] >= 3 ||
				opp.Hand.Size()-you.Hand.Size() >= 3 {
				g.bumpPlayerTally(you.ID, func(p *PlayerTurnTally) { p.WayBehind = true })
				break
			}
		}
	}
}
