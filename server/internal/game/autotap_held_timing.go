package game

import "github.com/google/uuid"

// autotap_held_timing.go — #7678: which held cards a payment keeps mana
// for, by when they can be cast.
//
// Lands untap in their controller's next untap step, so mana kept for a
// card that can't be cast before then is kept for nothing. On an
// opponent's turn a creature with no flash is such a card, and the plan
// that kept a Forest for it stranded a held Lightning Bolt.

// heldCastableLocked reports whether `controller` could still begin to
// cast `c`, held in `zone`, before their permanents next untap: on their
// own turn while a main phase is under way or still to come, and
// otherwise at instant speed (its own, or a permission to cast it as
// though it had flash). Only the timing is asked, never the mana, the
// targets or who has priority.
//
// It errs toward true, the answer every card had before: a cost that
// would open the window counts without being chosen, and so does a card
// with an ability that works from the hand (cycling), which mana kept for
// the card can still pay for.
//
// Caller must hold g.mu.
func (g *Game) heldCastableLocked(controller uuid.UUID, c *Card, zone ZoneKind) bool {
	if g.IsActiveTeamPlayerLocked(controller) && g.mainPhaseAheadLocked() { // tap67 (#8599): a teammate's turn is theirs too
		return true
	}
	return g.heldInstantSpeedLocked(controller, c, zone)
}

// heldInstantSpeedLocked is heldCastableLocked's answer outside its
// player's main phases: whether `c` could be cast at instant speed, by
// its own timing or a permission, or used from the hand.
//
// Caller must hold g.mu.
func (g *Game) heldInstantSpeedLocked(controller uuid.UUID, c *Card, zone ZoneKind) bool {
	var perm *CastPermission
	if g.AnyCastPermissionsForEffect() {
		perm = g.CastPermissionForLocked(controller, *c, zone)
	}
	if g.castTimingAfterSplitSecondLocked(controller, *c, zone, perm, false, true) {
		return true
	}
	for _, alt := range AlternativeCostsFor(CatalogKey(*c)) {
		if alt.AsThoughFlash {
			return true
		}
	}
	if AnyOptionalCostOpensCastWindow(g.OptionalCostsForCastLocked(controller, *c)) {
		return true
	}
	if zone == ZoneHand {
		for _, ab := range activatedAbilitiesOf(c) {
			if AbilityFunctionsFromZone(ab, ZoneHand) {
				return true
			}
		}
	}
	return false
}

// mainPhaseAheadLocked reports whether this turn is in a main phase or
// still has one to come, an added one included (TurnPlan).
//
// Caller must hold g.mu.
func (g *Game) mainPhaseAheadLocked() bool {
	if g.Turn.Step != StepEnd && g.Turn.Step != StepCleanup {
		return true
	}
	for _, s := range g.TurnPlan {
		if PhaseKindOf(PhaseOf(s.Step)) == PhaseKindMain {
			return true
		}
	}
	return false
}
