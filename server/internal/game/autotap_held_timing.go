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
	if g.heldInstantSpeedUnpaidLocked(controller, c, zone) {
		return true
	}
	return AnyOptionalCostOpensCastWindow(g.OptionalCostsForCastLocked(controller, *c))
}

// heldInstantSpeedUnpaidLocked is heldInstantSpeedLocked without the
// optional costs that open the window: whether `c` could be cast at
// instant speed, or used from the hand, without paying more for it.
//
// Caller must hold g.mu.
func (g *Game) heldInstantSpeedUnpaidLocked(controller uuid.UUID, c *Card, zone ZoneKind) bool {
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

// heldWindowCostsLocked is #9668: the optional costs a held card must
// announce to be cast before its player's permanents untap, nil when it
// needs none. Outside its player's main phases, a card whose only
// instant-speed window is an optional cost that opens it ("you may cast
// this spell as though it had flash if you pay {2} more", Harbinger of
// the Tides; CR 601.3c) can be cast now only with that cost paid, so a
// payment that keeps mana for it keeps the dearer price. The cheapest
// such cost by mana value is the one named.
//
// Caller must hold g.mu.
func (g *Game) heldWindowCostsLocked(controller uuid.UUID, c *Card, zone ZoneKind) []int {
	if g.IsActiveTeamPlayerLocked(controller) && g.mainPhaseAheadLocked() {
		return nil
	}
	optional := g.OptionalCostsForCastLocked(controller, *c)
	if !AnyOptionalCostOpensCastWindow(optional) || g.heldInstantSpeedUnpaidLocked(controller, c, zone) {
		return nil
	}
	best, bestMV := -1, 0
	for i := range optional {
		if !optional[i].AsThoughFlash {
			continue
		}
		mv := 0
		if optional[i].ManaCost != "" {
			pc, err := ParseCost(optional[i].ManaCost)
			if err != nil {
				continue
			}
			mv = pc.ManaValue()
		}
		if best < 0 || mv < bestMV {
			best, bestMV = i, mv
		}
	}
	if best < 0 {
		return nil
	}
	return []int{best}
}
