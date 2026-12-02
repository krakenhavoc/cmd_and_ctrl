package game

// match_decider.go — "The player who wins this game also wins the match."
// (Snap Judgment, Mystery Booster 2 playtest, #5465).
//
//	CR 100.6a: "Tournaments usually consist of a series of matches. A
//	two-player match usually involves playing until one player has won
//	two games. A multiplayer match usually consists of only one game."
//
// The match is match.go's (ADR 0222 §3). Once the effect has happened,
// the next win of the game in play ends the match for its winner, however
// many games they have won: matchGameEndedLocked reads
// Match.WinnerTakesMatch before it counts games. A drawn game decides
// nothing, and the match goes on as it would have. The mark belongs to
// the game in play, so the next game of the match begins without it.
//
// A table with no Match (a Commander game) is a match of one game in the
// CR 100.6a sense: whoever wins the game already wins everything there is
// to win, so the effect has nothing to change, and does nothing. In a
// best-of-one the same is true, but the mark is still made (and
// recorded on the finished game), so the two paths do not differ.

// WinnerOfThisGameWinsTheMatchForEffect marks the game in play as one
// whose winner also wins the match. A table with no match does nothing.
//
// Caller must hold g.mu (write).
func (g *Game) WinnerOfThisGameWinsTheMatchForEffect() {
	if g.Match == nil || g.Match.Over {
		return
	}
	g.Match.WinnerTakesMatch = true
}

// WinnerTakesMatch reports whether the game in play is one whose winner
// also wins the match. Takes the read lock.
func (g *Game) WinnerTakesMatch() bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.Match != nil && g.Match.WinnerTakesMatch
}
