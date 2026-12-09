package game

import "github.com/google/uuid"

// fully_stationed.go — "fully station" (S82 GAP11 seam S11-14, #6479).
//
//	Pirk, Heroic Captain  "Whenever you fully station a Spacecraft, draw a
//	                       card. (A Spacecraft is fully stationed when you
//	                       unlock its highest station number.)"
//
// CR 721.2: a station symbol "{N+}" is a static ability that works while
// the permanent has N or more charge counters. A Spacecraft's station
// numbers are its catalog rows' charge-counter gates
// (Designation{Kind: DesignationChargeCounters}), so the highest one is data
// read off the rows by the card's catalog key: nothing is stored on the
// card, and a token's rows are its token template's. A Spacecraft is fully
// stationed when a placement of charge counters takes it from below its
// highest number to at least it; applyCounterByLocked emits
// EventFullyStationed then.

// HighestStationNumber is the highest {N+} station number among the
// object's rows (statics, activated and triggered abilities), or 0 for an
// object with none. A mana ability's station symbol is its StationNumber. A face-down object has no catalog key (CR 708.2a).
func HighestStationNumber(c *Card) int {
	if c == nil || c.FaceDown {
		return 0
	}
	key := catalogKeyOf(c)
	if key == "" {
		return 0
	}
	hi := 0
	take := func(d Designation) {
		if d.Kind == DesignationChargeCounters && d.N > hi {
			hi = d.N
		}
	}
	if CatalogStaticAbilities != nil {
		for _, s := range CatalogStaticAbilities(key) {
			take(s.ActiveWhen)
		}
	}
	if CatalogActivatedAbilities != nil {
		for _, a := range CatalogActivatedAbilities(key) {
			take(a.ActiveWhen)
		}
	}
	if CatalogManaAbilities != nil {
		for _, m := range CatalogManaAbilities(key) {
			if m.StationNumber > hi {
				hi = m.StationNumber
			}
		}
	}
	if CatalogTriggers != nil {
		for _, t := range CatalogTriggers(key) {
			take(t.ActiveWhen)
		}
	}
	return hi
}

// emitFullyStationedLocked emits EventFullyStationed when a Spacecraft's
// charge counters went from `before` to `after` across its highest station
// number. Caller must hold g.mu.
func (g *Game) emitFullyStationedLocked(c *Card, before, after int, placer, source uuid.UUID) {
	if !c.HasSubtype("Spacecraft") {
		return
	}
	hi := HighestStationNumber(c)
	if hi <= 0 || before >= hi || after < hi {
		return
	}
	g.EmitEvent(Event{
		Kind:   EventFullyStationed,
		Target: c.InstanceID,
		CardID: c.InstanceID,
		Actor:  placer,
		Source: source,
		Amount: hi,
	})
}
