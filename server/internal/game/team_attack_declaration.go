package game

import "github.com/google/uuid"

// team_attack_declaration.go is the active team's one combined attack
// under shared team turns (ADR 0248 §7, #8618, #9339):
//
//	805.10b As the declare attackers step begins, the active team
//	        declares attackers. ... The active team has one combined
//	        attack, and that set of attacking creatures must be legal as
//	        a whole. See rule 508.1.
//	508.2b  Any abilities that triggered on attackers being declared ...
//	        are put onto the stack before the active player gets
//	        priority.
//
// The two players declare in turn. The active seat stages its attackers,
// and its pass hands the declaration to its teammate, whichever way the
// turn order runs. The teammate's bulk declare_attackers or their pass
// ends it, and only then is anything announced: "attacks alone" and every
// count of attackers read both players' creatures, and all the triggers
// go on the stack together.
//
// The active seat then gets priority with the whole attack on the table
// (CR 508.2, #9438), triggers or not. The pass that handed the declaration
// over doesn't count: nothing was attacking yet. When neither player
// attacks it does count, because the board is the one the active seat
// passed on (CR 117.4), and asking again would offer the attack again.
//
// Until then the lock-in is held (attackDeclarationHeldLocked). Nothing is
// stored for it: who is still to declare follows from the priority holder
// and the board, so a restore point or an undo half-way resumes there. A
// teammate with no attack to make isn't waited for.
//
// Every question here answers "no" at a free-for-all or Emperor table.

// attackDeclarationEndsOnPassLocked reports whether the priority
// holder's pass in declare_attackers is the one that ends the attack
// declaration, so the checkpoint and the lock-in run on it (#1571,
// #3622). At a table without shared turns that is the active player's
// pass. Under shared team turns it is the pass of an active-team player
// that does not hand the declaration on: the teammate's after the active
// seat's, or the active seat's when no teammate has an attack to make.
//
// Caller must hold g.mu, with layers fresh under shared team turns.
func (g *Game) attackDeclarationEndsOnPassLocked() bool {
	if g.Turn.PriorityHolder == g.Turn.ActiveSeat {
		return !g.attackDeclarationHandsToTeammateLocked()
	}
	return g.teammateDeclaringAttackersLocked() != uuid.Nil
}

// attackDeclarationHandsToTeammateLocked reports whether the priority
// holder's pass in declare_attackers hands the open attack declaration
// to a teammate rather than ending it (CR 805.10b).
//
// Caller must hold g.mu, with layers fresh under shared team turns.
func (g *Game) attackDeclarationHandsToTeammateLocked() bool {
	return g.attackDeclarationNextSeatLocked() >= 0
}

// attackDeclarationNextSeatLocked is the seat the active seat's pass
// hands the open attack declaration to: a teammate who could attack, or
// -1. It is found by team and not by walking the turn order, which leads
// to an opponent first when the order is reversed (CR 805.5: the team has
// priority, not the player).
//
// Not under a declaration another player chose, whose parts are handed on
// by team_chosen_attack.go; and not once this combat's
// declaration has been judged, so a team that attacks with nothing passes
// on to the other team.
//
// Caller must hold g.mu, with layers fresh. Reads only.
func (g *Game) attackDeclarationNextSeatLocked() int {
	if !g.teamAttackOpenLocked() || g.Turn.PriorityHolder != g.Turn.ActiveSeat {
		return -1
	}
	for i, p := range g.Seats {
		if i != g.Turn.ActiveSeat && p != nil && !p.Eliminated &&
			g.IsActiveTeamPlayerLocked(p.ID) && g.hasAttackToDeclareLocked(p.ID) {
			return i
		}
	}
	return -1
}

// teamAttackOpenLocked reports whether a team's combined attack
// declaration is being made: shared team turns, the declare attackers
// step, and the checkpoint not yet passed.
//
// Caller must hold g.mu.
func (g *Game) teamAttackOpenLocked() bool {
	return g.sharedTeamLocked() && g.Turn.Step == StepDeclareAttackers && !g.attacksDeclared &&
		g.AttackHandoff == nil && !g.attackDeclarerPhaseLiveLocked()
}

// teammateDeclaringAttackersLocked is the active seat's teammate while
// they hold priority in declare_attackers under shared team turns, which
// is when the declaration is theirs to finish; uuid.Nil otherwise.
//
// Caller must hold g.mu.
func (g *Game) teammateDeclaringAttackersLocked() uuid.UUID {
	h := g.Turn.PriorityHolder
	if !g.sharedTeamLocked() || g.Turn.Step != StepDeclareAttackers || h == g.Turn.ActiveSeat ||
		h < 0 || h >= len(g.Seats) || g.Seats[h] == nil || !g.IsActiveTeamPlayerLocked(g.Seats[h].ID) {
		return uuid.Nil
	}
	return g.Seats[h].ID
}

// TeamAttackDeclaredForEffect reports whether, under shared team turns, the
// active team's combined attack is declared and announced, so neither
// player adds to it or takes from it any more (#9438). For the view.
//
// Caller must hold g.mu (read is enough).
func (g *Game) TeamAttackDeclaredForEffect() bool {
	return g.sharedTeamLocked() && g.Turn.Step == StepDeclareAttackers && g.attackDeclarationOverLocked()
}

