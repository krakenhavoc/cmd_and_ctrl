package game

import (
	"errors"
	"slices"

	"github.com/google/uuid"
)

// game_end.go — how a game ends, and what can stop it (ADR 0057, #749).
//
// There are two ways out of an active game, and before this file there
// was one:
//
//   - A player LEAVES (CR 104.3, CR 104.5): a state-based loss, an
//     effect that says "you lose the game" (CR 104.3e), or a concession
//     (CR 104.3a). The game is over when one player or none is left.
//   - A player WINS by an effect (CR 104.2b): Felidar Sovereign,
//     Laboratory Maniac, Thassa's Oracle. The game ends at once for
//     everyone (CR 104.1), and nobody else leaves — a four-player game
//     won by effect ends with three players still seated.
//
// Everything that ends a game goes through endGameLocked, which is the
// only writer of StateEnded apart from Game.End() (an admin closing a
// table, which records no outcome), and which records the result as
// engine state (Game.Outcome) rather than leaving the client to infer
// it from who is still seated.
//
// "CAN'T LOSE" AND "CAN'T WIN" (CR 104.3, Platinum Angel) are gates read
// where the loss or the win is checked, never stored on the player —
// see game_end_gates.go. Concession is never gated (CR 104.3a).

// LossCause is why a player left the game. Every departure names one
// (ADR 0057 Decision 1): the log says it, the gates read it, and the
// bots clamp their clocks by it.
type LossCause string

const (
	// LossLife — 0 or less life (CR 704.5a / CR 104.3b).
	LossLife LossCause = "life"
	// LossEmptyDraw — attempted to draw from an empty library since
	// the last state-based action check (CR 704.5b / CR 104.3c).
	LossEmptyDraw LossCause = "empty_draw"
	// LossPoison — ten or more poison counters (CR 704.5c / CR 104.3d).
	LossPoison LossCause = "poison"
	// LossCommanderDamage — 21 or more combat damage from one commander
	// (CR 704.6c / CR 903.10a).
	LossCommanderDamage LossCause = "commander_damage"
	// LossEffect — an effect said "you lose the game" (CR 104.3e).
	LossEffect LossCause = "effect"
	// LossConcede — the player conceded (CR 104.3a). Never gated.
	LossConcede LossCause = "concede"
	// LeftInADraw — the game was a draw for the player, who left while
	// the others played on: under a limited range of influence (an
	// Emperor table, ADR 0250 §11) a draw is only for the players in
	// range (CR 801.15, 801.16), and an emperor's draw is their team's
	// (CR 809.5c). Not a loss, so never gated and never replaced.
	LeftInADraw LossCause = "draw"
	// LossTeam — the player's team lost, and nothing of their own did it:
	// their teammate at a Two-Headed Giant table (CR 810.8a, 810.8b) or
	// their emperor (CR 809.5b) lost or conceded (#9351). The event's
	// Target is that player. A teammate whose own loss applies in the same
	// batch keeps their own cause. Never gated: the gates were read for
	// the player who lost.
	LossTeam LossCause = "team"
)

// GatableLossCauses are the five causes a "can't lose the game" gate
// can stop, in CR 704.5 order. Everything except LossConcede, LossTeam
// and LeftInADraw.
var GatableLossCauses = []LossCause{LossLife, LossEmptyDraw, LossPoison, LossCommanderDamage, LossEffect}

