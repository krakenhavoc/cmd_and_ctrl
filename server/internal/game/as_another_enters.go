package game

import (
	"slices"

	"github.com/google/uuid"
)

// as_another_enters.go — an "As a <kind> enters" clause of a permanent
// that applies to ANOTHER permanent's entry (S82 GAP11 seam S11-14,
// #6479).
//
//	Naming Screen  "As a creature token you control enters, name it using
//	                up to four letters."
//
// CR 614.1c makes "as [a permanent] enters" a replacement effect, and CR
// 614.12 says which ones apply to a permanent's entry: those of the
// permanent itself and of objects already on the battlefield. Spec.AsEnters
// (CardDef.AsEnters) is the entering card's own clause; this is the other
// half, CardDef.AsAnotherEnters, the clause of a permanent that was already
// there. It runs where AsEnters runs (fireETBHookLocked), once per entering
// permanent, for every permanent on the battlefield that has one, in
// battlefield order; a choice it asks is queued as AsEnters' choices are
// (choose_card_name.go explains why an "as enters" choice is an enter
// hook). The source is not run for its own entry, and a face-down source
// has no catalog key (CR 708.2a) and runs nothing.
//
// Data, not a stored closure: the clause is looked up by the source's
// catalog key at the moment of the entry; nothing is kept on Game.

// runAsAnotherEntersLocked runs every battlefield permanent's
// AsAnotherEnters clause for the permanent `entering`. Caller must hold
// g.mu.
func (g *Game) runAsAnotherEntersLocked(entering uuid.UUID) {
	if CatalogLookup == nil || g.Battlefield == nil {
		return
	}
	type clause struct {
		source uuid.UUID
		run    func(g *Game, sourceID, enteringID uuid.UUID) error
	}
	var clauses []clause
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID == entering || c.FaceDown || slices.Contains(g.arriving, c.InstanceID) {
			continue
		}
		if d := catalogDef(catalogKeyOf(c)); d != nil && d.AsAnotherEnters != nil {
			clauses = append(clauses, clause{source: c.InstanceID, run: d.AsAnotherEnters})
		}
	}
	for _, cl := range clauses {
		if err := cl.run(g, cl.source, entering); err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, Source: cl.source, ErrorMsg: err.Error()})
		}
	}
}
