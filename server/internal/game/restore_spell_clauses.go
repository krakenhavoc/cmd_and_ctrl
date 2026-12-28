package game

// restore_spell_clauses.go — a restored spell's target clause and modes
// are the ones of the face it was cast as (#9635).
//
// A saved stack item names its card by the bare oracle ID, which is the
// FIRST face of a split card, an adventure, an omen or a modal
// double-faced card. restoreStackItem rebuilds from that. The card beside
// the item knows the face (Card.ActiveFace, Card.Fused, a cast-as record,
// a copy's values), and its catalog key is what the announcement read, so
// the clauses are asked again under the key once the card is back. The
// file is unchanged: one saved before the fix is rebuilt the same way.

// respellClauses rebuilds a restored spell item's clauses under `key`, the
// catalog key of the spell as the stack held it. An ability, and a spell
// whose key is empty (a face-down spell has no text), is left as it is.
func respellClauses(item *StackItem, s *stackItemSnapshot, key string) {
	if item == nil || s == nil || s.Kind != StackItemSpell || key == "" {
		return
	}
	if s.HasTargetSpec && CatalogTargetSpec != nil {
		item.targetSpec = castTargetSpecForItem(key, item)
	}
	if s.HasModeSpec && CatalogModeSpec != nil {
		item.modeSpec = ModeSpecFor(key)
	}
}

// restoredSpellKeyLocked is the catalog key of the spell a restored item
// is: the resolving spell's as the stack held it (its card may already be
// in another zone, on its front face), else its card's.
//
// Caller owns g; the zones and Game.resolving are restored.
func (g *Game) restoredSpellKeyLocked(item *StackItem) string {
	if item == nil {
		return ""
	}
	if card, _, ok := g.resolvingSpellLocked(item.ID); ok {
		return catalogKeyOf(&card)
	}
	return g.oracleKeyOfStackItemLocked(item)
}

// respellRestoredItemsLocked runs respellClauses over every spell item the
// restore rebuilt beside its card: the stack, the resolution in progress
// with what it parked, and the spells that left the stack this turn. A
// copy's walk, an epic record and a delayed recast do it where they are
// rebuilt.
//
// Caller owns g; the zones and Game.resolving are restored.
func (g *Game) respellRestoredItemsLocked(s *GameSnapshot) {
	respell := func(item *StackItem, in *stackItemSnapshot) {
		respellClauses(item, in, g.restoredSpellKeyLocked(item))
	}
	for i := range s.StackMeta {
		item := g.StackMeta[s.StackMeta[i].ID]
		respellClauses(item, &s.StackMeta[i], g.oracleKeyOfStackItemLocked(item))
	}
	if r := g.resolving; r != nil && s.Resolving != nil {
		respell(r.item, &s.Resolving.Item)
	}
	if w := g.pausedModeWalk; w != nil && s.PausedModeWalk != nil {
		respell(w.item, &s.PausedModeWalk.Item)
	}
	for w, in := g.pausedStepWalk, s.PausedStepWalk; w != nil && in != nil; w, in = w.outer, in.Outer {
		respell(w.item, &in.Item)
	}
	if t := g.pausedResolutionTail; t != nil && s.PausedResolutionTail != nil {
		respell(t.item, &s.PausedResolutionTail.Item)
	}
	for i := range s.LastKnownStack {
		id := s.LastKnownStack[i].Card.InstanceID
		if rec, ok := g.lastKnownStack[id]; ok {
			respellClauses(&rec.item, &s.LastKnownStack[i].Item, catalogKeyOf(&rec.card))
			g.lastKnownStack[id] = rec
		}
	}
}
