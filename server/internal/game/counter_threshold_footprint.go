package game

import "github.com/google/uuid"

// countersAddedTo reports how many counters of kind the item a puts on
// the permanent id, when its footprint says (#8723): every step puts N
// counters on its source (id is the source) or on each creature its
// controller controls (id among them), touches only players, or is an
// intervening "if". Any other
// step that could reach id, or a step whose amount isn't printed, leaves
// the count unknown. ownCounterThresholdCrossedLocked reads it for an
// item that isn't the permanent's own: Cathars' Crusade's counter on
// Pelt Collector.
func countersAddedTo(a *triggerAccess, id uuid.UUID, kind string) (int, bool) {
	if len(a.steps) == 0 || a.rules {
		return 0, false
	}
	add := 0
	for _, s := range a.steps {
		switch s.Kind {
		case FootprintCounterOnSource:
			if a.source == id && s.Counter == kind {
				add += max(s.N, 1)
			}
		case FootprintCounterOnEachCreature:
			if s.N <= 0 || s.Counter == "" {
				return 0, false
			}
			if a.writes[id] && s.Counter == kind {
				add += s.N
			}
		case FootprintGainLife:
			if s.AmountFromSubject {
				return 0, false
			}
		case FootprintLoseLife, FootprintLoseLifeEachOpponent, FootprintTargetPlayerLosesLife, FootprintDraw:
		case FootprintCondition:
			// An intervening "if" (Pelt Collector's power comparison)
			// can only stop the item, so the count stays a bound.
		default:
			return 0, false
		}
	}
	return add, true
}

// counterPlacementReplacedLocked reports a replacement on the
// battlefield that watches counters being placed (Hardened Scales,
// Doubling Season): it can put more counters than a step says. An
// EntryOnly replacement applies only to its own object's entry.
//
// Caller must hold g.mu.
func (g *Game) counterPlacementReplacedLocked() bool {
	if CatalogReplacements == nil || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(&g.Battlefield.Cards[i])) {
			if !r.EntryOnly && (len(r.Watches) == 0 || triggerWatches(r.Watches, EventCounterPlaced)) {
				return true
			}
		}
	}
	return false
}
