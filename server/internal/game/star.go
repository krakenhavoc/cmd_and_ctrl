package game

import (
	"errors"

	"github.com/google/uuid"
)

// star.go is the Star variant (ADR 0252, #8524): five players, each of
// whom is trying to defeat the two players not sitting next to them.
//
// Star is not in the Comprehensive Rules (the pinned text, CR
// 2026-09-25, has no such variant). ADR 0252 records its source and the
// three rules it builds:
//
//   - five players sit in a circle;
//   - each player's enemies are the two players not sitting next to
//     them, and the two beside them are their allies;
//   - the first player to defeat both of their enemies wins.
//
// Star is not a team game. CR 102.3 defines teammates only "in a
// multiplayer game between teams", and Star's allies share nothing and
// don't win together, so Player.Team stays 0, IsOpponent keeps its
// free-for-all answer, and every other rule reads the table as
// Free-for-All (CR 806.1: players compete as individuals). An ally is
// an opponent who shares an enemy with you, and may be attacked.
//
// # Seats
//
// Seat s's enemies are seats s+2 and s+3 (mod 5); its allies s+1 and
// s+4. They are read from the seats the game started with and never
// change: seating does not close up when a player leaves, as for
// Team-Up! (neighboursOutWinLocked), so every player's goal is the same
// for the whole game. Everything here is derived from the seats and the
// setting, so nothing new is persisted and the closure ratchet does not
// move.

// StarSeats is the Star table's five players.
const StarSeats = 5

// SettingStar is the settings key for TableSettings.Star.
const SettingStar = "star"

// OutcomeCauseStarEnemiesOut is a Star win: the winner's two enemies
// have both left the game (ADR 0252 §3).
const OutcomeCauseStarEnemiesOut = "star_enemies_out"

// StarOffered is whether this server lets a table turn the Star option
// on. The board has drawn four opponents since #8605 (ADR 0250 §7), so
// it is offered from the start (ADR 0252 §1).
const StarOffered = true

var (
	// ErrStarLocked refuses a Star change after Start.
	ErrStarLocked = errors.New("game: star can't change once the game has started")
	// ErrStarSeats refuses Start unless exactly five seats are filled.
	ErrStarSeats = errors.New("game: star needs exactly five players")
	// ErrStarVariant refuses Star with Archenemy, Two-Headed Giant or
	// Emperor: each seats the table its own way, and a game uses one
	// variant (CR 800.2).
	ErrStarVariant = errors.New("game: star can't be played with archenemy, two-headed giant or emperor")
	// ErrStarFormat refuses Star in a format that seats two.
	ErrStarFormat = errors.New("game: star needs a multiplayer format")
	// ErrStarNotOffered is the refusal while StarOffered is false.
	ErrStarNotOffered = errors.New("game: star is not offered on this server yet")
)

// TurnsOnStar reports whether the patch asks for the option on.
func (p SettingsPatch) TurnsOnStar() bool {
	return p.Star != nil && *p.Star
}

// StarEnemySeats are seat's two enemies at a Star table: the two seats
// not next to it (ADR 0252 §2).
func StarEnemySeats(seat int) [2]int {
	return [2]int{(seat + 2) % StarSeats, (seat + 3) % StarSeats}
}

// starInPlayLocked reports whether this is a Star game under way: the
// option is on and Start has seated five players.
//
// Caller must hold g.mu.
func (g *Game) starInPlayLocked() bool {
	return g.Settings.Star && g.State != StateLobby && len(g.Seats) == StarSeats
}

// StarInPlay reports whether this is a Star game under way. Caller must
// hold g.mu (read or write).
func (g *Game) StarInPlay() bool { return g.starInPlayLocked() }

