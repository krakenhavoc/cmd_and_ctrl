package game

import "github.com/google/uuid"

// each_player_draws_footprint.go — "each player draws" and "if a player
// lost N or more life this turn", for the trigger-order check (#9070).

const (
	// FootprintDrawEachPlayer: every player still in the game draws N cards
	// (Scrawling Crawler's "each player draws a card"). FootprintDraw for
	// each of them: two items that only draw from one library commute, a
	// draw that could empty one is the elimination rule's, and a watcher of
	// draws the reactor rule's.
	FootprintDrawEachPlayer FootprintKind = "draw_each_player"

	// FootprintCondAnyPlayerLostLife: a player still in the game lost N or
	// more life this turn (Y'shtola, Night's Blessed).
	FootprintCondAnyPlayerLostLife FootprintCond = "any_player_lost_life"
)

// addDrawEachPlayerLocked adds a FootprintDrawEachPlayer step.
//
// Caller must hold g.mu.
func (g *Game) addDrawEachPlayerLocked(a *triggerAccess, n int) bool {
	if n <= 0 {
		return false
	}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		a.cards[p.ID] = true
		a.draws[p.ID] += n
	}
	a.emit(EventDrawCard)
	return true
}

// addAnyPlayerLostLifeLocked reads a FootprintCondAnyPlayerLostLife: a
// tally that only rises, so once it holds nothing in the batch makes it
// false, but for one thing. A player who leaves the game no longer counts.
// While the controller is one of the players it holds for, that can't
// matter: they leave with their item. Otherwise each player it holds for is
// read, so an item that could take one of them out of the game conflicts.
// One that doesn't hold yet is refused, as every such tally is.
//
// Caller must hold g.mu.
func (g *Game) addAnyPlayerLostLifeLocked(a *triggerAccess, you uuid.UUID, n int) bool {
	if g.TurnTallyFor(you).LifeLost >= n {
		return true
	}
	held := false
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated && g.TurnTallyFor(p.ID).LifeLost >= n {
			a.playerReads[p.ID] = true
			held = true
		}
	}
	return held
}
