package game

import "github.com/google/uuid"

// vanishing_tick_footprint_10216.go — the trigger-order check's reading of
// vanishing's upkeep trigger (CR 702.63a, #10216): "remove a time counter
// from it" on a permanent. It is FootprintRemoveTimeCounterFromSource,
// suspend's tick (#8488), read on the battlefield instead of in exile.
// FootprintRemoveCounterFromSource refuses a time counter
// (inertCounterKind), because suspend and vanishing's last-counter
// sacrifice read it.

// addVanishingTickLocked adds a FootprintRemoveTimeCounterFromSource step
// whose source c is on the battlefield. The source is read and written,
// and its counters, and the removal announces EventCounterPlaced. It is
// refused:
//   - with exactly one time counter on c: taking it triggers vanishing's
//     "when the last is removed, sacrifice it", which resolves before the
//     rest of the batch;
//   - while c has a static ability of its own that doesn't declare
//     ReadsCreaturesOnly, which could read the count (Deep Forest Hermit's
//     Squirrel anthem declares it);
//   - while a permanent linked to c is on the battlefield (CR 607.1d), as
//     fading's step is.
//
// With no time counter on c the body does nothing (the intervening "if",
// CR 603.4).
//
// Caller must hold g.mu.
func (g *Game) addVanishingTickLocked(a *triggerAccess, t *StackItem, c Card) bool {
	src := t.SourceCardID
	a.reads[src] = true
	a.countersOn[src] = true
	switch n := c.Counters[CounterTime]; {
	case n <= 0:
		return true
	case n == 1:
		return false
	}
	if d := catalogDef(catalogAbilityKeyOf(&c)); d != nil {
		for i := range d.Static {
			if !d.Static[i].ReadsCreaturesOnly {
				return false
			}
		}
	}
	for i := range g.Battlefield.Cards {
		if l := g.Battlefield.Cards[i].CreatedWith; l.ID == src {
			return false
		}
	}
	a.writes[src] = true
	a.timeTick = src
	a.emit(EventCounterPlaced)
	return true
}

// onlyTimeTickOn reports an item whose one change to the object id is
// vanishing's upkeep removal of a time counter from it: it writes nothing
// else and announces nothing but that counter event. The tick refused a
// source with a static that could read the count, so the removal changes
// no rule the other items resolve under; the source's own counter rows
// are reactors, read apart (lastCounterRemovedSetAside).
func (a *triggerAccess) onlyTimeTickOn(id uuid.UUID) bool {
	if a.timeTick != id || id == uuid.Nil || len(a.writes) != 1 || len(a.pumped) > 0 {
		return false
	}
	for k := range a.emits {
		if k != EventCounterPlaced {
			return false
		}
	}
	return true
}
