package game

import "github.com/google/uuid"

// trample_over_planeswalkers.go — #5501, CR 702.19c and 702.19e.
//
// "Trample over planeswalkers is a variant of trample that modifies the
// rules for assigning combat damage to planeswalkers. The controller of a
// creature with trample over planeswalkers assigns that creature's combat
// damage as described in rule 702.19b, with one exception. If that creature
// is attacking a planeswalker, after lethal damage is assigned to all
// blocking creatures and damage at least equal to the loyalty of the
// planeswalker the creature is attacking is assigned to that planeswalker,
// further excess damage may be assigned as the attacking creature's
// controller chooses among those blocking creatures, that planeswalker, and
// that planeswalker's controller." (CR 702.19c)
//
// The combat damage pass treats the keyword as trample (tramples) and,
// wherever an attacker's damage goes to what it attacks, hands that amount
// to trampleOverPlaneswalkersLocked: up to the walker's loyalty, less the
// damage other creatures have been assigned to it in the step, stays on the
// walker, and the rest goes to its controller. The engine makes the
// choice CR 702.19c leaves to the attacker's controller as it makes plain
// trample's: every point the rules let past goes past. A walker that has
// left combat sends all of it to the defending player (CR 702.19e), which
// does not make the creature attack that player.

// KeywordTrampleOverPlaneswalkers is the canonical token (CR 702.19c).
const KeywordTrampleOverPlaneswalkers = "trample over planeswalkers"

// tramples reports whether an attacker assigns its combat damage under
// CR 702.19b: trample, or trample over planeswalkers, which is trample with
// one exception (CR 702.19c).
func tramples(c *Card) bool {
	return HasKeyword(c, "trample") || HasKeyword(c, KeywordTrampleOverPlaneswalkers)
}

// trampleOverPlaneswalkersLocked splits `amount` of an attacker's combat
// damage assigned to `target`, what it attacks. With `top` (the attacker
// has trample over planeswalkers) and a planeswalker target, the walker
// keeps up to its loyalty less `onWalker` (the damage other creatures have
// been assigned to it this step, CR 702.19c) and the rest goes to `player`,
// its controller. With a planeswalker that has left combat, all of it goes
// to the defending player (CR 702.19e). Otherwise all of it stays on
// `target` and `player` is uuid.Nil.
//
// Caller must hold g.mu.
func (g *Game) trampleOverPlaneswalkersLocked(attacker uuid.UUID, top bool, target uuid.UUID, amount, onWalker int) (toTarget, toPlayer int, player uuid.UUID) {
	if !top || amount <= 0 || target == uuid.Nil {
		return amount, 0, uuid.Nil
	}
	switch g.classifyAttackTargetLocked(target) {
	case AttackTargetPlaneswalker:
		player = g.defendingPlayerForAttackLocked(target)
		if player == uuid.Nil {
			return amount, 0, uuid.Nil
		}
		walker := findBattlefieldCard(g, target)
		loyalty := 0
		if walker != nil {
			loyalty = max(walker.Counters[CounterLoyalty]-onWalker, 0)
		}
		toTarget = min(amount, loyalty)
		return toTarget, amount - toTarget, player
	case AttackTargetNone:
		// CR 702.19e: the planeswalker it attacked has been removed
		// from combat. Only a planeswalker: a battle that left takes
		// no such exception.
		info, ok := g.LastKnownPermanentForEffect(target)
		if !ok || !typeListHas(info.Characteristic.Types, "Planeswalker") {
			return amount, 0, uuid.Nil
		}
		player = g.defendingPlayerForAttackerLocked(findBattlefieldCard(g, attacker))
		if player == uuid.Nil {
			if d, ok := g.attackDefenders[attacker]; ok {
				player = d
			}
		}
		if player == uuid.Nil {
			return amount, 0, uuid.Nil
		}
		return 0, amount, player
	}
	return amount, 0, uuid.Nil
}

// walkerSplit is an answered assignment's trample share divided by
// trampleOverPlaneswalkersLocked: toWalker stays on the planeswalker the
// attacker attacks, toPlayer goes to `player`. The zero value divides
// nothing.
type walkerSplit struct {
	toWalker, toPlayer int
	player             uuid.UUID
}

// answerWalkerSplitLocked divides an answered assignment's trample share
// for a trample over planeswalkers attacking a planeswalker, before any of
// the step's damage is dealt, so the walker's loyalty is as it was when
// the damage was assigned. `assigned` is the damage the step has assigned
// so far to each object (nil: none); the answer's own shares are added to
// it, so a later answer counts them (CR 702.19c).
//
// Caller must hold g.mu.
func (g *Game) answerWalkerSplitLocked(frame *DamageAssignmentFrame, ordered []DamageAssignmentEntry, trample int, assigned map[uuid.UUID]int) walkerSplit {
	if frame == nil {
		return walkerSplit{}
	}
	if assigned == nil {
		assigned = map[uuid.UUID]int{}
	}
	for _, e := range ordered {
		assigned[e.BlockerID] += e.Amount
	}
	atk := findBattlefieldCard(g, frame.AttackerID)
	if atk == nil || trample <= 0 {
		return walkerSplit{}
	}
	target := atk.AttackingTarget
	toWalker, toPlayer, player := g.trampleOverPlaneswalkersLocked(frame.AttackerID, frame.TrampleOverPlaneswalkers, target, trample, assigned[target])
	assigned[target] += toWalker
	if toPlayer == 0 {
		return walkerSplit{}
	}
	return walkerSplit{toWalker: toWalker, toPlayer: toPlayer, player: player}
}
