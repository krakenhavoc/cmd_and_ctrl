package game

import (
	"slices"

	"github.com/google/uuid"
)

// finality_sacrifice_10216.go — #10216's Necromancy batch (trig176's audit,
// 176206 T12). The creature Necromancy returned had a finality counter, so
// the batch of its delayed sacrifice and Overseer of the Damned's Zombie
// asked "… has a finality counter, and the game can't rule out that one of
// these triggers puts it into a graveyard" (finalityCounterAtRiskLocked,
// #10120). The sacrifice is the step that moves it, and the step can say
// where it goes: CR 122.1h's replacement puts a permanent with a finality
// counter that would go to a graveyard from the battlefield into exile
// instead.
//
// So a sacrifice step (FootprintSacrificeTargets, FootprintSacrificeSource)
// reads a nontoken permanent it names that has a finality counter as
// exiled: it adds no card to its owner's graveyard, and when every
// permanent the step names is such a one, the leave is an exile
// (leaverExiled), which a row that sees only deaths excludes
// (LeaveWatch.DiesOnly). It is still sacrificed (EventSacrifice) and still
// leaves the battlefield (EventLTB, EventZoneMove), for the watchers of
// those. The permanent is then no longer at risk for
// finalityCounterAtRiskLocked: the one way the batch moves it is described.
// Another item that moves it writes it too, which is an object tie.
//
// A commander is read the way it was: its owner may put it into the command
// zone instead (CR 903.9a). Any other replacement on the board that watches
// zone moves is still read by the reactor rule.

// sacrificeExilesForFinalityLocked reports whether the sacrifice of c is
// read as an exile for its finality counter, and records c on a.
//
// Caller must hold g.mu.
func (g *Game) sacrificeExilesForFinalityLocked(a *triggerAccess, c *Card) bool {
	if c.Counters[CounterFinality] <= 0 || c.IsToken() || c.IsCommander {
		return false
	}
	a.finalityExiled = append(a.finalityExiled, c.InstanceID)
	return true
}

// allFinalityExiled reports whether every permanent a sacrifice step names
// is one it reads as exiled for its finality counter.
func allFinalityExiled(a *triggerAccess, leavers []uuid.UUID) bool {
	if len(leavers) == 0 {
		return false
	}
	for _, id := range leavers {
		if !slices.Contains(a.finalityExiled, id) {
			return false
		}
	}
	return true
}
