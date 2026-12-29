package game

import "github.com/google/uuid"

// suspect_goad_footprint_8686.go — "suspect target creature. Then goad all
// suspected creatures" (Nelly Borca, Impulsive Accuser's attack trigger,
// #8686).

// FootprintSuspectTargetsGoadSuspected: each chosen target still on the
// battlefield becomes suspected (CR 701.60a), then the item's controller
// goads every suspected creature on the battlefield (CR 701.15a). Both are
// records on the permanents (Card.Suspected, Card.Goads) and neither emits
// an event, so the step is a write of each target on the battlefield and a
// read and write of every permanent suspected as the check runs (a suspected
// permanent that stops being a creature is not goaded, so a change to its
// types shows: a write of it ties with that).
//
// "All suspected creatures" is a set read as the item resolves, and the
// only way a creature joins it is a suspect: the item reads the set
// (triggerAccess.suspectedSetReads) and adds to it (suspects), so two such
// items tie whatever they target. Every other suspect effect is a closure
// with no footprint, which asks anyway.
const FootprintSuspectTargetsGoadSuspected FootprintKind = "suspect_targets_goad_suspected"

// suspectGoadKind reports this file's step kind.
func suspectGoadKind(k FootprintKind) bool {
	return k == FootprintSuspectTargetsGoadSuspected
}

// addSuspectTargetsGoadSuspectedLocked adds a
// FootprintSuspectTargetsGoadSuspected step. With no chosen target it is
// refused: the row declares a target clause, and an item without one is not
// the item the footprint describes.
//
// Caller must hold g.mu.
func (g *Game) addSuspectTargetsGoadSuspectedLocked(a *triggerAccess, targets []uuid.UUID) bool {
	if len(targets) == 0 {
		return false
	}
	for _, id := range targets {
		a.reads[id] = true
		if z := g.findCardZoneLocked(id); z != nil && z.Kind == ZoneBattlefield {
			a.writes[id] = true
		}
	}
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Suspected {
				a.reads[c.InstanceID] = true
				a.writes[c.InstanceID] = true
			}
		}
	}
	a.suspectedSetReads = true
	a.suspects = true
	return true
}

// suspectedSetConflict reports b reading the suspected set as it resolves
// while a can add to it.
func suspectedSetConflict(a, b *triggerAccess) bool {
	return b.suspectedSetReads && a.suspects
}
