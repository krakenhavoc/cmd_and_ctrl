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

// settleSpellTargetsLocked and settleAbilityTargetsLocked decide, as an item
// begins to resolve, which of its targets are illegal (CR 608.2b), and drop
// the record of the objects they were. From here on only the resolution
// itself moves them, and a permanent it exiles and returns is still the one
// its later instructions mean.
//
// A spell keeps its target clauses for as long as it resolves, so only the
// targets that are new objects are noted; an ability's later step may have
// lost them (AskedItem), so every illegal target is. Caller must hold g.mu.
func (g *Game) settleSpellTargetsLocked(item *StackItem) {
	g.settleTargetsLocked(item, g.targetIsNewObjectLocked)
}

func (g *Game) settleAbilityTargetsLocked(item *StackItem) {
	g.settleTargetsLocked(item, func(item *StackItem, t TargetRef) bool {
		return !g.TargetStillLegalForEffect(item, t)
	})
}

func (g *Game) settleTargetsLocked(item *StackItem, illegal func(*StackItem, TargetRef) bool) {
	var out []TargetRef
	for _, t := range item.Targets {
		if illegal(item, t) {
			out = append(out, t)
		}
	}
	item.IllegalTargets = out
	item.TargetObjects = nil
}

// targetWasIllegal reports whether the ref was already illegal as the item
// began to resolve. One that was does not become legal again part-way.
func (item *StackItem) targetWasIllegal(ref TargetRef) bool {
	if item == nil {
		return false
	}
	for _, t := range item.IllegalTargets {
		if t == ref {
			return true
		}
	}
	return false
}
