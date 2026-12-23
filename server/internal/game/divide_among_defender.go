package game

import (
	"slices"

	"github.com/google/uuid"
)

// divide_among_defender.go — "You may assign this creature's combat damage
// divided as you choose among defending player and/or any number of
// creatures they control." (Butcher Orgg; S82 seam S10-19, #6479).
//
// CR 510.1a-c assign an attacker's combat damage to what it attacks or among
// its blockers. This ability is a third choice its controller may make
// instead, blocked or not: any division of its power among the defending
// player and the creatures that player controls, blocking or not, with no
// lethal damage owed to any of them and no trample needed. Not using it
// leaves the damage it would assign anyway, and both are answers to one
// prompt (DamageAssignmentFrame.AmongDefender):
//
//   - BlockerIDs are every creature the defending player controls, the
//     attacker's live blockers first. Any split among them is also an
//     ordinary division among the blockers, so a blocked attacker's usual
//     answer is already one of the splits.
//   - trample_to_player is the share dealt to the DEFENDING PLAYER
//     (DamageAssignmentFrame.DefendingPlayer). When the attacker attacks a
//     planeswalker or a battle that share is the ability's, dealt to the
//     player, never to the permanent (CR 508.5, 310.9d: the defending player
//     is that permanent's controller or protector).
//   - So that the damage it would assign anyway can still reach an attacked
//     planeswalker or battle, that permanent is listed last in BlockerIDs
//     (UsualTarget) when the attacker is unblocked or has trample. Damage
//     on it is the ordinary assignment: all of the power for an unblocked
//     attacker, or, for a blocked trampler, lethal damage on every live
//     blocker and the rest on it (CR 702.19b, 702.19d), with nothing on the
//     defending player or another creature.
//
// A blocked attacker with no blocker left assigns no combat damage unless
// it uses the ability (CR 510.1c), so assigning nothing is then an answer
// too. Nothing is asked when the ability changes nothing: an unblocked
// attacker attacking a player who controls no creature.
//
// Banding and Defensive Formation hand the assignment to the defending
// player (CR 702.22j), so the controller assigns nothing and this ability is
// not offered then; an attacker told to assign as though unblocked
// (Outmaneuver) is not asked either. No route from Game to a func is added:
// the flag is the catalog's, read through CatalogAbilityKey as Cunning
// Giant's is (defender_assigns.go).

// CatalogDividesAmongDefender reports whether a creature with this catalog
// key carries Butcher Orgg's ability. Populated from
// effects.Spec.DividesAmongDefender. A nil hook grants nothing.
var CatalogDividesAmongDefender func(key string) bool

// amongDefenderFrameLocked is the prompt frame for an attacker with Butcher
// Orgg's ability, or nil when it has none or the ability changes nothing.
// `liveBlockers` are the creatures blocking it now.
//
// Caller must hold g.mu.
func (g *Game) amongDefenderFrameLocked(atk *Card, liveBlockers []uuid.UUID, atkPower int, step string) *DamageAssignmentFrame {
	if atk == nil || atkPower <= 0 || CatalogDividesAmongDefender == nil {
		return nil
	}
	if key := catalogAbilityKeyOf(atk); key == "" || !CatalogDividesAmongDefender(key) {
		return nil
	}
	defender := g.defendingPlayerForAttackerLocked(atk)
	if defender == uuid.Nil {
		return nil
	}
	recipients := append([]uuid.UUID(nil), liveBlockers...)
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != defender || !c.IsCreature() || slices.Contains(recipients, c.InstanceID) {
			continue
		}
		recipients = append(recipients, c.InstanceID)
	}
	blocked := g.attackerBlockedLocked(atk.InstanceID)
	usual := uuid.Nil
	if t := atk.AttackingTarget; t != uuid.Nil && g.classifyAttackTargetLocked(t) != AttackTargetPlayer &&
		g.classifyAttackTargetLocked(t) != AttackTargetNone && (!blocked || tramples(atk)) {
		usual = t
	}
	if !blocked && usual == uuid.Nil && len(recipients) == 0 {
		// All of it to the player it attacks, either way.
		return nil
	}
	if usual != uuid.Nil {
		recipients = append(recipients, usual)
	}
	frame := attackerDamageFrame(atk, recipients, atkPower, step)
	frame.AllowTrample = false
	frame.AsThoughUnblocked = false
	frame.TrampleOverPlaneswalkers = false
	frame.AmongDefender = true
	frame.DefendingPlayer = defender
	frame.UsualTarget = usual
	return frame
}

// queueAmongDefenderPromptLocked asks the controller of `atk` how it assigns
// its combat damage (Butcher Orgg). Caller must hold g.mu.
func (g *Game) queueAmongDefenderPromptLocked(atk *Card, frame *DamageAssignmentFrame) {
	g.QueueChoiceForEffect(PendingChoice{
		Kind:             PendingChoiceDamageAssignment,
		Chooser:          atk.Controller,
		Count:            len(frame.BlockerIDs),
		Source:           atk.InstanceID,
		Reason:           atk.PublicName() + ": you may divide its combat damage as you choose among the defending player and any of their creatures",
		DamageAssignment: frame,
	})
}

// amongDefenderAnswerOKLocked checks an answer to an AmongDefender prompt:
// the amounts are already known to be non-negative, one per recipient.
//
// Caller must hold g.mu.
func (g *Game) amongDefenderAnswerOKLocked(frame *DamageAssignmentFrame, ordered []DamageAssignmentEntry, toPlayer int) bool {
	total := toPlayer
	onUsual := 0
	for _, e := range ordered {
		total += e.Amount
		if frame.UsualTarget != uuid.Nil && e.BlockerID == frame.UsualTarget {
			onUsual = e.Amount
		}
	}
	if total == 0 {
		// A blocked attacker with no blocker left assigns nothing unless
		// it uses the ability (CR 510.1c).
		return g.attackerBlockedLocked(frame.AttackerID) && len(g.liveBlockersOfLocked(frame.AttackerID, frame.BlockerIDs)) == 0
	}
	if total != frame.AttackerPower {
		return false
	}
	if onUsual == 0 {
		return true
	}
	// The ordinary assignment onto the attacked planeswalker or battle.
	if toPlayer != 0 {
		return false
	}
	// UsualTarget is listed only for an unblocked attacker or a trampler,
	// so a trampler whose blockers have all left puts all of it there (CR
	// 702.19d) and an unblocked one has no blocker to owe anything.
	live := g.liveBlockersOfLocked(frame.AttackerID, frame.BlockerIDs)
	for _, e := range ordered {
		if e.BlockerID == frame.UsualTarget || e.Amount == 0 {
			continue
		}
		if !slices.Contains(live, e.BlockerID) {
			return false
		}
	}
	for _, id := range live {
		blk := findBattlefieldCard(g, id)
		if blk == nil {
			continue
		}
		lethal := 1
		if !frame.HasDeathtouch {
			lethal = max(blk.LethalDamageThreshold()-blk.DamageMarked-g.heldCombatDamageToLocked(id), 0)
			if lethal > 0 {
				lethal = max(lethal, 1)
			}
		}
		for _, e := range ordered {
			if e.BlockerID == id && e.Amount < lethal {
				return false
			}
		}
	}
	return true
}

// liveBlockersOfLocked is those of `ids` still blocking `attacker`.
//
// Caller must hold g.mu.
func (g *Game) liveBlockersOfLocked(attacker uuid.UUID, ids []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range ids {
		if c := findBattlefieldCard(g, id); c != nil && c.IsBlockingAttacker(attacker) {
			out = append(out, id)
		}
	}
	return out
}
