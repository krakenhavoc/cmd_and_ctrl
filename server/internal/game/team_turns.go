package game

import (
	"slices"

	"github.com/google/uuid"
)

// team_turns.go is ADR 0248 §7: the shared team turns option (CR 805),
// which Two-Headed Giant always uses (CR 810.2).
//
//	805.4   Each team takes turns rather than each player.
//	805.4a  The team whose turn it is is the active team.
//	805.4b  Each player on a team draws a card during that team's draw
//	        step.
//	805.4c  Each player on a team may play a land during each of that
//	        team's turns.
//	805.5   Teams have priority, not individual players.
//	805.5b  If all teams pass in succession, the top object resolves ...
//	103.8b  In a Two-Headed Giant game, the team who plays first skips
//	        the draw step of their first turn (also 810.6).
//
// # The active seat is the team's primary player
//
// Turn.ActiveSeat stays one seat: the active team's primary player (CR
// 805.2). The rotation passes the other seat of a team, as it passes a
// seat that has left, so turns go team 1, team 2, team 1 (CR 805.4).
// The teammate is active too: IsActiveTeamPlayerLocked is the question
// every "is it this player's turn" gate of the turn structure asks, and
// a turn that begins for the team begins for each of its players (their
// TurnsBegun, their summoning sickness, their undo budget).
//
// # Priority
//
// Priority still passes seat by seat in turn order, so each team's two
// players get it one after the other, and all four passing in succession
// is CR 805.5b's "all teams pass in succession". Either teammate may act
// while their team holds it (805.5a).

// activeTeammatesLocked are the active seat's teammates still in the
// game, in seat order; nil at a table without teams.
//
// Caller must hold g.mu.
func (g *Game) activeTeammatesLocked() []*Player {
	if !g.sharedTeamLocked() || g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) {
		return nil
	}
	var out []*Player
	for _, q := range g.TeammatesLocked(g.Seats[g.Turn.ActiveSeat]) {
		if !q.Eliminated {
			out = append(out, q)
		}
	}
	return out
}

// IsActiveTeamPlayerLocked reports whether `player` is an active player:
// the active seat's player or, under shared team turns, one of their
// teammates (CR 805.4a). At a free-for-all table it is the active seat
// alone.
//
// Caller must hold g.mu.
func (g *Game) IsActiveTeamPlayerLocked(player uuid.UUID) bool {
	if player == uuid.Nil {
		return false
	}
	if g.activeSeatIDLocked() == player {
		return true
	}
	return g.sharedTeamLocked() && g.AreTeammates(g.activeSeatIDLocked(), player)
}

// teamTurnPassesSeatLocked reports whether the rotation passes this seat
// because it does not take turns of its own: its team takes them, on its
// primary player's seat (CR 805.4, 805.2).
//
// Caller must hold g.mu.
func (g *Game) teamTurnPassesSeatLocked(seat int) bool {
	if !g.sharedTeamLocked() || seat < 0 || seat >= len(g.Seats) || g.Seats[seat] == nil {
		return false
	}
	p := g.Seats[seat]
	return p.Team != 0 && g.PrimaryPlayerLocked(p.Team) != p.ID
}

// teamStartingSeatLocked is the seat that takes the first turn when
// `seat`'s team plays first (CR 805.3): its team's primary player.
//
// Caller must hold g.mu.
func (g *Game) teamStartingSeatLocked(seat int) int {
	// CR 809.4 (ADR 0250 §4): at an Emperor table an emperor goes
	// first. The roll picks a seat at random, and its team's emperor
	// takes the first turn, so each emperor is equally likely.
	if e := g.emperorStartingSeatLocked(seat); e >= 0 {
		return e
	}
	if !g.teamTurnPassesSeatLocked(seat) {
		return seat
	}
	primary := g.PrimaryPlayerLocked(g.Seats[seat].Team)
	for i, q := range g.Seats {
		if q != nil && q.ID == primary {
			return i
		}
	}
	return seat
}

// skipsFirstDrawLocked is CR 103.8a and 103.8b: on the game's first turn,
// the starting player of a two-player game, or every player of the
// starting team of a Two-Headed Giant game, skips the draw. In any other
// multiplayer game nobody does (CR 103.8c).
//
// Caller must hold g.mu.
func (g *Game) skipsFirstDrawLocked() bool {
	if g.Turn.Seq != 1 || g.Turn.ActiveSeat != g.StartingSeat {
		return false
	}
	return g.sharedTeamLocked() || g.startingPlayerCountLocked() == 2
}

// teamDrawStepDrawersLocked is who draws in the draw step's turn-based
// action: the active seat, then (CR 805.4b, 805.6a) each teammate in seat
// order.
//
// Caller must hold g.mu.
func (g *Game) teamDrawStepDrawersLocked() []uuid.UUID {
	out := []uuid.UUID{g.Seats[g.Turn.ActiveSeat].ID}
	for _, q := range g.activeTeammatesLocked() {
		out = append(out, q.ID)
	}
	return out
}

