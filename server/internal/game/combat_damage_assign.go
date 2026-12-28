package game

import (
	"slices"

	"github.com/google/uuid"
)

// combat_damage_assign.go — what one attacker, or one blocker of several
// attackers, assigns in a combat damage step (CR 510.1): damage the step
// decides by itself, or a prompt for its division. The step asks it of
// every combatant (assignAndDealCombatDamageLocked), and a player leaving
// the game asks it again of a combatant whose open prompt named something
// that left with them (#9502, settleDepartedDamageChoicesLocked).

// combatAssignment collects a combat damage step's assignments: every one
// comes before any of its damage is dealt (#3665, CR 510.1-510.2).
type combatAssignment struct {
	g    *Game
	step string
	// marks is the damage decided without a prompt, in order.
	marks []heldCombatMark
	// answers is what the step's answered prompts have assigned.
	answers []heldDamageAssignment
	// prompts queue the prompts the rest needs, after the walk.
	prompts []func()
}

func (a *combatAssignment) mark(target, source uuid.UUID, amount int) {
	if amount > 0 {
		a.marks = append(a.marks, heldCombatMark{source: source, target: target, amount: amount})
	}
}

func (a *combatAssignment) markAttackTarget(target, source uuid.UUID, amount int) {
	if amount > 0 {
		a.marks = append(a.marks, heldCombatMark{source: source, target: target, amount: amount, toAttackTarget: true})
	}
}

// assignedTo is the damage assigned to the permanent `id` so far.
func (a *combatAssignment) assignedTo(id uuid.UUID) int {
	h := heldCombatDamage{marks: a.marks, answers: a.answers}
	return h.assignedTo(id)
}

// overWalker assigns an attacker's damage to what it attacks, and, for
// trample over planeswalkers (#5501, CR 702.19c), what the planeswalker's
// loyalty doesn't need to its controller. "Take into account damage from
// other creatures that's being assigned during the same combat damage
// step": every mark on the walker so far.
func (a *combatAssignment) overWalker(atk *Card, amount int) {
	walker := atk.AttackingTarget
	onWalker := 0
	for _, m := range a.marks {
		if m.target == walker {
			onWalker += m.amount
		}
	}
	toTarget, toPlayer, player := a.g.trampleOverPlaneswalkersLocked(atk.InstanceID, HasKeyword(atk, KeywordTrampleOverPlaneswalkers), walker, amount, onWalker)
	a.markAttackTarget(walker, atk.InstanceID, toTarget)
	a.markAttackTarget(player, atk.InstanceID, toPlayer)
}