// Outcome kinds and causes. Strings, because they are the wire's
// vocabulary as well as the engine's (GameView.outcome).
const (
	OutcomeWin  = "win"
	OutcomeDraw = "draw"

	// OutcomeCauseLastStanding — every opponent has left, so the last player standing wins (CR 104.2a).
	OutcomeCauseLastStanding = "last_standing"
	// OutcomeCauseEffect — an effect said this player wins (CR 104.2b).
	OutcomeCauseEffect = "effect"
	// OutcomeCauseAllLost — every remaining player lost at once
	// (CR 104.4a).
	OutcomeCauseAllLost = "all_lost"
	// OutcomeCauseMandatoryLoop — the game entered a loop of only
	// mandatory actions, repeating with no way to stop, and nobody
	// broke it (CR 732.4, CR 104.4b). A draw for every player still in
	// the game; Source names the loop's repeating ability's source
	// (loop_breaker.go, #2506).
	OutcomeCauseMandatoryLoop = "mandatory_loop"
	// OutcomeCauseDrawEffect — an effect stated that the game is a draw
	// (CR 104.4c): Divine Intervention, or Celestial Convergence with a
	// tie for the highest life total. A draw for every player still in
	// the game; Source names the effect's source (#6198).
	OutcomeCauseDrawEffect = "draw_effect"
)

// GameOutcome is the result of an ended game (ADR 0057 Decision 5).
// Plain data: carried by Clone, RestoreFrom and the snapshot.
type GameOutcome struct {
	// Kind is OutcomeWin or OutcomeDraw.
	Kind string `json:"kind"`
	// Winner is the winning player when Kind is OutcomeWin and one
	// player won. uuid.Nil when several players won at once.
	Winner uuid.UUID `json:"winner,omitempty"`
	// WinnerSeats is every winning seat, one bit per seat (bit i is
	// seat i), when more than one player won the game at once (S8-16,
	// #6479): a team's win, by a card or as the last team standing (CR
	// 810.8a, 104.2c), an effect that says several players win (Princess Twilight
	// Sparkle's "everypony wins the game") or Team-Up!'s "each player
	// wins the game if the players to their left and right are
	// eliminated". Zero for a game with one winner (Winner) and for a
	// draw. A mask rather than a list so GameOutcome stays comparable;
	// additive: an outcome written before it has none. Read it through
	// WinnerSeatList.
	WinnerSeats uint8 `json:"winnerSeats,omitempty"`
	// WinnerSeatsHigh is WinnerSeats for the seats past the eighth (bit i
	// is seat 8+i), which an Emperor table of larger teams has (ADR 0250
	// §12, #9610). A second field because retyping a saved one is a new
	// schema version. withWinners sets both.
	WinnerSeatsHigh uint8 `json:"winnerSeatsHigh,omitempty"`
	// Cause is OutcomeCauseLastStanding, OutcomeCauseEffect,
	// OutcomeCauseAllLost or OutcomeCauseMandatoryLoop.
	Cause string `json:"cause"`
	// Source is the object whose effect won the game, when Cause is
	// OutcomeCauseEffect, and the source of the loop's repeating
	// ability when Cause is OutcomeCauseMandatoryLoop.
	Source uuid.UUID `json:"source,omitempty"`
}

// recordedOutcomeKind is the kind the engine recorded, "" for none, and
// whether the game has ended.
func (g *Game) recordedOutcomeKind() (kind string, ended bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	// ADR 0222 §3: a finished best-of-three's result is the match's.
	if k, _, ok := g.matchResultLocked(); ok {
		return k, true
	}
	if g.State != StateEnded {
		return "", false
	}
	if g.Outcome != nil {
		kind = g.Outcome.Kind
	}
	return kind, true
}

// OutcomeKind is the kind of an ended game's result, for the lobby's
// games.outcome column (ADR 0057 Decision 7): OutcomeWin, OutcomeDraw,
// or "" when it is unknown — the game has not ended, an admin closed
// it (End leaves Outcome nil and no one standing alone), or it is a
// restore point from before the engine recorded an Outcome.
//
// A game ended with no Outcome but exactly one seat left standing is a
// win, the same fallback WinnerSeat applies.
func (g *Game) OutcomeKind() string {
	kind, ended := g.recordedOutcomeKind()
	if kind != "" || !ended {
		return kind
	}
	if _, ok := g.WinnerSeat(); ok {
		return OutcomeWin
	}
	return ""
}

