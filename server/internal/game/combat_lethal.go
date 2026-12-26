package game

import "github.com/google/uuid"

// CombatCouldBeLethalForEffect reports whether the creatures fighting the
// combatant `id` could deal it lethal combat damage in the combat damage
// steps still to come this combat (#8356): the attackers it blocks, or
// the creatures blocking it. Each one is counted at its full combat
// damage, as if it assigned all of it to `id` (CR 510.1c lets an
// attacker split it among its blockers, so this never undercounts),
// once per damage step it is still to deal damage in: in declare
// blockers twice for double strike and three times for triple strike;
// in the first-strike damage step only if it deals regular damage
// (participatesInStepLocked), plus the last-strike step for triple
// strike. Any damage from a deathtouch source is lethal (CR 702.2c).
// Damage already marked counts against the threshold
// (LethalDamageThreshold, CR 704.5g).
//
// It reads the board as it is. A pump or a keyword an opponent gives
// one of those creatures later goes on the stack, and the seat gets
// priority again in the same step once it resolves (CR 117.3b, 117.4), so the
// question is asked again then. Prevention and protection are not read:
// a creature they save still counts as in danger, which keeps the stop.
//
// Caller must hold g.mu (read is enough).
func (g *Game) CombatCouldBeLethalForEffect(id uuid.UUID) bool {
	c := findBattlefieldCard(g, id)
	if c == nil {
		return false
	}
	var foes []*Card
	for _, a := range c.BlockedAttackers() {
		if f := findBattlefieldCard(g, a); f != nil {
			foes = append(foes, f)
		}
	}
	if c.AttackingTarget != uuid.Nil {
		for i := range g.Battlefield.Cards {
			if b := &g.Battlefield.Cards[i]; b.IsBlockingAttacker(id) {
				foes = append(foes, b)
			}
		}
	}
	// An indestructible creature can carry lethal damage already
	// (CR 702.12b); it still takes one more point to count.
	left := max(c.LethalDamageThreshold()-c.DamageMarked, 1)
	firstStrikeDone := g.Turn.Step == StepFirstStrikeDamage
	total := 0
	for _, f := range foes {
		if g.permanentAssignsNoCombatDamageLocked(f) {
			continue
		}
		p := f.combatDamagePower()
		if p <= 0 {
			continue
		}
		triple := HasKeyword(f, KeywordTripleStrike)
		hits := 1
		switch {
		case firstStrikeDone:
			hits = 0
			if g.participatesInStepLocked(f, "") {
				hits++
			}
			if triple {
				hits++
			}
		case triple:
			hits = 3
		case HasKeyword(f, "double strike"):
			hits = 2
		}
		if hits == 0 {
			continue
		}
		if HasKeyword(f, "deathtouch") {
			return true
		}
		total += p * hits
	}
	return total >= left
}
