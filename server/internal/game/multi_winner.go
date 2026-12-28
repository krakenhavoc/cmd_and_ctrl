package game

import "github.com/google/uuid"

// multi_winner.go — S8-16 (#6479): a game that more than one player
// wins at once.
//
// CR 104.2b lets an effect state that a player wins the game, and CR
// 104.1 ends the game at once when one does. Two cards make several
// players win in the same instant: Princess Twilight Sparkle ("everypony
// wins the game") and Team-Up! ("each player wins the game if the
// players to their left and right are eliminated. (Multiple players can
// win the game this way.)"). The result is one GameOutcome whose
// WinnerSeats names each of them; Winner stays uuid.Nil, so every reader
// that wants "the one winner" (games.winner_seat, a best-of-three's
// chooser) sees none, and the readers that show the result (the
// game-over banner, the log, gamestats' per-seat results, the Discord
// results post) read WinnerSeats.
//
// Both are plain data on Game: the outcome's WinnerSeats mask and Team-Up!'s
// NeighboursOutWinSource (a card ID, uuid.Nil while no Team-Up! has been
// encountered). Neither adds a route from Game to a func.
//
// At a table with teams a win is the team's (CR 810.8a, 809.5a, 104.2c),
// so WinnerSeats names all of its players (withWinningTeamsLocked).

// WinnerSeatList is the outcome's WinnerSeats as seat indexes, lowest
// first. Nil when the game did not have several winners.
func (o GameOutcome) WinnerSeatList() []int {
	var out []int
	for i := range 16 {
		if o.HasWinnerSeat(i) {
			out = append(out, i)
		}
	}
	return out
}

// HasWinnerSeat reports whether `seat` is one of the outcome's several
// winners.
func (o GameOutcome) HasWinnerSeat(seat int) bool {
	switch {
	case seat < 0 || seat >= 16:
		return false
	case seat < 8:
		return o.WinnerSeats&(1<<seat) != 0
	}
	return o.WinnerSeatsHigh&(1<<(seat-8)) != 0
}

// withWinners is the outcome with `winners` as its several winners.
func (o GameOutcome) withWinners(winners []*Player) GameOutcome {
	o.WinnerSeats, o.WinnerSeatsHigh = 0, 0
	for _, p := range winners {
		if p.Seat < 8 {
			o.WinnerSeats |= 1 << p.Seat
		} else {
			o.WinnerSeatsHigh |= 1 << (p.Seat - 8)
		}
	}
	return o
}

// withWinningTeamsLocked is `winners` and every player who wins because
// one of them does, in seat order (#9350). At a Two-Headed Giant table
// that is the winner's teammate: "If either player on a team wins the
// game, the entire team wins the game" (CR 810.8a). At an Emperor table a
// team wins if its emperor does (CR 809.5a, 104.2d), and every player on
// it with them, one who had already lost included (CR 104.2c); a general
// who wins alone wins for themselves. Without teams, `winners` as given.
//
// Caller must hold g.mu.
func (g *Game) withWinningTeamsLocked(winners []*Player) []*Player {
	if !g.teamsInPlayLocked() {
		return winners
	}
	won := map[uuid.UUID]bool{}
	for _, p := range winners {
		won[p.ID] = true
		if g.sharedTeamLocked() || g.IsEmperorLocked(p) {
			for _, q := range g.TeammatesLocked(p) {
				won[q.ID] = true
			}
		}
	}
	var out []*Player
	for _, p := range g.Seats {
		if p != nil && won[p.ID] {
			out = append(out, p)
		}
	}
	return out
}

// endGameWithWinnersLocked ends the game with `winners`, and their teams
// (withWinningTeamsLocked), winning it by the effect of `source` (CR
// 104.2b): one winner is an ordinary effect win; several share it
// (WinnerSeats). No-op for none. Caller must hold g.mu (write).
func (g *Game) endGameWithWinnersLocked(winners []*Player, source uuid.UUID) bool {
	winners = g.withWinningTeamsLocked(winners)
	switch len(winners) {
	case 0:
		return false
	case 1:
		g.endGameLocked(GameOutcome{Kind: OutcomeWin, Winner: winners[0].ID, Cause: OutcomeCauseEffect, Source: source})
	default:
		g.endGameLocked(GameOutcome{Kind: OutcomeWin, Cause: OutcomeCauseEffect, Source: source}.withWinners(winners))
	}
	return true
}

