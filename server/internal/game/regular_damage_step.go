package game

import "github.com/google/uuid"

// DealsRegularCombatDamageForEffect reports whether the combatant `id`
// is still to deal combat damage in the regular combat damage step,
// read in the first-strike damage step (CR 510.4): it is attacking or
// blocking, and it either had neither first strike nor double strike as
// that step began, or has double strike now (participatesInStepLocked).
// A creature an effect says assigns no combat damage (Fog Bank) is
// false. Its power is not read: a 0-power creature can be pumped before
// the step.
//
// Smart auto-pass reads it in the first-strike damage step (#8347): a
// creature of the seat's that nothing still to deal regular damage is
// fighting is in no more danger from the combat, so a save, a fog or a
// sacrifice outlet held for it answers nothing there.
//
// Outside the first-strike damage step it is whether the creature is in
// combat at all, which is what the single damage step's record says.
//
// Caller must hold g.mu (read is enough).
func (g *Game) DealsRegularCombatDamageForEffect(id uuid.UUID) bool {
	c := findBattlefieldCard(g, id)
	if c == nil || (c.AttackingTarget == uuid.Nil && c.BlockingTarget == uuid.Nil) {
		return false
	}
	if g.permanentAssignsNoCombatDamageLocked(c) {
		return false
	}
	return g.participatesInStepLocked(c, "")
}
