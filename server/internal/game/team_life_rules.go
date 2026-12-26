package game

import (
	"fmt"

	"github.com/google/uuid"
)

// team_life_rules.go: CR 810.9g and 810.9h, the "can't gain life" and
// "can't lose life" rules of Two-Headed Giant (ADR 0248 slice 5).
//
// CR 810.9g: "If an effect says that a player can't gain life, no player
// on that player's team can gain life."
// CR 810.9h: "If an effect says that a player can't lose life, no player
// on that player's team can lose life or pay any amount of life other
// than 0."
//
// Each reader below is the one door its rule is asked through
// (lifeChangeForbiddenLocked, the damage tail, CanPayLifeLocked, the
// "instead" life path), so covering the team there covers every caller.
// The per-player statements themselves are unchanged: each reader's own
// half (the *OwnLocked twin) still answers for one player, and this file
// asks it for the player and for each teammate. At a table without teams
// TeammatesLocked is nil and nothing changes.

// teamCoveredLocked reports whether own covers p or, at a team table, any
// of p's teammates (CR 810.9g, 810.9h). Caller must hold g.mu.
func (g *Game) teamCoveredLocked(p *Player, own func(*Player) bool) bool {
	if p == nil {
		return false
	}
	if own(p) {
		return true
	}
	for _, q := range g.TeammatesLocked(p) {
		if own(q) {
			return true
		}
	}
	return false
}

// playerCantGainLifeLocked is THE reader: may this player gain life right
// now? A nil or eliminated player is not covered (the life tail reports
// its absence on its own). At a Two-Headed Giant table a teammate's
// "can't gain life" covers p too (CR 810.9g).
//
// Caller must hold g.mu (read or write). Reads only.
func (g *Game) playerCantGainLifeLocked(p *Player) bool {
	return g.teamCoveredLocked(p, g.playerCantGainLifeOwnLocked)
}

// playerCantLoseLifeLocked reports whether p can't lose life right now
// (ModCantLoseLife), p's own or, at a team table, a teammate's (CR
// 810.9h).
//
// Caller must hold g.mu (read or write).
func (g *Game) playerCantLoseLifeLocked(p *Player) bool {
	return g.teamCoveredLocked(p, g.playerCantLoseLifeOwnLocked)
}

// playerLifeLossLockedLocked reports whether a live stored "can't lose
// life" statement binds p or, at a team table, a teammate (CR 810.9h).
// Caller must hold g.mu.
func (g *Game) playerLifeLossLockedLocked(p *Player) bool {
	return g.teamCoveredLocked(p, g.playerLifeLossLockedOwnLocked)
}

// JointLifePayment is one player's share of a life payment that several
// players make for one cost or effect at the same time.
type JointLifePayment struct {
	Player uuid.UUID
	Amount int
}

// CanPayLifeTogetherLocked reports whether every payment in pays can be
// made together, for one cost or effect. Each player must be able to pay
// their own share (CanPayLifeLocked: CR 119.4, 119.8, 810.9h). At a
// Two-Headed Giant table the shares of one team's members also add up to
// no more than the team's life total (CR 119.4a, 810.9b: "the total
// amount of life they pay may not exceed their team's life total"). A
// share of 0 or less is no payment and always allowed (CR 119.4b).
//
// One player paying alone needs nothing more: every member's Life is
// the team's total (syncTeamTotalsLocked), so CanPayLifeLocked already
// reads CR 119.4a for them. Payments made one after another ("starting
// with you, each player may pay") need nothing more either: the sync
// runs after each one, so the next player's check reads what is left.
// This is the door for payments the players choose before any is made.
//
// Caller must hold g.mu (read or write).
func (g *Game) CanPayLifeTogetherLocked(pays []JointLifePayment) bool {
	byTeam := map[int]int{}
	for _, pay := range pays {
		if pay.Amount <= 0 {
			continue
		}
		p := g.playerByIDLocked(pay.Player)
		if !g.CanPayLifeLocked(p, pay.Amount) {
			return false
		}
		if p.Team != 0 && g.teamsInPlayLocked() {
			byTeam[p.Team] += pay.Amount
		}
	}
	for team, total := range byTeam {
		if total > g.teamLifeLocked(team) {
			return false
		}
	}
	return true
}

// PayLifeTogetherForEffect makes a joint life payment: it refuses the
// whole of it with ErrInvalidParam unless CanPayLifeTogetherLocked
// allows it, then pays each share in the order given (CR 810.9b).
//
// Caller must hold g.mu in write mode.
func (g *Game) PayLifeTogetherForEffect(source uuid.UUID, pays []JointLifePayment) error {
	if !g.CanPayLifeTogetherLocked(pays) {
		return fmt.Errorf("%w: the team can't pay that much life together (CR 810.9b)", ErrInvalidParam)
	}
	for _, pay := range pays {
		if err := g.payLifeAsCostLocked(source, pay.Player, pay.Amount); err != nil {
			return err
		}
	}
	return nil
}

// teamLifeLocked is team's shared life total (CR 810.4), as the last
// sync left it; every life change runs the sync, so it is current.
//
// Caller must hold g.mu.
func (g *Game) teamLifeLocked(team int) int {
	for _, t := range g.Teams {
		if t.ID == team {
			return t.Life
		}
	}
	return 0
}