// attackDeclaringPlayerLocked is the player whose attack declaration is
// being made, whose requirements and restrictions are judged now: the
// active player or, once the active seat has handed on, its teammate.
//
// Caller must hold g.mu.
func (g *Game) attackDeclaringPlayerLocked() uuid.UUID {
	if p := g.teammateDeclaringAttackersLocked(); p != uuid.Nil {
		return p
	}
	return g.activePlayerIDLocked()
}

// AttackDeclaringPlayerForEffect is attackDeclaringPlayerLocked for the
// view. Caller must hold g.mu (read is enough).
func (g *Game) AttackDeclaringPlayerForEffect() uuid.UUID { return g.attackDeclaringPlayerLocked() }

// attackCheckpointPlayersLocked is whose declarations the checkpoint
// judges: the declaring player's, and with the active seat's (which ends
// the declaration only when no teammate has an attack to make, or when the
// step is skipped) each teammate's too.
//
// Caller must hold g.mu.
func (g *Game) attackCheckpointPlayersLocked() []uuid.UUID {
	if p := g.teammateDeclaringAttackersLocked(); p != uuid.Nil {
		return []uuid.UUID{p}
	}
	out := []uuid.UUID{g.activePlayerIDLocked()}
	for _, q := range g.activeTeammatesLocked() {
		out = append(out, q.ID)
	}
	return out
}

// attackHalfDoneLocked reports whether `player`'s part of a team's open
// attack declaration is over: they handed it to their teammate, who is
// declaring now. They add, move and take back nothing after that, because
// their requirements were judged at their pass.
//
// Caller must hold g.mu.
func (g *Game) attackHalfDoneLocked(player uuid.UUID) bool {
	p := g.teammateDeclaringAttackersLocked()
	return p != uuid.Nil && p != player && g.teamAttackOpenLocked() && g.IsActiveTeamPlayerLocked(player)
}

// attackDeclarationHeldLocked reports whether the staged attacks wait for
// a player on the active team who is still to declare (CR 805.10b), so a
// priority boundary announces nothing yet:
//
//   - while the active seat has priority, its teammate, if they have an
//     attack to make, and the active seat itself, if only its teammate has
//     staged anything;
//   - while the teammate has priority, that teammate until they have
//     staged an attacker, and until what they staged could be accepted.
//
// Caller must hold g.mu, with layers fresh. Reads only.
func (g *Game) attackDeclarationHeldLocked() bool {
	if !g.teamAttackOpenLocked() || g.combatHadAttackers {
		return false
	}
	p := g.attackDeclaringPlayerLocked()
	mate := g.teammateDeclaringAttackersLocked() != uuid.Nil
	if !mate {
		if g.Turn.PriorityHolder != g.Turn.ActiveSeat {
			return false
		}
		if g.attackDeclarationNextSeatLocked() >= 0 {
			return true
		}
	}
	if g.ownAttackersIn(p, g.currentAttackAssignmentLocked()) == 0 {
		return g.hasAttackToDeclareLocked(p)
	}
	return mate && g.attackCheckpointRefusalLocked() != nil
}

// hasAttackToDeclareLocked reports whether `player` controls a creature
// that could be declared as an attacker beside the attacks there are now:
// eligible, with a target it may attack that no count limit refuses. A
// tax counts as payable, since the player may choose to pay it, unless
// they have declined it this combat.
//
// Caller must hold g.mu, with layers fresh. Reads only.
func (g *Game) hasAttackToDeclareLocked(player uuid.UUID) bool {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !AttackerEligible(c, player) || g.attackDeclinedLocked(c.InstanceID) {
			continue
		}
		for _, t := range g.AttackTargetsForAttackerForEffect(c) {
			if g.attackLimitRefusalLocked([]AttackDeclaration{{Attacker: c.InstanceID, Target: t.ID}}) == nil {
				return true
			}
		}
	}
	return false
}

// handAttackDeclarationLocked is the active seat's pass while a teammate
// is still to declare: its own requirements and restrictions are judged,
// and the teammate gets priority. "Can't attack alone" waits for the
// teammate, whose creature may be the company it needs (CR 506.5, 805.10b).
//
// Caller must hold g.mu in write mode, with layers fresh.
func (g *Game) handAttackDeclarationLocked(next int) error {
	ap := g.activePlayerIDLocked()
	if e := g.attackRequirementsUnmetForLocked(ap); e != nil {
		return e
	}
	if err := g.attackParityCheckpointLocked(ap); err != nil {
		return err
	}
	g.notePassLocked(g.Turn.PriorityHolder)
	g.Turn.PriorityHolder = next
	return nil
}

// reopenTeamAttackLocked runs as an attacker is staged under shared team
// turns. A team that declared nothing may still attack after something
// resolves in the step, as a player may at any table; that is a new
// declaration, for both players, and is judged as one.
//
// Caller must hold g.mu in write mode.
func (g *Game) reopenTeamAttackLocked() {
	if g.sharedTeamLocked() && !g.combatHadAttackers && g.AttackHandoff == nil {
		g.attacksDeclared = false
	}
}