// ungatedWinnersLocked is each player in `candidates` (seat order kept)
// who is still in the game and whom no "can't win the game" gate stops.
// A stopped win emits EventWinPrevented, as WinTheGameForEffect does
// (CR 614.17a: nothing is remembered for later). Caller must hold g.mu
// (write).
func (g *Game) ungatedWinnersLocked(candidates []*Player, source uuid.UUID) []*Player {
	var out []*Player
	for _, p := range candidates {
		if p == nil || p.Eliminated {
			continue
		}
		if gate, blocked := g.winGateLocked(p); blocked {
			g.EmitEvent(Event{
				Kind:   EventWinPrevented,
				Actor:  p.ID,
				Source: source,
				CardID: source,
				Target: gate,
			})
			continue
		}
		out = append(out, p)
	}
	return out
}

// EveryPlayerWinsTheGameForEffect is "everypony wins the game"
// (Princess Twilight Sparkle): CR 104.2b for every player still in the
// game at once. A player who can't win doesn't (EventWinPrevented); the
// others win together, and the game ends (CR 104.1). Reports whether the
// game ended. No-op on a game that is not active.
//
// Under a limited range of influence (an Emperor table) the effect
// reaches the players in its controller's range (CR 801.10), and each of
// them makes their own opponents in range lose instead of winning (CR
// 801.14), all at once.
//
// Caller must hold g.mu (write).
func (g *Game) EveryPlayerWinsTheGameForEffect(source uuid.UUID) bool {
	if g.State != StateActive {
		return false
	}
	if ctrl := g.drawControllerLocked(source); ctrl != uuid.Nil && g.emperorInPlayLocked() {
		var reached []*Player
		for _, p := range g.Seats {
			if p != nil && g.WithinInfluenceLocked(ctrl, p.ID) {
				reached = append(reached, p)
			}
		}
		return g.rangedWinLocked(g.ungatedWinnersLocked(reached, source), source)
	}
	return g.endGameWithWinnersLocked(g.ungatedWinnersLocked(g.Seats, source), source)
}

// EnableNeighboursOutWinForEffect is Team-Up!'s "for the rest of the
// game, each player wins the game if the players to their left and right
// are eliminated": the rule is recorded on the game (a second encounter
// changes nothing) and read at once, so a table whose seats already
// qualify ends now. Reports whether the game ended.
//
// Caller must hold g.mu (write).
func (g *Game) EnableNeighboursOutWinForEffect(source uuid.UUID) bool {
	if g.State != StateActive {
		return false
	}
	if g.NeighboursOutWinSource == uuid.Nil {
		g.NeighboursOutWinSource = source
	}
	return g.neighboursOutWinLocked()
}

// NeighboursOutWinForEffect reports whether Team-Up!'s rule is in force.
// Caller must hold g.mu.
func (g *Game) NeighboursOutWinForEffect() bool { return g.NeighboursOutWinSource != uuid.Nil }

// neighboursOutWinLocked reads Team-Up!'s rule, when it is in force, and
// ends the game with every player still in it whose two neighbours at
// the table (the seats beside theirs, whoever sits there; seating does
// not close up when a player leaves, which is what lets a neighbour be
// "eliminated") have both left the game. With two players left the
// last-standing rule (CR 104.2a) is not this rule's business, so the
// check needs at least two players still in the game and at least
// three seats. Reports whether the game ended.
//
// Caller must hold g.mu (write).
func (g *Game) neighboursOutWinLocked() bool {
	src := g.NeighboursOutWinSource
	n := len(g.Seats)
	if src == uuid.Nil || g.State != StateActive || n < 3 {
		return false
	}
	left := 0
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated {
			left++
		}
	}
	if left < 2 {
		return false
	}
	out := func(i int) bool {
		p := g.Seats[((i%n)+n)%n]
		return p == nil || p.Eliminated
	}
	var qualify []*Player
	for i, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if out(i-1) && out(i+1) {
			qualify = append(qualify, p)
		}
	}
	if len(qualify) == 0 {
		return false
	}
	return g.endGameWithWinnersLocked(g.ungatedWinnersLocked(qualify, src), src)
}
