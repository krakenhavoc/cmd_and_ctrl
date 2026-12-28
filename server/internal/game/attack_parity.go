package game

import (
	"errors"

	"github.com/google/uuid"
)

// attack_parity.go — S82 seam S11-07: "You can't attack with an odd number
// of creatures" (Rule with an Even Hand, a face-up conspiracy), and the verb
// that takes back one staged attacker.
//
// THE RULE. CR 508.1c: "The active player checks each creature they control
// to see whether it's affected by any restrictions (effects that say a
// creature can't attack, or that it can't attack unless some condition is
// met). If any restrictions are being disobeyed, the declaration of
// attackers is illegal." The parity rule is a restriction on the whole
// declaration, like "can't attack alone" (attack_not_alone.go): nothing
// forbids any one creature, and zero attackers is even. It is judged where
// the declaration is finished, at the CR 508.1 checkpoint
// (attackCheckpointLocked), and the legal-move enumerator withholds the
// pass while it would be refused. CR 508.1d: requirements are obeyed as far
// as possible without breaking it, so the requirement reach
// (attackRequirementReachLocked) counts a best completion only when it can
// end even (reachWithEvenNumberLocked).
//
// THE VERB. The engine stages a declaration one creature at a time
// (DeclareAttacker), and a staged creature could only leave it through the
// sandbox's clear_combat or an undo. A player whose staged declaration is
// odd needs to take one creature back: UndeclareAttacker does that, before
// the declaration is locked in, for a creature whose declaration has not
// been announced. It undoes what the staging did: the CR 508.1f tap (when
// the declaration tapped it), the staged exert and enlist choices, its band
// and its defender. A creature whose CR 508.1h attack tax was paid as it
// was staged is not taken back by the verb (the payment is not refunded):
// undo or clear_combat still is.
//
// Data, not a func: the rule is a bool on the conspiracy's catalog row
// (CardDef.CantAttackWithOddNumber), read from its owner's command zone.

// ErrAttackTaxPaidCantUndeclare is UndeclareAttacker's refusal of a creature
// whose attack tax was already paid.
var ErrAttackTaxPaidCantUndeclare = errors.New("game: that attacker's attack tax is paid; undo the declaration instead")

// attackParitySourceLocked is a face-up conspiracy of `ap` saying "You
// can't attack with an odd number of creatures", or nil.
//
// Caller must hold g.mu (read is enough).
func (g *Game) attackParitySourceLocked(ap uuid.UUID) *Card {
	p := g.playerByIDLocked(ap)
	if p == nil || p.Emblems == nil || CatalogLookup == nil {
		return nil
	}
	for i := range p.Emblems.Cards {
		c := &p.Emblems.Cards[i]
		if !IsConspiracy(*c) || c.FaceDown {
			continue
		}
		if d := catalogDef(catalogAbilityKeyOf(c)); d != nil && d.CantAttackWithOddNumber {
			return c
		}
	}
	return nil
}

// ownAttackersIn counts the attacks in `assign` by creatures `ap` controls.
func (g *Game) ownAttackersIn(ap uuid.UUID, assign map[uuid.UUID]uuid.UUID) int {
	n := 0
	for id, t := range assign {
		if t == uuid.Nil {
			continue
		}
		if c := findBattlefieldCard(g, id); c != nil && c.Controller == ap {
			n++
		}
	}
	return n
}

// attackParityUnmetLocked is the checkpoint's question: the refusal while
// `ap`'s staged declaration is an odd number of creatures
// under the rule and the player can still make it even (take back a staged
// attacker whose declaration was not announced, or add a free one). When
// they can't (every attacker was announced at a priority boundary inside
// the step, and no creature can join), the second result is the attacker
// the checkpoint takes out instead, the last of theirs in battlefield order.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) attackParityUnmetLocked(ap uuid.UUID) (*AttackLimitError, uuid.UUID) {
	if g.attackRequirementsJudgedLocked() {
		return nil, uuid.Nil
	}
	src := g.attackParitySourceLocked(ap)
	if src == nil {
		return nil, uuid.Nil
	}
	assign := g.currentAttackAssignmentLocked()
	if g.ownAttackersIn(ap, assign)%2 == 0 {
		return nil, uuid.Nil
	}
	fixable := len(g.attackCompanionsLocked(ap, assign, true, true)) > 0
	last := uuid.Nil
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != ap || c.AttackingTarget == uuid.Nil {
			continue
		}
		last = c.InstanceID
		if !g.announcedAttacks[c.InstanceID] {
			fixable = true
		}
	}
	if !fixable {
		return nil, last
	}
	return &AttackLimitError{EvenNumber: true, Source: src.InstanceID, SourceName: src.Name}, uuid.Nil
}

