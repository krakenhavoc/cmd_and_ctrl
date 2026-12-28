package game

import "github.com/google/uuid"

// target_object.go — which OBJECT each target was as it was chosen.
//
// A card keeps its instance ID when it changes zones, so the ID in a
// TargetRef cannot tell a creature from the new object it becomes when it
// dies and returns (CR 400.7: undying, persist, Undying Evil). A spell that
// targeted the first one has no claim on the second. StackItem.TargetObjects
// records the epoch each targeted card had, and the CR 608.2b re-check
// refuses one that has moved on since.

// recordTargetObjectsLocked records, on the stack item, the object each
// newly chosen card target is. A pick of a card already listed replaces its
// entry. Caller must hold g.mu.
func (g *Game) recordTargetObjectsLocked(itemID uuid.UUID, targets []TargetRef) {
	item := g.StackMeta[itemID]
	if item == nil {
		return
	}
	var out []ObjectRef
	for _, t := range targets {
		if t.Kind != TargetCard {
			continue
		}
		z, pos := g.locateCardLocked(t.ID)
		if z == nil {
			// An ability on the stack is no card, and never comes back.
			continue
		}
		out = append(out, ObjectRef{ID: t.ID, Epoch: z.Cards[pos].ObjectEpoch})
	}
	for _, old := range item.TargetObjects {
		if !objectRefsName(out, old.ID) && targetsNameCard(item.Targets, old.ID) {
			out = append(out, old)
		}
	}
	item.TargetObjects = out
}

// targetIsNewObjectLocked reports whether the card the ref names is no
// longer the object that was targeted. False for an item with no record of
// it: a restore point written before the record, or an item whose targets
// were not announced. Caller must hold g.mu.
func (g *Game) targetIsNewObjectLocked(item *StackItem, ref TargetRef) bool {
	if item == nil || ref.Kind != TargetCard {
		return false
	}
	for _, o := range item.TargetObjects {
		if o.ID != ref.ID {
			continue
		}
		z, pos := g.locateCardLocked(ref.ID)
		return z != nil && z.Cards[pos].ObjectEpoch != o.Epoch
	}
	return false
}

func objectRefsName(refs []ObjectRef, id uuid.UUID) bool {
	for _, r := range refs {
		if r.ID == id {
			return true
		}
	}
	return false
}

func targetsNameCard(targets []TargetRef, id uuid.UUID) bool {
	for _, t := range targets {
		if t.Kind == TargetCard && t.ID == id {
			return true
		}
	}
	return false
}
