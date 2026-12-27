package game

import "github.com/google/uuid"

// footprint_return_by_experience.go — FootprintReturnTargetByExperience
// (Meren of Clan Nel Toth's end step, #8581).

// addReturnTargetByExperienceStepLocked adds a
// FootprintReturnTargetByExperience step: the controller's experience
// counters are read, and each listed card still in a graveyard goes
// where those counters send it now. While no other item of the batch
// gives a player counters (accessesConflictLocked's experience rule),
// that is where it goes when the item resolves too.
//
// Caller must hold g.mu.
func (g *Game) addReturnTargetByExperienceStepLocked(a *triggerAccess, you uuid.UUID, targets []uuid.UUID) bool {
	p := g.playerByIDLocked(you)
	if p == nil || p.Eliminated {
		return false
	}
	a.experienceReads[you] = true
	exp := p.Counters[CounterExperience]
	var toBattlefield []uuid.UUID
	toHand := false
	for _, id := range targets {
		if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneGraveyard {
			continue
		}
		c, ok := g.LookupCardForEffect(id)
		if !ok {
			continue
		}
		if c.ManaValue() <= exp {
			toBattlefield = append(toBattlefield, id)
			continue
		}
		// FootprintReturnToHandTargets' graveyard leg.
		a.writes[id] = true
		if !c.IsToken() {
			a.cards[c.Owner] = true
		}
		toHand = true
	}
	if toHand {
		a.emit(EventZoneMove)
	}
	return g.addReturnFromGraveyardStepLocked(a, toBattlefield)
}
