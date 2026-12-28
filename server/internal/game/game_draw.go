package game

import "github.com/google/uuid"

// game_draw.go — "the game is a draw" from an effect (#6198; CR 104.4c:
// "An effect may state that the game is a draw"), and "the player with
// the highest life total wins the game. If two or more players are tied
// for highest life total, the game is a draw" (Celestial Convergence).

// DrawTheGameForEffect is CR 104.4c: an effect states that the game is
// a draw. The game ends at once for every player still in it, as a draw
// (OutcomeCauseDrawEffect, Source the effect's source). A draw is no
// player's win and no player's loss, so neither a "can't win" nor a
// "can't lose" gate (Platinum Angel) stops it. Reports whether the game
// ended; a game that is not active is left alone.
//
// Card files call effects.DrawTheGame, which turns the end into
// ErrStopResolution. Caller must hold g.mu (write).
func (g *Game) DrawTheGameForEffect(source uuid.UUID) bool {
	if g.State != StateActive {
		return false
	}
	// CR 801.15 (an Emperor table, ADR 0250 §11): under a limited range
	// the draw is for the effect's controller and the players in range.
	if ctrl := g.drawControllerLocked(source); ctrl != uuid.Nil && g.emperorInPlayLocked() {
		return g.rangedDrawLocked(ctrl, source)
	}
	g.endGameLocked(GameOutcome{Kind: OutcomeDraw, Cause: OutcomeCauseDrawEffect, Source: source})
	return true
}

// HighestLifeWinsOrDrawForEffect is Celestial Convergence's "the player
// with the highest life total wins the game. If two or more players are
// tied for highest life total, the game is a draw." Only players still
// in the game are compared (CR 800.4a). A single leader wins through
// WinTheGameForEffect, so a "can't win" gate holds and the game goes on
// (CR 614.17a); a tie draws the game. Reports whether the game ended.
//
// Caller must hold g.mu (write).
func (g *Game) HighestLifeWinsOrDrawForEffect(source uuid.UUID) (bool, error) {
	if g.State != StateActive {
		return false, nil
	}
	var leader *Player
	tied := false
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		switch {
		case leader == nil || p.Life > leader.Life:
			leader, tied = p, false
		case p.Life == leader.Life:
			tied = true
		}
	}
	if leader == nil {
		return false, nil
	}
	if tied {
		return g.DrawTheGameForEffect(source), nil
	}
	return g.WinTheGameForEffect(leader.ID, source)
}

// drawControllerLocked is who controls the effect that says the game is
// a draw: the controller of the resolving spell or ability, or else of
// the source object. uuid.Nil when neither is known, or for a plane or
// phenomenon, which is exempt from a limited range (CR 801.18).
//
// Caller must hold g.mu.
func (g *Game) drawControllerLocked(source uuid.UUID) uuid.UUID {
	if g.planarCardLocked(source) != nil {
		return uuid.Nil
	}
	if ctrl := g.resolvingControllerLocked(); ctrl != uuid.Nil {
		return ctrl
	}
	c, zone := g.findCardAndZoneLocked(source)
	if c == nil {
		return uuid.Nil
	}
	if (zone == ZoneBattlefield || zone == ZoneStack) && c.Controller != uuid.Nil {
		return c.Controller
	}
	return c.Owner
}

// rangedDrawLocked is CR 801.15: the game is a draw for `ctrl` and
// every player within ctrl's range of influence. See rangedDrawForLocked.
//
// Caller must hold g.mu (write).
func (g *Game) rangedDrawLocked(ctrl, source uuid.UUID) bool {
	return g.rangedDrawForLocked([]uuid.UUID{ctrl}, source)
}

// rangedDrawForLocked is CR 801.15 and 801.16: the game is a draw for
// each player in `ctrls` and every player within the range of influence
// of any of them. They leave the game (LeftInADraw), and the remaining
// players continue. An emperor's draw is their team's (CR 809.5c), which
// teamLeavesWithLocked carries out with the same cause. When the draw
// covers everyone still in the game, the game ends in a draw as at any
// other table. Reports whether the game ended.
//
// Caller must hold g.mu (write).
func (g *Game) rangedDrawForLocked(ctrls []uuid.UUID, source uuid.UUID) bool {
	reached := func(id uuid.UUID) bool {
		for _, c := range ctrls {
			if g.WithinInfluenceLocked(c, id) {
				return true
			}
		}
		return false
	}
	var drawn []*Player
	rest := 0
	for _, p := range g.Seats {
		if p == nil || p.Eliminated {
			continue
		}
		if reached(p.ID) {
			drawn = append(drawn, p)
		} else {
			rest++
		}
	}
	if rest == 0 || len(drawn) == 0 {
		g.endGameLocked(GameOutcome{Kind: OutcomeDraw, Cause: OutcomeCauseDrawEffect, Source: source})
		return true
	}
	doneLeaving := g.beginLeavingTogetherLocked(drawn...)
	for _, p := range drawn {
		g.leaveGameLocked(p, LeftInADraw, source)
	}
	doneLeaving()
	if g.State != StateActive {
		return true
	}
	// As rangedWinLocked: with the active seat gone the rotation waits for
	// the next SBA pass, which nothing still resolving may run.
	if a := g.playerByIDLocked(g.activeSeatIDLocked()); a != nil && a.Eliminated {
		g.ActiveSeatLeftPending = true
		return false
	}
	g.settleDeparturesLocked()
	return g.State != StateActive
}
