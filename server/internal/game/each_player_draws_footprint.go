package game

// each_player_draws_footprint.go — "each player draws" and "if a player
// lost N or more life this turn", for the trigger-order check (#9070).

const (
	// FootprintDrawEachPlayer: every player still in the game draws N cards
	// (Scrawling Crawler's "each player draws a card"). FootprintDraw for
	// each of them: two items that only draw from one library commute, a
	// draw that could empty one is the elimination rule's, and a watcher of
	// draws the reactor rule's.
	FootprintDrawEachPlayer FootprintKind = "draw_each_player"

	// FootprintCondAnyPlayerLostLife: a player, one who has left the game
	// included, lost N or more life this turn (Y'shtola, Night's Blessed).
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

// anyPlayerLostLifeLocked reads a FootprintCondAnyPlayerLostLife. The tally
// only rises, and a player who leaves the game still counts (CR 800.4i), so
// once it holds nothing in the batch makes it false. One that doesn't hold
// yet is refused, as every such tally is.
//
// Caller must hold g.mu.
func (g *Game) anyPlayerLostLifeLocked(n int) bool {
	for _, p := range g.Seats {
		if p != nil && g.TurnTallyFor(p.ID).LifeLost >= n {
			return true
		}
	}
	return false
}
