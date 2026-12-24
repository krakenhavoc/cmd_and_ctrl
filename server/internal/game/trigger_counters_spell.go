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