// assignAttacker assigns the damage of an attacker that `liveBlockers`
// block now. targetLeft says that what it attacks has just left the game:
// none of its damage can go there, so trample and "as though it weren't
// blocked" offer nothing.
//
// Caller must hold g.mu.
func (a *combatAssignment) assignAttacker(atk *Card, liveBlockers []uuid.UUID, atkPower int, targetLeft bool) {
	g, step, atkID := a.g, a.step, atk.InstanceID
	spills := tramples(atk) && !targetLeft
	// #6192: Defensive Formation hands this attacker's division
	// to the player it attacks, as banding would.
	assigner, assignerBy := g.defenderAssignsByLocked(atk)
	if atkPower > 0 && atk.mustAssignAsThoughUnblocked() && g.attackerBlockedLocked(atkID) {
		// CR 510.1c, Outmaneuver: told to assign its combat damage
		// as though it weren't blocked, a blocked attacker assigns
		// all of it to the player, planeswalker or battle it is
		// attacking. Nothing is asked and no blocker is owed lethal
		// damage; it needs no trample and wins over the optional
		// "you may" and the banding division.
		a.markAttackTarget(atk.AttackingTarget, atkID, atkPower)
	} else if len(liveBlockers) > 0 && (assigner != uuid.Nil || g.anyHasBandingLocked(liveBlockers)) {
		// ADR 0224, CR 702.22j: blocked by a creature with banding,
		// the attacker's damage is divided by the DEFENDING player
		// among the creatures blocking it — among them only, so
		// trample puts nothing on the player and "as though it
		// weren't blocked" is not offered. With one blocker there
		// is nothing to divide.
		if atkPower > 0 && len(liveBlockers) == 1 {
			a.mark(liveBlockers[0], atkID, atkPower)
		} else if atkPower > 0 {
			atk, blockers, p, by := atk, liveBlockers, atkPower, assignerBy
			chooser := assigner
			if chooser == uuid.Nil {
				chooser = g.bandingDefenderLocked(atk, blockers)
			}
			a.prompts = append(a.prompts, func() {
				g.queueBandingAssignmentPromptLocked(atk, blockers, p, step, chooser, by)
			})
		}
	} else if frame := g.amongDefenderFrameLocked(atk, liveBlockers, atkPower, step); frame != nil {
		// S10-19, Butcher Orgg: its controller may divide its
		// damage among the defending player and their creatures,
		// blocked or not; the damage it would assign anyway is one
		// of the answers (divide_among_defender.go).
		atk, frame := atk, frame
		a.prompts = append(a.prompts, func() {
			g.queueAmongDefenderPromptLocked(atk, frame)
		})
	} else if len(liveBlockers) == 0 {
		// Nothing is blocking it now — but that is not the
		// same question as whether it is BLOCKED (CR 509.1h).
		// A blocked attacker with no blockers left assigns no
		// combat damage at all (CR 510.1c); a TRAMPLING one
		// assigns all of it to the player or planeswalker it
		// is attacking (CR 702.19d/e). An attacker that was
		// never blocked deals its damage to what it attacked,
		// as it always did.
		blocked := g.attackerBlockedLocked(atkID)
		if atkPower > 0 && blocked && !spills && atk.assignsAsThoughUnblocked() && !targetLeft {
			// Wolverine, Claws Out: "you may have [it] assign its
			// combat damage as though it weren't blocked" is a
			// choice even with no blocker left, so it is asked
			// (nothing else could be assigned, so the answer is
			// all of it or none).
			atk, p := atk, atkPower
			a.prompts = append(a.prompts, func() {
				g.queueDamageAssignmentPromptLocked(atk, nil, p, step)
			})
		} else if creatures := g.unblockedCreatureTargetsLocked(atk); atkPower > 0 && !blocked && len(creatures) > 0 {
			// #6192, Cunning Giant: "If this creature is unblocked,
			// you may have it assign its combat damage to a creature
			// defending player controls" — asked, with what it
			// attacks as the other answer.
			atk, p := atk, atkPower
			a.prompts = append(a.prompts, func() {
				g.queueOneCreatureAssignmentPromptLocked(atk, creatures, p, step)
			})
		} else if atkPower > 0 && (!blocked || spills) {
			// #5501, CR 702.19c/e: trample over planeswalkers
			// sends what the planeswalker's loyalty doesn't need
			// to its controller.
			a.overWalker(atk, atkPower)
		}
	} else if atkPower > 0 && atk.assignsAsThoughUnblocked() && !targetLeft {
		// CR 510.1c: the choice between dividing the damage among
		// the blockers and assigning it as though unblocked. It is
		// the controller's, so it is a prompt even for one blocker.
		atk, blockers, p := atk, liveBlockers, atkPower
		a.prompts = append(a.prompts, func() {
			g.queueDamageAssignmentPromptLocked(atk, blockers, p, step)
		})
	} else if len(liveBlockers) == 1 {
		// Single blocker: attacker assigns all power. Trample
		// overflows to the defending player if the blocker
		// gets at-least-lethal (CR 702.19b).
		blkID := liveBlockers[0]
		blk := findBattlefieldCard(g, blkID)
		if blk != nil && atkPower > 0 {
			// CR 702.19b: lethal counts the damage other
			// attackers have already been assigned to it in
			// this step, which is not marked yet (#3665).
			lethalThreshold := blk.LethalDamageThreshold() - blk.DamageMarked - a.assignedTo(blkID)
			if HasKeyword(atk, "deathtouch") && lethalThreshold > 1 {
				lethalThreshold = 1
			}
			if lethalThreshold < 0 {
				lethalThreshold = 0
			}
			toBlocker := atkPower
			toPlayer := 0
			if spills && atkPower > lethalThreshold {
				toBlocker = lethalThreshold
				toPlayer = atkPower - lethalThreshold
			}
			if toBlocker > 0 {
				a.mark(blkID, atkID, toBlocker)
			}
			if toPlayer > 0 {
				a.overWalker(atk, toPlayer)
			}
		}
	} else if atkPower > 0 {
		// A multi-blocked attacker that assigns 0 has nothing to
		// divide (CR 510.1a), so it queues no prompt.
		// Multi-blocker → a damage-assignment prompt. The
		// prompt blocks the table (choice_gate.go), so the
		// cursor cannot leave this damage step until it is
		// answered — which is what stops a first-strike
		// assignment being overtaken by the regular step
		// (#702). The blockers' damage back is assigned below
		// as usual, but held with the rest of the step's until
		// the answer (#3665): nothing is dealt, and nothing
		// dies, while an assignment is still open.
		atk, blockers, p := atk, liveBlockers, atkPower
		a.prompts = append(a.prompts, func() {
			g.queueDamageAssignmentPromptLocked(atk, blockers, p, step)
		})
	}
}

