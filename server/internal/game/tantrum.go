package game

import "github.com/google/uuid"

// tantrum.go — tantrum, "like trample but for blocking" (Toddler's Rage,
// Mystery Booster 2 playtest; S82 #6479). The Comprehensive Rules have no
// tantrum, so the keyword is CR 702.19's trample with the roles turned
// round, applied to a BLOCKING creature's combat damage (CR 510.1d):
//
//   - 702.19b: once every creature it blocks is assigned lethal damage
//     (counting damage already marked and damage other creatures are
//     assigning in the same step, and 1 for a deathtouch source, CR
//     702.2c), the excess is assigned to the attacking player — the
//     active player (CR 506.2), whose creatures it blocks, as the
//     attacking creature's trample reaches the player it attacks.
//   - 702.19d: a blocker with tantrum whose attackers have all left
//     combat assigns all its combat damage to the attacking player.
//
// As for an attacker with trample blocked by one creature (the attacker
// loop in assignAndDealCombatDamageLocked), the split is lethal damage
// to the creature and the rest to the player, decided by the engine. A
// blocker that blocks two or more creatures and cannot assign lethal
// damage to all of them assigns nothing to the player, so it keeps the
// CR 510.1d division prompt.

// KeywordTantrum is the canonical token.
const KeywordTantrum = "tantrum"

// tantrumLethal is the damage a tantrum blocker must assign to the
// attacker `atk` before any reaches the player: its lethal damage less
// what is marked on it and what this step has already assigned to it,
// and 1 from a deathtouch source.
func tantrumLethal(atk, blk *Card, assigned int) int {
	lethal := atk.LethalDamageThreshold() - atk.DamageMarked - assigned
	if HasKeyword(blk, "deathtouch") && lethal > 1 {
		lethal = 1
	}
	return max(lethal, 0)
}

// tantrumSplitLocked divides a tantrum blocker's `power` among the live
// attackers it blocks: lethal damage to each, in block order, and the
// excess to the attacking player. ok is false when the power does not
// cover lethal damage to all of them, so no damage may reach the player
// and the caller keeps the ordinary assignment (CR 702.19b's last
// sentence). assignedTo reports what the step has assigned to a creature
// so far.
//
// Caller must hold g.mu.
func (g *Game) tantrumSplitLocked(blk *Card, attackers []uuid.UUID, power int, assignedTo func(uuid.UUID) int) (toAttackers map[uuid.UUID]int, toPlayer int, player uuid.UUID, ok bool) {
	player = g.activePlayerIDLocked()
	if player == uuid.Nil || !HasKeyword(blk, KeywordTantrum) {
		return nil, 0, uuid.Nil, false
	}
	left := power
	toAttackers = make(map[uuid.UUID]int, len(attackers))
	for _, id := range attackers {
		atk := findBattlefieldCard(g, id)
		if atk == nil {
			continue
		}
		need := tantrumLethal(atk, blk, assignedTo(id))
		if need > left {
			return nil, 0, uuid.Nil, false
		}
		toAttackers[id] = need
		left -= need
	}
	return toAttackers, left, player, true
}
