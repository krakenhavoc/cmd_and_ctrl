package game

import (
	"slices"

	"github.com/google/uuid"
)

// team_chosen_attack.go is "you choose which creatures attack this turn"
// (Master Warcraft, declaration_control.go) under shared team turns (#9440).
//
// The active team has one combined attack (CR 805.10b), so the declarer
// chooses the attackers of every player on it. Then each player says what
// their own creatures attack and pays for them, which is what a controller
// decides (the Master Warcraft ruling, CR 508.1b, 508.1g-j).
//
// Both halves run player by player, the active seat first, and skip a
// player with nothing to decide. The player whose part is open holds
// priority, as when a team declares for itself (team_attack_declaration.go):
//
//	declarer's half   seat 0, then seat 1   the declarer decides as each
//	targets half      seat 0, then seat 1   each decides for themselves
//
// The declarer may be on the active team. Their own creatures are theirs
// all along, so they may exert and enlist while choosing, and have a
// targets part only if an attack costs something.
//
// A declined cost sends the choice back to the declarer (the Odric
// ruling). It goes back to the first player, unless a player has already
// paid: a paid part stands, so nobody pays twice or needs a refund.

// AttackHandoffPart is one player's finished targets part.
type AttackHandoffPart struct {
	Player uuid.UUID `json:"player"`
	// Paid says that attacking cost them something.
	Paid bool `json:"paid,omitempty"`
}

func (h *AttackHandoff) settled(p uuid.UUID) bool {
	return slices.ContainsFunc(h.Settled, func(s AttackHandoffPart) bool { return s.Player == p })
}

// attackingPlayersLocked is the players whose attack this is, the active
// seat first: the active player or, under shared team turns, their team.
//
// Caller must hold g.mu.
func (g *Game) attackingPlayersLocked() []uuid.UUID {
	var out []uuid.UUID
	if id := g.activeSeatIDLocked(); id != uuid.Nil && g.playerInGameLocked(id) {
		out = append(out, id)
	}
	if g.sharedTeamLocked() {
		for _, p := range g.activeTeammatesLocked() {
			if g.playerInGameLocked(p.ID) {
				out = append(out, p.ID)
			}
		}
	}
	return out
}

// choosesOwnAttackersLocked reports whether p is the declarer making their
// own part of the declarer's half, where the costs are theirs too.
//
// Caller must hold g.mu.
func (g *Game) choosesOwnAttackersLocked(p uuid.UUID) bool {
	if !g.attackDeclarerPhaseLiveLocked() {
		return false
	}
	r, ok := g.declarationRecordLocked(true)
	return ok && r.Declarer == p
}

// attackPartNotOpenLocked reports whether a chosen team attack is open at
// another player's part than p's, so p's creatures can't be declared,
// pointed elsewhere or taken back now.
//
// Caller must hold g.mu.
func (g *Game) attackPartNotOpenLocked(p uuid.UUID) bool {
	return g.sharedTeamLocked() && g.attackHandoffOpenLocked() && p != g.attackDeclaringPlayerLocked()
}

// beginTeamChosenAttackLocked opens the declarer's half at the first player
// who could attack, or ends the declaration when nobody could.
//
// Caller must hold g.mu in write mode, with fresh layers.
func (g *Game) beginTeamChosenAttackLocked() {
	for _, p := range g.attackingPlayersLocked() {
		if g.hasAttackToDeclareLocked(p) {
			g.Turn.PriorityHolder = seatOfPlayerLocked(g, p)
			return
		}
	}
	_, _ = g.finishDeclarerAttacksLocked()
}

// finishTeamDeclarerPartLocked ends the declarer's part for the declaring
// player: on to the next player whose attackers are still to be chosen, or
// to the targets half. The requirements have been judged.
//
// Caller must hold g.mu in write mode, with fresh layers.
func (g *Game) finishTeamDeclarerPartLocked(h AttackHandoff) (handled bool, err error) {
	p := g.attackDeclaringPlayerLocked()
	if err := g.attackParityCheckpointLocked(p); err != nil {
		return true, err
	}
	h.Stage = AttackHandoffDeclarer
	if next := g.nextDeclarerPartLocked(&h, p); next != uuid.Nil {
		g.setAttackHandoffLocked(h)
		g.Turn.PriorityHolder = seatOfPlayerLocked(g, next)
		return true, nil
	}
	// CR 508.1c: the whole group is chosen, so a creature that can't attack
	// alone has its company or leaves the attack now, before anyone pays.
	if err := g.attackAloneCheckpointLocked(); err != nil {
		return true, err
	}
	none := true
	for _, q := range g.attackingPlayersLocked() {
		none = none && len(g.stagedAttackersOfLocked(q)) == 0
	}
	if none {
		h.Stage = AttackHandoffChosen
		g.setAttackHandoffLocked(h)
		g.markAttackDeclarationJudgedLocked()
		g.grantPriorityLocked(g.Turn.ActiveSeat)
		return true, nil
	}
	return g.openTargetsPartLocked(h), nil
}

