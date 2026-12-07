package game

import "github.com/google/uuid"

// devoured_event.go — "whenever a creature you control is devoured" (Kresh
// the Bloodbraided Avatar, S8-30, #6479).
//
// A devour sacrifice (CR 702.82a: "As this object enters, you may sacrifice
// any number of creatures") is an ordinary sacrifice through the entry
// choice (EntryCardChoice with Devour or DevourX), so its EventSacrifice
// does not say it was a devour. EventDevoured says so: one event per
// creature the devour sacrifices, emitted as the sacrifice is made, with the
// creature's power as it last existed on the battlefield (CR 608.2h), read
// just before it leaves. Actor is the creature's controller, CardID the
// creature, Source the devouring object and Amount the power. A creature
// that can't be sacrificed is not devoured and emits nothing.
//
// An engine-internal kind, as EventInvestigate is: the sacrifice already
// has its log line, so it is not on the wire.

// EventDevoured records that a creature was devoured (CR 702.82a).
const EventDevoured EventKind = "devoured"

// emitDevouredLocked emits EventDevoured for each of ids that the devour
// will really sacrifice. Caller must hold g.mu in write mode.
func (g *Game) emitDevouredLocked(source uuid.UUID, ids []uuid.UUID) {
	for _, id := range g.sacrificeableLocked(g.unprotectedFromSacrificeLocked(ids)) {
		c := findBattlefieldCard(g, id)
		if c == nil {
			continue
		}
		g.EmitEvent(Event{Kind: EventDevoured, Actor: c.Controller, CardID: id, Source: source, Amount: c.Effective().Power})
	}
}