// assignDividingBlocker assigns the damage of a blocker declared against
// two or more attackers (#1706).
//
// Caller must hold g.mu.
func (a *combatAssignment) assignDividingBlocker(blk *Card, power int) {
	g, step, blkID := a.g, a.step, blk.InstanceID
	if live := g.liveBlockedAttackersLocked(blk); len(live) >= 2 {
		// S82 #6479: a tantrum blocker that can assign lethal
		// damage to every creature it blocks sends the rest to the
		// attacking player (tantrum.go).
		if split, over, player, ok := g.tantrumSplitLocked(blk, live, power, a.assignedTo); ok {
			for _, id := range live {
				a.mark(id, blkID, split[id])
			}
			a.markAttackTarget(player, blkID, over)
			return
		}
		a.prompts = append(a.prompts, func() {
			g.queueBlockerDamageDivisionLocked(blk, live, power, step)
		})
	} else if len(live) == 1 {
		if split, over, player, ok := g.tantrumSplitLocked(blk, live, power, a.assignedTo); ok {
			a.mark(live[0], blkID, split[live[0]])
			a.markAttackTarget(player, blkID, over)
			return
		}
		a.mark(live[0], blkID, power)
	}
}

// settleDepartedDamageChoicesLocked looks again at every open
// damage-assignment prompt after a player's objects have left the game
// (#9502, CR 800.4a). A prompt that names nothing that left stays as it
// is. Any other is withdrawn and its source assigns its damage again on
// the board as it is now, with the power and the step the prompt had:
// that closes the question when nothing is left to divide, and otherwise
// asks it about what is left.
//
// The step's other damage stays held (combat_damage_hold.go), and the next
// state check deals it once no prompt is open. Runs once per player who
// leaves, and a second run finds only what the first left.
//
// Caller must hold g.mu, with the leaver's objects gone and the layers
// fresh.
func (g *Game) settleDepartedDamageChoicesLocked() {
	var stale []*PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == PendingChoiceDamageAssignment && c.DamageAssignment != nil &&
			!g.damageFrameStandsLocked(c.DamageAssignment) {
			stale = append(stale, c)
		}
	}
	for _, c := range stale {
		if i := slices.Index(g.PendingChoices, c); i >= 0 {
			g.removeChoiceAtLocked(i)
		}
	}
	for _, c := range stale {
		g.reassignDepartedDamageLocked(c.DamageAssignment)
	}
}