// ErrStopResolution is returned by a catalog effect whose resolution
// cannot go on: the game has ended, or the player who controls the
// resolving spell or ability has left the game (CR 800.4a — the
// resolving object is one of theirs). It is a clean stop, not a
// failure, so it never becomes an EventEffectError — EmitEvent drops
// an effect-error event that carries it (ADR 0057 Decision 3, and the
// 2026-09-24 amendment for why the drop is central).
//
// Card files never return it by hand: effects.WinTheGame and
// effects.LoseTheGame do, and a card returns their error.
var ErrStopResolution = errors.New("game: resolution stopped (the game ended or its controller left the game)")

// IsStopResolution reports whether err is (or wraps) ErrStopResolution.
func IsStopResolution(err error) bool { return errors.Is(err, ErrStopResolution) }

// loseGameLocked is the one door a gated loss goes through: it reads
// the "can't lose" gate for `cause` and, if nothing stops the loss,
// takes the player out of the game. Reports whether the player left.
//
// It does NOT check whether the game is over and does not move the
// turn on: callers do that once per batch (Decision 2 and Decision 3).
//
// A concession must not come here — it is never gated (CR 104.3a) —
// and Concede calls leaveGameLocked directly.
//
// Caller must hold g.mu.
//
//nolint:unparam // the gate is read per cause; every caller today is an effect's loss
func (g *Game) loseGameLocked(p *Player, cause LossCause, source uuid.UUID) bool {
	return g.loseGameInBatchLocked(p, cause, source, nil)
}

// lossBatch is the players who lose of their own accord in one batch and
// why, so that one of them who goes out with their team before their turn
// in the batch keeps their own cause (teamLeavesWithLocked, #9351).
type lossBatch map[uuid.UUID]LossCause

// effectLossBatchLocked is the lossBatch of an effect that says each of
// `players` loses the game: those who can. Caller must hold g.mu.
func (g *Game) effectLossBatchLocked(players []*Player) lossBatch {
	if !g.teamsInPlayLocked() {
		return nil
	}
	batch := lossBatch{}
	for _, p := range players {
		if p != nil && !p.Eliminated && g.canLoseLocked(p, LossEffect) {
			batch[p.ID] = LossEffect
		}
	}
	return batch
}

// loseGameInBatchLocked is loseGameLocked for one loss of a batch.
//
// Caller must hold g.mu.
//
//nolint:unparam // as loseGameLocked
func (g *Game) loseGameInBatchLocked(p *Player, cause LossCause, source uuid.UUID, batch lossBatch) bool {
	if p == nil || p.Eliminated {
		return false
	}
	if cause != LossConcede && !g.canLoseLocked(p, cause) {
		return false
	}
	// #6096: "If you would lose the game, instead …" (CR 614.6).
	if g.replaceLossLocked(p, cause) {
		return false
	}
	return g.leaveGameAsLocked(p, departure{cause: cause, source: source, batch: batch})
}

// checkGameOverLocked runs after every batch of departures — an SBA
// pass, an effect loss, a concession — and ends the game when one
// player or none is left. Reports whether the game ended; the turn
// rotation runs only when it didn't.
//
//  1. No player left: a draw (CR 104.4a).
//  2. One player left: that player wins (CR 104.2a). NO GATE IS READ
//     HERE: CR 104.2a "overrides all effects that would preclude that
//     player from winning the game", so Abyssal Persecutor's
//     controller wins when the opponent it kept alive concedes.
//
// CR 104.3f's order is the batch's: every loss in the batch is applied
// before this runs, so a player who would be the last one standing in
// the same pass that makes them lose is a loser — a draw when everyone
// left loses at once, never a win.
//
// A game that has ended keeps its cursor where it was: its caller does
// not move play on. Ending the last turn would sweep marked damage and
// pull attackers out of combat on the board the game ended with, and
// begin a turn nobody takes.
//
// Caller must hold g.mu.
func (g *Game) checkGameOverLocked() bool {
	if g.State != StateActive {
		return g.State == StateEnded || g.State == StateBetweenGames
	}
	// S8-16: Team-Up!'s rule is read before the last-standing count,
	// so a four-seat game in which both of two opposite seats' neighbours
	// leave ends with both of them winning.
	if g.neighboursOutWinLocked() {
		return true
	}
	// ADR 0252 §3: at a Star table a player whose two enemies have
	// both left wins. Read before the last-standing count, which a Star
	// win always comes first to; CR 104.2a's still holds below it.
	if g.starEnemiesOutWinLocked() {
		return true
	}
	// CR 810.8a (ADR 0248 §4): the last team standing wins as a team.
	if g.lastTeamStandingLocked() {
		return true
	}
	var last *Player
	left := 0
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated {
			left++
			last = p
		}
	}
	switch left {
	case 0:
		g.endGameLocked(GameOutcome{Kind: OutcomeDraw, Cause: OutcomeCauseAllLost})
		return true
	case 1:
		g.endGameLocked(GameOutcome{Kind: OutcomeWin, Winner: last.ID, Cause: OutcomeCauseLastStanding})
		return true
	}
	return false
}