// StarEnemiesLocked are p's two enemies at a Star table, in seat order
// of StarEnemySeats, those who have left included; nil at any other
// table.
//
// Caller must hold g.mu.
func (g *Game) StarEnemiesLocked(p *Player) []*Player {
	if p == nil || !g.starInPlayLocked() || p.Seat < 0 || p.Seat >= StarSeats {
		return nil
	}
	var out []*Player
	for _, s := range StarEnemySeats(p.Seat) {
		if q := g.Seats[s]; q != nil {
			out = append(out, q)
		}
	}
	return out
}

// IsStarEnemy reports whether b is one of a's two enemies at a Star
// table. Always false at any other table. Caller must hold g.mu (read
// or write).
func (g *Game) IsStarEnemy(a, b uuid.UUID) bool {
	for _, q := range g.StarEnemiesLocked(g.playerByIDLocked(a)) {
		if q.ID == b {
			return true
		}
	}
	return false
}

// checkStarStartLocked is the Start check: five seats, and no other
// variant that seats the table (CR 800.2).
//
// Caller must hold g.mu.
func (g *Game) checkStarStartLocked() error {
	if !g.Settings.Star {
		return nil
	}
	if g.Settings.Archenemy != 0 || g.Settings.TwoHeadedGiant || g.Settings.Emperor {
		return ErrStarVariant
	}
	n := 0
	for _, p := range g.Seats {
		if p != nil {
			n++
		}
	}
	if n != StarSeats || len(g.Seats) != StarSeats {
		return ErrStarSeats
	}
	return nil
}

// starEnemiesOutWinLocked is Star's winning rule (ADR 0252 §3), read
// after every batch of departures: every player still in the game whose
// two enemies have both left wins, together when there are several
// (WinnerSeats), and the game ends. Who took an enemy out doesn't
// matter. A "can't win the game" gate stops a player's win
// (ungatedWinnersLocked emits EventWinPrevented), and the rule is read
// again after the next departure. Reports whether the game ended.
//
// Caller must hold g.mu (write).
func (g *Game) starEnemiesOutWinLocked() bool {
	if g.State != StateActive || !g.starInPlayLocked() {
		return false
	}
	var qualify []*Player
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		out := 0
		for _, q := range g.StarEnemiesLocked(p) {
			if q.Eliminated {
				out++
			}
		}
		if out == 2 {
			qualify = append(qualify, p)
		}
	}
	if len(qualify) == 0 {
		return false
	}
	winners := g.ungatedWinnersLocked(qualify, uuid.Nil)
	switch len(winners) {
	case 0:
		return false
	case 1:
		g.endGameLocked(GameOutcome{Kind: OutcomeWin, Winner: winners[0].ID, Cause: OutcomeCauseStarEnemiesOut})
	default:
		var mask uint8
		for _, p := range winners {
			mask |= 1 << uint(p.Seat)
		}
		g.endGameLocked(GameOutcome{Kind: OutcomeWin, WinnerSeats: mask, Cause: OutcomeCauseStarEnemiesOut})
	}
	return true
}

// starQualifiesLocked reports whether some player still in the game has
// both enemies out and no "can't win" gate: the next game-over check
// ends the game with a Star win. gameGoesOnWithoutLocked asks it, so the
// departure that completes a pair keeps the final board as it was (ADR
// 0060 Decision 5), as a last-standing departure does. It emits nothing.
//
// Caller must hold g.mu.
func (g *Game) starQualifiesLocked() bool {
	if g.State != StateActive || !g.starInPlayLocked() {
		return false
	}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		out := 0
		for _, q := range g.StarEnemiesLocked(p) {
			if q.Eliminated {
				out++
			}
		}
		if out == 2 {
			if _, blocked := g.winGateLocked(p); !blocked {
				return true
			}
		}
	}
	return false
}

// StarEnemyIDsLocked are p's two enemies' IDs, for PlayerView.star_enemies
// (ADR 0252 §5); nil at any other table. Public: seating is public.
//
// Caller must hold g.mu.
func (g *Game) StarEnemyIDsLocked(p *Player) []string {
	var out []string
	for _, q := range g.StarEnemiesLocked(p) {
		out = append(out, q.ID.String())
	}
	return out
}
