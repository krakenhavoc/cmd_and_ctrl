package game

import "github.com/google/uuid"

// trigger_counters_spell.go is #7855: the spell a pending "counter that
// spell" trigger will counter.
//
// Chalice of the Void's trigger has no target: it counters the spell
// whose cast triggered it (item.Trigger.Event.CardID). The stack view
// carried nothing that said so, so a reader of the view saw Swords to
// Plowshares at a creature and not the Chalice trigger above it that
// counters the Swords. A row that declares CountersEventSpell names that
// spell here.

// CounteredSpellForEffect is the stack id of the spell triggered item it
// will counter as it resolves, when its catalog row declares
// CountersEventSpell and that spell is still on the stack. Caller holds
// g.mu.
func (g *Game) CounteredSpellForEffect(it *StackItem) (uuid.UUID, bool) {
	if it == nil || it.Kind != StackItemTriggered || it.Trigger == nil || it.Params.Ability == nil {
		return uuid.Nil, false
	}
	if it.Trigger.Event.Kind != EventCast {
		return uuid.Nil, false
	}
	row, ok := triggeredAbilityFromRef(*it.Params.Ability)
	if !ok || !row.CountersEventSpell {
		return uuid.Nil, false
	}
	id := it.Trigger.Event.CardID
	if spell := g.StackMeta[id]; spell == nil || spell.Kind != StackItemSpell {
		return uuid.Nil, false
	}
	return id, true
}

// FaceDownWardBodyKey is the body key of the ward {2} a disguised or
// cloaked permanent has (CR 702.168a, 701.58a): effects/manifest.go
// registers its body under it. An on-disk identity, never renamed.
const FaceDownWardBodyKey = "facedown/ward"

// CounteredItemForEffect is the stack id of the seat-visible spell or
// ability a pending triggered item will counter as it resolves, when it
// has no target to say so (#8254): a CountersEventSpell row's spell
// (CounteredSpellForEffect), or a CountersEventItem row's targeting spell
// or ability (ward, CR 702.21a: item.Trigger.Event.StackItemID) or the
// face-down ward's (#8269), while that item is still on the stack. A
// ward's counter waits on a payment, so the item may yet resolve; the
// answer is what the trigger is aimed at, not what will happen. Caller
// holds g.mu.
func (g *Game) CounteredItemForEffect(it *StackItem) (uuid.UUID, bool) {
	if id, ok := g.CounteredSpellForEffect(it); ok {
		return id, true
	}
	if it == nil || it.Kind != StackItemTriggered || it.Trigger == nil {
		return uuid.Nil, false
	}
	if it.Trigger.Event.Kind != EventBecomesTarget {
		return uuid.Nil, false
	}
	// #8269: a face-down permanent's ward {2} is a keyed body, not a
	// catalog row, so it declares nothing and is named by its key.
	if it.Body != FaceDownWardBodyKey {
		if it.Params.Ability == nil {
			return uuid.Nil, false
		}
		row, ok := triggeredAbilityFromRef(*it.Params.Ability)
		if !ok || !row.CountersEventItem {
			return uuid.Nil, false
		}
	}
	id := it.Trigger.Event.StackItemID
	if id == uuid.Nil || g.StackMeta[id] == nil {
		return uuid.Nil, false
	}
	return id, true
}