// endGameLocked ends the game with outcome `o`: the state flips to
// StateEnded, the outcome is recorded, and every open prompt is
// dropped so nothing is left asking a question over the game-over
// banner (ADR 0057 Decision 3). Emits EventGameOver.
//
// Idempotent on an ended game (the first outcome stands).
//
// Caller must hold g.mu.
func (g *Game) endGameLocked(o GameOutcome) {
	if g.State == StateEnded || g.State == StateBetweenGames {
		return
	}
	// CR 702.143f, CR 708.9, #658: all face-down cards are revealed as
	// the game ends. Before the state flips, so the reveal listeners
	// still see an active game.
	g.revealFaceDownAtGameEndLocked()
	// CR 702.106e (ADR 0227): and every face-down conspiracy.
	g.revealHiddenAgendasLocked(uuid.Nil, "hidden agenda revealed as the game ends")
	g.State = StateEnded
	// ADR 0121 §1: a departure during the opening roll can end the
	// game; the window ends with it.
	g.OpeningRoll = nil
	out := o
	g.Outcome = &out
	g.PendingChoices = nil
	g.PendingTriggers = nil
	g.DiscardPending = nil
	g.ActiveSeatLeftPending = false
	g.TurnChangePending = false
	g.EmitEvent(Event{
		Kind:   EventGameOver,
		Actor:  o.Winner,
		Source: o.Source,
		CardID: o.Source,
		Label:  o.Cause,
		// S8-16: several winners ride as their seats.
		Seats: o.WinnerSeatList(),
	})
	// ADR 0222 §3: at a table playing a match, the game that ended is
	// one of its games. The match is over with it, or the table goes
	// between games (StateBetweenGames) and this was not the end.
	g.matchGameEndedLocked(o)
}

// WinTheGameForEffect is CR 104.2b: an effect says `player` wins the
// game. It happens at once, during the resolution (the Jace, Wielder
// of Mysteries ruling: the −8 wins "before state-based actions would
// cause you to lose the game for trying to draw from an empty
// library"). Reports whether the game ended with this player as the
// winner. At a Two-Headed Giant table their teammate wins with them (CR
// 810.8a, #9350).
//
// A player who can't win (an opponent's Platinum Angel) doesn't, and
// nothing is remembered for later (CR 614.17a): EventWinPrevented is
// emitted — once per prevented win — and the game goes on.
//
// No-op, (false, nil), on a game that is not active and for a player
// who has already left: a departed player can't win (CR 104.5), and a
// second "win" in a game that already ended changes nothing.
//
// Card files call effects.WinTheGame, which turns a win into
// ErrStopResolution. Caller must hold g.mu (write).
func (g *Game) WinTheGameForEffect(playerID, source uuid.UUID) (bool, error) {
	if g.State != StateActive {
		return false, nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return false, ErrPlayerNotFound
	}
	if p.Eliminated {
		return false, nil
	}
	if gate, blocked := g.winGateLocked(p); blocked {
		g.EmitEvent(Event{
			Kind:   EventWinPrevented,
			Actor:  p.ID,
			Source: source,
			CardID: source,
			Target: gate,
		})
		return false, nil
	}
	// CR 801.14 (an Emperor table, ADR 0250 §11): under a limited range
	// of influence, "wins the game" makes that player's opponents within
	// their range lose instead.
	if g.RangeOfInfluenceLocked(p) > 0 {
		return g.rangedWinLocked([]*Player{p}, source), nil
	}
	return g.endGameWithWinnersLocked([]*Player{p}, source), nil
}