// nextDeclarerPartLocked is the player after p whose attackers the declarer
// has still to choose, or uuid.Nil. A player who has paid is done.
//
// Caller must hold g.mu, with fresh layers.
func (g *Game) nextDeclarerPartLocked(h *AttackHandoff, p uuid.UUID) uuid.UUID {
	players := g.attackingPlayersLocked()
	for _, q := range players[slices.Index(players, p)+1:] {
		if !h.settled(q) && (g.hasAttackToDeclareLocked(q) || len(g.stagedAttackersOfLocked(q)) > 0) {
			return q
		}
	}
	return uuid.Nil
}

// nextAttackersToChooseLocked is whose attackers the declarer chooses
// after this part, or uuid.Nil when it is the last. Caller must hold g.mu,
// with fresh layers.
func (g *Game) nextAttackersToChooseLocked() uuid.UUID {
	if !g.sharedTeamLocked() || g.AttackHandoff == nil || !g.attackDeclarerPhaseLiveLocked() {
		return uuid.Nil
	}
	return g.nextDeclarerPartLocked(g.AttackHandoff, g.attackDeclaringPlayerLocked())
}

// openTargetsPartLocked opens the targets half at the first player who still
// owes it, or finishes the declaration when nobody does. Reports whether a
// player owes it.
//
// Caller must hold g.mu in write mode, with fresh layers.
func (g *Game) openTargetsPartLocked(h AttackHandoff) bool {
	h.Settled = slices.Clone(h.Settled)
	for _, p := range g.attackingPlayersLocked() {
		staged := g.stagedAttackersOfLocked(p)
		if len(staged) == 0 || h.settled(p) {
			continue
		}
		if p == h.Declarer {
			decls := make([]AttackDeclaration, 0, len(staged))
			for _, c := range staged {
				decls = append(decls, AttackDeclaration{Attacker: c.InstanceID, Target: c.AttackingTarget})
			}
			if g.priceAttackDeclarationLocked(decls).IsFree() {
				h.Settled = append(h.Settled, AttackHandoffPart{Player: p})
				continue
			}
		}
		h.Stage = AttackHandoffTargets
		g.setAttackHandoffLocked(h)
		g.Turn.PriorityHolder = seatOfPlayerLocked(g, p)
		return true
	}
	h.Stage = AttackHandoffChosen
	g.setAttackHandoffLocked(h)
	return false
}

// settleTeamTargetsPartLocked records that the declaring player's targets
// part is done, and opens the next. Reports whether another player owes one.
//
// Caller must hold g.mu in write mode, with fresh layers.
func (g *Game) settleTeamTargetsPartLocked(paid bool) bool {
	h := *g.AttackHandoff
	if p := g.attackDeclaringPlayerLocked(); !h.settled(p) {
		h.Settled = append(slices.Clone(h.Settled), AttackHandoffPart{Player: p, Paid: paid})
	}
	return g.openTargetsPartLocked(h)
}

// reopenTeamChosenAttackLocked sends the choice back to the declarer after a
// declined cost: at the first player who has not paid.
//
// Caller must hold g.mu in write mode.
func (g *Game) reopenTeamChosenAttackLocked(h *AttackHandoff) {
	h.Settled = slices.DeleteFunc(slices.Clone(h.Settled), func(s AttackHandoffPart) bool { return !s.Paid })
	for _, p := range g.attackingPlayersLocked() {
		if h.settled(p) {
			continue
		}
		// An exert or enlist chosen for the attack taken back goes with it.
		for _, c := range g.stagedAttackersOfLocked(p) {
			c.ExertOnAttack, c.EnlistOnAttack = false, uuid.Nil
		}
	}
	for _, p := range g.attackingPlayersLocked() {
		if !h.settled(p) {
			g.Turn.PriorityHolder = seatOfPlayerLocked(g, p)
			return
		}
	}
}
