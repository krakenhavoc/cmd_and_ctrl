package protocol

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// team_view.go is the wire half of the team seam (ADR 0248 §6): a
// Two-Headed Giant table's teams and their shared totals. Everything
// here is public, so FilterViewFor passes it through unchanged.

// TeamView is one entry of GameView.teams.
type TeamView struct {
	// Team is the team's number, 1 or 2: PlayerView.team of its members.
	Team int `json:"team"`
	// Players are the members' player IDs in seat order. Players[0] is
	// the primary player (CR 805.2, ADR 0248 §2).
	Players []string `json:"players"`
	// Life is the shared life total (CR 810.4).
	Life int `json:"life"`
	// Poison is the shared poison count (CR 810.10), omitted at none.
	Poison int `json:"poison,omitempty"`
	// Lost is set once the team has lost or left the game (CR 810.8).
	Lost bool `json:"lost,omitempty"`
}

// viewOfTeams is GameView.teams, nil at a table without teams. The
// totals are read off the members, which the engine keeps equal to the
// team's (CR 810.9a, 810.10a).
//
// Caller holds g's lock.
func viewOfTeams(g *game.Game) []TeamView {
	if !g.SharesTeamTurns() {
		return nil
	}
	var out []TeamView
	for _, t := range g.Teams {
		tv := TeamView{Team: t.ID, Life: t.Life, Poison: t.Poison}
		lost := true
		for _, p := range g.Seats {
			if p == nil || p.Team != t.ID {
				continue
			}
			tv.Players = append(tv.Players, p.ID.String())
			if !p.Eliminated {
				lost = false
				tv.Life, tv.Poison = p.Life, p.Poison
			}
		}
		tv.Lost = lost
		out = append(out, tv)
	}
	return out
}

// activeTeamOf is TurnView.active_team: the active seat's team (CR
// 805.4a), 0 at a table without teams.
//
// Caller holds g's lock.
func activeTeamOf(g *game.Game) int {
	// Only shared team turns have an active team; at an Emperor table
	// each player takes their own turn (CR 809.4).
	if !g.SharesTeamTurns() || g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) {
		return 0
	}
	if p := g.Seats[g.Turn.ActiveSeat]; p != nil {
		return p.Team
	}
	return 0
}

// TakesTurnOf reports whether `seat` takes the turn that turnSeat takes:
// the seat itself or, under shared team turns, its teammate (CR 805.4a,
// ADR 0248 §7). active_team is sent only at a table with shared turns, so
// at any other this compares the two seats. It is the server's half of the
// client's isActivePlayer (turnSeats.ts): a reader of the view that asks
// "is it my turn" asks this and never compares a seat with active_seat,
// which names only the team's first player.
func (v *GameView) TakesTurnOf(seat, turnSeat int) bool {
	if seat == turnSeat {
		return true
	}
	return v.Turn.ActiveTeam != 0 && seat >= 0 && seat < len(v.Seats) &&
		turnSeat >= 0 && turnSeat < len(v.Seats) &&
		v.Seats[seat].Team == v.Seats[turnSeat].Team
}

// TurnTakers is the seats that take turnSeat's turn, in seat order: that
// seat, or its team's two. Empty when there is no such seat.
func (v *GameView) TurnTakers(turnSeat int) []*PlayerView {
	if turnSeat < 0 || turnSeat >= len(v.Seats) {
		return nil
	}
	var out []*PlayerView
	for i := range v.Seats {
		if v.TakesTurnOf(i, turnSeat) {
			out = append(out, &v.Seats[i])
		}
	}
	return out
}

// IsTeammate reports whether p is a teammate of the player viewerID (CR
// 102.3). A Star table has no teams, so an ally there is not one (ADR
// 0252 §2).
func (v *GameView) IsTeammate(viewerID string, p *PlayerView) bool {
	return teammateViewer(v.Seats, viewerID, *p)
}

// teammateViewer reports whether viewerID is a teammate of p (CR 102.3):
// another seat with the same nonzero team.
func teammateViewer(seats []PlayerView, viewerID string, p PlayerView) bool {
	if p.Team == 0 || viewerID == "" || viewerID == p.ID {
		return false
	}
	for _, s := range seats {
		if s.ID == viewerID {
			return s.Team == p.Team
		}
	}
	return false
}