// rangedWinLocked is CR 801.14: an effect states that each of `winners`
// wins the game, so each of their opponents within their own range of
// influence loses the game instead, one batch (CR 104.3f). Each loss
// reads its own "can't lose" gate. A lost emperor takes their team with
// them (CR 809.5b, teamLeavesWithLocked), and the last team standing wins
// as usual. Reports whether the game ended.
//
// Caller must hold g.mu (write).
func (g *Game) rangedWinLocked(winners []*Player, source uuid.UUID) bool {
	var losers []*Player
	for _, o := range g.Seats {
		if o != nil && !o.Eliminated && slices.ContainsFunc(winners, func(p *Player) bool {
			return g.IsOpponent(p.ID, o.ID) && g.WithinInfluenceLocked(p.ID, o.ID)
		}) {
			losers = append(losers, o)
		}
	}
	left := false
	batch := g.effectLossBatchLocked(losers)
	for _, o := range losers {
		if g.loseGameInBatchLocked(o, LossEffect, source, batch) {
			left = true
		}
	}
	if !left {
		return false
	}
	// As LoseTheGameForEffect: with the active seat gone (a loser, or a
	// teammate of a lost emperor) the rotation waits for the next SBA
	// pass, which nothing still resolving may run.
	if a := g.playerByIDLocked(g.activeSeatIDLocked()); a != nil && a.Eliminated {
		g.ActiveSeatLeftPending = true
		return false
	}
	g.settleDeparturesLocked()
	return g.State != StateActive
}

// LoseTheGameForEffect is CR 104.3e: an effect says `player` loses the
// game — the Pact cycle's unpaid debt, Strixhaven Stadium, Final
// Fortune's end step. Reports whether the player lost.
//
// IMMEDIATE, not deferred to the next state-based action check: CR
// 104.3e has no SBA clause, unlike the four losses in CR 104.3b–d/j.
// The player is Eliminated, and their stack items, prompts and objects
// are gone (leaveGameLocked, CR 800.4a), before this returns.
//
// A player who can't lose (Platinum Angel) doesn't, and nothing is
// remembered for later (CR 614.17a) — the gate is read now, while the
// effect happens, not at a later check it might no longer exist for.
//
// What happens next depends on who left (ADR 0057 Decision 3):
//
//   - Not the active player: the game-over check and the rotation's
//     priority branch run now.
//   - The active player: both are DEFERRED to the next SBA loss pass
//     (Game.ActiveSeatLeftPending), because with the active seat gone
//     the rotation ends the turn and begins the next one, and none of
//     that may run inside a callback that is still resolving (ADR 0059
//     Decision 6).
//
// Card files call effects.LoseTheGame, which turns a loss by the
// resolving item's own controller, or a game that ended, into
// ErrStopResolution. Caller must hold g.mu (write).
func (g *Game) LoseTheGameForEffect(playerID, source uuid.UUID) (bool, error) {
	if g.State != StateActive {
		return false, nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return false, ErrPlayerNotFound
	}
	if !g.loseGameLocked(p, LossEffect, source) {
		return false, nil
	}
	if g.activeSeatIDLocked() == p.ID {
		g.ActiveSeatLeftPending = true
		return true, nil
	}
	g.settleDeparturesLocked()
	return true, nil
}

// Result returns the game's outcome under the read lock: nil while the
// game is active, and nil for a game ended by End() with no result (an
// abandoned table). The copy is the caller's.
func (g *Game) Result() *GameOutcome {
	g.mu.RLock()
	defer g.mu.RUnlock()
	if g.Outcome == nil {
		return nil
	}
	out := *g.Outcome
	return &out
}