// attackParityCheckpointLocked is the checkpoint's half: refuses an odd
// declaration the player can still make even; otherwise takes the one
// attacker out and untaps it (its tap was the illegal declaration's, CR
// 508.1f), as the "can't attack alone" checkpoint does.
//
// Caller must hold g.mu in write mode with fresh layers.
func (g *Game) attackParityCheckpointLocked(ap uuid.UUID) error {
	e, drop := g.attackParityUnmetLocked(ap)
	if e != nil {
		return e
	}
	if c := findBattlefieldCard(g, drop); c != nil {
		untap := c.Tapped && g.attackTapsLocked(c)
		g.removeFromCombatLocked(c)
		if untap {
			g.setAttackTapLocked(c, false)
		}
	}
	return nil
}

// AttackParityUnmetForEffect is attackParityUnmetLocked's refusal for the
// legal-move enumerator, which withholds the active player's pass while it
// is non-nil and offers the undeclare moves instead.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) AttackParityUnmetForEffect() *AttackLimitError {
	e, _ := g.attackParityUnmetLocked(g.attackDeclaringPlayerLocked())
	return e
}

// reachWithEvenNumberLocked corrects a CR 508.1d reach under the parity
// rule: a best completion that would leave an odd number of attackers
// counts only if a free creature could still join it; otherwise the best
// completion is the best one without one of its creatures that ends even,
// or no addition at all.
//
// Caller must hold g.mu with fresh layers. Reads only.
func (g *Game) reachWithEvenNumberLocked(ap uuid.UUID, assign map[uuid.UUID]uuid.UUID, out attackRequirementReach, best func([]reqCandidate) (int, map[uuid.UUID]uuid.UUID)) attackRequirementReach {
	if g.attackParitySourceLocked(ap) == nil {
		return out
	}
	own := g.ownAttackersIn(ap, assign)
	even := func(witness map[uuid.UUID]uuid.UUID) bool {
		if (own+len(witness))%2 == 0 {
			return true
		}
		merged := make(map[uuid.UUID]uuid.UUID, len(assign))
		for id, t := range assign {
			merged[id] = t
		}
		for id, t := range witness {
			merged[id] = t
		}
		return len(g.attackCompanionsLocked(ap, merged, true, true)) > 0
	}
	if even(out.witness) {
		return out
	}
	found := false
	fixed := out
	for id := range out.witness {
		var rest []reqCandidate
		for _, c := range out.cands {
			if c.id != id {
				rest = append(rest, c)
			}
		}
		addition, witness := best(rest)
		if !even(witness) || (found && addition <= fixed.addition) {
			continue
		}
		found = true
		fixed.addition, fixed.witness, fixed.cands = addition, witness, rest
	}
	if !found {
		fixed.addition, fixed.witness = 0, map[uuid.UUID]uuid.UUID{}
	}
	return fixed
}

// UndeclareAttacker takes the staged attacker `attackerID` back out of the
// declaration in progress (see the file comment). `playerID` must control
// it.
func (g *Game) UndeclareAttacker(playerID, attackerID uuid.UUID) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	if g.Turn.Step != StepDeclareAttackers {
		return ErrWrongStep
	}
	c := findBattlefieldCard(g, attackerID)
	if c == nil {
		return ErrCardNotFound
	}
	if c.Controller != playerID {
		return ErrCardCallerMismatch
	}
	if c.AttackingTarget == uuid.Nil {
		return ErrNotAttacking
	}
	if g.attackDeclarationOverLocked() || g.attackRequirementsJudgedLocked() || g.announcedAttacks[attackerID] || g.attackHalfDoneLocked(playerID) {
		return ErrAttackersAlreadyDeclared
	}
	// #9440: nor a chosen attacker, in the targets half of a team's attack.
	if g.attackPartNotOpenLocked(playerID) || (g.sharedTeamLocked() && g.attackTargetsPhaseLocked()) {
		return ErrAttackersChosen
	}
	g.RecomputeLayersIfStaleLocked()
	if !g.attackTaxDeferredLocked() && !g.priceAttackDeclarationLocked([]AttackDeclaration{{Attacker: attackerID, Target: c.AttackingTarget}}).IsFree() {
		return ErrAttackTaxPaidCantUndeclare
	}
	// CR 508.1f: the tap was the declaration's; it goes with it.
	untap := c.Tapped && g.attackTapsLocked(c)
	g.removeFromCombatLocked(c)
	if untap {
		g.setAttackTapLocked(c, false)
	}
	return nil
}

// AttackAnnouncedForEffect reports whether the attacker `id` has had its
// one EventAttack this combat: an announced declaration can't be taken
// back by UndeclareAttacker.
//
// Caller must hold g.mu (read is enough).
func (g *Game) AttackAnnouncedForEffect(id uuid.UUID) bool {
	return g.announcedAttacks[id]
}