// damageSourceLocked is the creature whose damage a prompt divides, or nil
// when it is no longer in this combat under the same controller.
func (g *Game) damageSourceLocked(f *DamageAssignmentFrame) *Card {
	src := findBattlefieldCard(g, f.AttackerID)
	if src == nil || src.Controller != f.SourceController ||
		(f.BlockerDivides && src.BlockingTarget == uuid.Nil) || (!f.BlockerDivides && src.AttackingTarget == uuid.Nil) {
		return nil
	}
	return src
}

// damageFrameStandsLocked reports whether everything an open prompt names
// is still there to be dealt the damage it offers.
//
// Caller must hold g.mu.
func (g *Game) damageFrameStandsLocked(f *DamageAssignmentFrame) bool {
	src := g.damageSourceLocked(f)
	if src == nil {
		return false
	}
	var live []uuid.UUID
	switch {
	case f.BlockerDivides:
		live = g.liveBlockedAttackersLocked(src)
	case f.AmongDefender:
		now := g.amongDefenderFrameLocked(src, g.liveBlockersOfLocked(src.InstanceID, f.BlockerIDs), f.AttackerPower, f.CombatStep)
		if now == nil || now.DefendingPlayer != f.DefendingPlayer {
			return false
		}
		live = now.BlockerIDs
	case f.OneCreature:
		live = g.unblockedCreatureTargetsLocked(src)
	default:
		live = g.liveBlockersOfLocked(src.InstanceID, f.BlockerIDs)
	}
	for _, id := range f.BlockerIDs {
		if !slices.Contains(live, id) {
			return false
		}
	}
	return (!f.AllowTrample && !f.AsThoughUnblocked) || !g.attackTargetLeftLocked(src)
}

// attackTargetLeftLocked reports whether nothing `atk` attacks can be dealt
// its damage any more: the player has left the game, or the planeswalker or
// battle has gone and trample over planeswalkers doesn't send the damage to
// its controller instead (CR 702.19e).
//
// Caller must hold g.mu.
func (g *Game) attackTargetLeftLocked(atk *Card) bool {
	if g.classifyAttackTargetLocked(atk.AttackingTarget) != AttackTargetNone {
		return false
	}
	_, _, player := g.trampleOverPlaneswalkersLocked(atk.InstanceID, HasKeyword(atk, KeywordTrampleOverPlaneswalkers), atk.AttackingTarget, 1, 0)
	return g.classifyAttackTargetLocked(player) != AttackTargetPlayer
}

// reassignDepartedDamageLocked has the source of a withdrawn prompt assign
// its damage again. A source that is out of combat assigns none.
//
// Caller must hold g.mu.
func (g *Game) reassignDepartedDamageLocked(f *DamageAssignmentFrame) {
	src := g.damageSourceLocked(f)
	if src == nil {
		return
	}
	a := &combatAssignment{g: g, step: f.CombatStep}
	if h := g.heldCombatDamage; h != nil {
		a.marks, a.answers = slices.Clip(h.marks), h.answers
	}
	had := len(a.marks)
	targetLeft := false
	if f.BlockerDivides {
		a.assignDividingBlocker(src, f.AttackerPower)
	} else {
		targetLeft = g.attackTargetLeftLocked(src)
		var blockers []uuid.UUID
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].IsBlockingAttacker(src.InstanceID) {
				blockers = append(blockers, g.Battlefield.Cards[i].InstanceID)
			}
		}
		a.assignAttacker(src, blockers, f.AttackerPower, targetLeft)
	}
	if len(a.marks) > had {
		// Copy on write, as every change to the hold is.
		g.heldCombatDamage = &heldCombatDamage{step: f.CombatStep, marks: a.marks, answers: a.answers}
	}
	for _, q := range a.prompts {
		q()
	}
	if !targetLeft {
		return
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.DamageAssignment != nil && c.DamageAssignment.AttackerID == src.InstanceID &&
			!c.DamageAssignment.OneCreature && !c.DamageAssignment.AmongDefender {
			c.DamageAssignment.AllowTrample = false
			c.DamageAssignment.AsThoughUnblocked = false
		}
	}
}
