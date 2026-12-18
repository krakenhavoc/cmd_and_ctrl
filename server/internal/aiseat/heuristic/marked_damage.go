package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// marked_damage.go is #6771's Config.ReleaseMarkedKills: a damage pick
// that kills only with the damage already marked on its target is cast
// now, not held for an opponent's turn.
//
// hold_removal.go keeps instant removal for an opponent's turn, and the
// kill test (damageKills) reads the damage marked on a creature. Marked
// damage is removed in the cleanup step (CR 514.2), so the kill a held
// Lightning Bolt was priced for is gone by the time the hold lets it go.
// In #3615 round 11 (C 11031 sw, R6) Bite Down put 3 on Sun Titan, the
// bot held Lightning Bolt (its pick at the Titan priced 9.49) and cast
// Evolution Witness (1.91); the Titan recurred value every attack after.

// killsOnlyWithMarked reports whether pick t of a cast deals declared
// damage that kills creature bc now and would not kill it undamaged.
func killsOnlyWithMarked(card *protocol.CardView, cp castParams, t targetRef, bc *protocol.CardView) bool {
	if bc == nil || bc.DamageMarked <= 0 || !isCreature(bc) {
		return false
	}
	e := castEntryFor(card, cp, t)
	if e == nil || e.Damage <= 0 || e.DamageIsX {
		return false
	}
	fresh := *bc
	fresh.DamageMarked = 0
	return damageKills(card, bc, e.Damage) && !damageKills(card, &fresh, e.Damage)
}
