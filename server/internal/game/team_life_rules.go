package game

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
