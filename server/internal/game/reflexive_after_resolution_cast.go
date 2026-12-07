package game

import "github.com/google/uuid"

// reflexive_after_resolution_cast.go — S82 GAP9 seam S9-15 (#6479): "You may
// choose a creature card from among them and cast it. When you do, it gains
// haste, …" (Halana and Alena and Gisa and Geralf).
//
// The cast is made during the resolution through the resolution_cast prompt
// (CR 608.2g), and the rest of the resolution runs from that prompt's keyed
// continuation (ResolutionCastOffer.Then), which is handed the cards that
// were cast but no stack item. "When you do" is a reflexive trigger
// (CR 603.12) whose parent is the ability still resolving, and that ability
// is the one in the resolving slot (resolving_item.go): a resolution_cast
// prompt blocks the table, so the slot is the asking ability's until its
// resolution is over. This is QueueReflexiveTriggerForEffect for that
// parent, named by its source so a continuation can never attach a trigger
// to some other resolution. Plain data: the trigger is a registered body.

// QueueReflexiveTriggerFromResolvingForEffect queues rt with the item now
// resolving as its parent, when that item's source is `source`. Reports
// whether it was queued: false when nothing is resolving, the resolving item
// is another source's, or rt names no body.
//
// Caller must hold g.mu (write).
func (g *Game) QueueReflexiveTriggerFromResolvingForEffect(source uuid.UUID, rt ReflexiveTrigger) bool {
	r := g.resolving
	if r == nil || r.item == nil || source == uuid.Nil || r.item.SourceCardID != source {
		return false
	}
	return g.QueueReflexiveTriggerForEffect(r.item, rt)
}