// appendNewIDs appends each of more that ids does not hold yet.
func appendNewIDs(ids, more []uuid.UUID) []uuid.UUID {
	for _, id := range more {
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// defendsAgainstLocked reports whether `seat` may block `attacker`: it
// is the attack's defending player or, under shared team turns, that
// player's teammate (CR 805.10d: the defending team has one combined
// block, and its creatures can block a creature attacking either
// player, their planeswalkers or the battles they protect).
//
// Caller must hold g.mu.
func (g *Game) defendsAgainstLocked(attacker *Card, seat uuid.UUID) bool {
	return g.DefendsWith(g.defendingPlayerForAttackerLocked(attacker), seat)
}

// attackDeclarationEndsOnPassLocked reports whether the priority
// holder's pass in declare_attackers is the one that ends the attack
// declaration, so the checkpoint and the lock-in run on it (#1571,
// #3622). At a table without teams that is the active player's pass.
// Under shared team turns the active team has one combined attack (CR
// 805.10b), so it is the pass of an active-team player that does not
// hand the declaration on to a teammate: the teammate's pass after the
// active seat's, or the active seat's when no teammate is left.
//
// Caller must hold g.mu.
func (g *Game) attackDeclarationEndsOnPassLocked() bool {
	h := g.Turn.PriorityHolder
	if h == g.Turn.ActiveSeat {
		return !g.attackDeclarationHandsToTeammateLocked()
	}
	if !g.teamsInPlayLocked() || h < 0 || h >= len(g.Seats) || g.Seats[h] == nil {
		return false
	}
	return g.IsActiveTeamPlayerLocked(g.Seats[h].ID)
}

// attackDeclarationHandsToTeammateLocked reports whether the priority
// holder's pass in declare_attackers hands the open attack declaration
// to a teammate rather than ending it (CR 805.10b, ADR 0248 §7): the
// holder is the active seat, the declaration is not over, and the next
// seat to receive priority is an active teammate still in the game.
// Before it, the active seat's pass ended the declaration, so once the
// active seat had declared an attacker its teammate was never offered
// one.
//
// Caller must hold g.mu.
func (g *Game) attackDeclarationHandsToTeammateLocked() bool {
	if g.Turn.Step != StepDeclareAttackers || !g.teamsInPlayLocked() || g.attackDeclarationOverLocked() {
		return false
	}
	h := g.Turn.PriorityHolder
	if h != g.Turn.ActiveSeat || h < 0 || h >= len(g.Seats) {
		return false
	}
	next := h
	for range len(g.Seats) {
		next = g.SeatInTurnOrderForEffect(next, 1)
		if s := g.Seats[next]; s != nil && !s.Eliminated {
			break
		}
	}
	if next == h || g.Seats[next] == nil {
		return false
	}
	return g.IsActiveTeamPlayerLocked(g.Seats[next].ID)
}

// teamTurnSeatLocked is the seat whose turns `seat`'s player takes: the
// seat itself or, under shared team turns, their team's primary seat (CR
// 805.4, 805.2). CR 805.8: an extra turn given to a player is their
// team's, so it is queued on this seat, and Turn.ActiveSeat stays the
// team's primary player.
//
// Caller must hold g.mu.
func (g *Game) teamTurnSeatLocked(seat int) int {
	if !g.teamTurnPassesSeatLocked(seat) {
		return seat
	}
	primary := g.PrimaryPlayerLocked(g.Seats[seat].Team)
	for i, q := range g.Seats {
		if q != nil && q.ID == primary {
			return i
		}
	}
	return seat
}

// turnSeatPlayersLocked are the players whose turns `seat` takes: the
// seat's player and, under shared team turns, their teammates (CR 805.4,
// 805.8). A "skip your next turn" of any of them is spent by this seat's
// next turn. Nil for a seat out of range.
//
// Caller must hold g.mu.
func (g *Game) turnSeatPlayersLocked(seat int) []uuid.UUID {
	if seat < 0 || seat >= len(g.Seats) || g.Seats[seat] == nil {
		return nil
	}
	out := []uuid.UUID{g.Seats[seat].ID}
	for _, q := range g.sharedTeammatesLocked(g.Seats[seat]) {
		out = append(out, q.ID)
	}
	return out
}

// onePlayerPerTeamLocked keeps, in order, the first of players from each
// team under shared team turns; at any other table it is players
// unchanged. CR 805.8: "If a single effect causes more than one player on
// the same team to add or skip the same step, phase, or turn, that team
// adds or skips only that step, phase, or turn." The ...ForPlayersForEffect
// entry points are a single effect, and they give each team one.
//
// Caller must hold g.mu.
func (g *Game) onePlayerPerTeamLocked(players []uuid.UUID) []uuid.UUID {
	if !g.sharedTeamLocked() {
		return players
	}
	var out []uuid.UUID
	seen := make(map[int]bool)
	for _, id := range players {
		p := g.playerByIDLocked(id)
		if p != nil && p.Team != 0 {
			if seen[p.Team] {
				continue
			}
			seen[p.Team] = true
		}
		out = append(out, id)
	}
	return out
}
