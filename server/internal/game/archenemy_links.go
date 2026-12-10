package game

import "github.com/google/uuid"

// archenemy_links.go — dropping the delayed abilities a scheme set up (My
// Undead Horde Awakens, GAP7 batch f220, seam S7-19, ADR 0231, #6479).

// DropDelayedTriggersFromSourceForEffect removes every queued delayed trigger
// whose source is the card `source`: the links an ongoing scheme made to the
// creatures it put onto the battlefield (CR 607.2e) end with the scheme, so a
// later set in motion of the same card, a new object (CR 400.7), starts with
// none. A delayed trigger that is firing as this runs has already left the
// queue.
//
// Caller must hold g.mu (write).
func (g *Game) DropDelayedTriggersFromSourceForEffect(source uuid.UUID) {
	kept := make([]*DelayedTrigger, 0, len(g.DelayedTriggers))
	for _, dt := range g.DelayedTriggers {
		if dt != nil && dt.SourceCardID == source {
			continue
		}
		kept = append(kept, dt)
	}
	g.DelayedTriggers = kept
}
