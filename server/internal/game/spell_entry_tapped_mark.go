package game

// spell_entry_tapped_mark.go — "that creature enters tapped", given to a
// creature spell that is ALREADY on the stack by an effect (Loch Larent's
// boon: "When you cast a creature spell, that creature enters tapped and
// with a stun counter on it", S82 GAP7 f101, #6479).
//
// The read side is StackItem.EntersTapped, which the resolution seeds onto
// the entry event so the permanent enters tapped through the CR 614
// pipeline. This is the second writer beside the cast permission, shaped
// like MarkSpellEntersWithCountersForEffect: the mark lives on the spell
// object, so it ends with it (CR 400.7), and a copy put onto the stack is
// never marked (CR 707.10). A copy that was cast (CR 707.12) is.

// MarkSpellEntersTappedForEffect gives the spell `spell` on the stack
// "enters tapped". It reports false, and writes nothing, when the ref is not
// a spell still on the stack as that same object, or when it is a copy that
// was not cast.
//
// Caller must hold g.mu (write).
func (g *Game) MarkSpellEntersTappedForEffect(spell ObjectRef) bool {
	item := g.StackMeta[spell.ID]
	card := g.spellCardOnStackLocked(spell.ID)
	if item == nil || card == nil || (item.IsCopy && !item.WasCast()) || item.Kind != StackItemSpell {
		return false
	}
	if spell.Epoch >= 0 && card.ObjectEpoch != spell.Epoch {
		return false
	}
	item.EntersTapped = true
	return true
}
