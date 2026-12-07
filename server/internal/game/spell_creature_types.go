package game

// spell_creature_types.go — layer 4 creature types for SPELLS (S8-32):
// "Whenever you cast a creature spell from your graveyard, it becomes a
// black Zombie Knight" (Haakon, Stromgald Scourge Avatar). The colour half
// is spell_colors.go's; this is the same shape for a setCreatureTypes
// record pinned to a spell: the stack step of the layer pass materialises
// the spell's resulting subtypes onto the stack card (Card.stackSubtypes),
// which HasSubtype and Effective() read in place of the printed ones, and
// a permanent spell hands the record to the permanent it becomes (CR
// 400.7a), where the battlefield pass applies it in layer 4.

// spellSetCreatureTypesLocked is the subtypes the pinned setCreatureTypes
// records give the spell `c`: its printed subtypes with the latest
// record's creature types in place of its own (CR 205.1b), and true;
// false when none does.
//
// Caller must hold g.mu (write).
func (g *Game) spellSetCreatureTypesLocked(c *Card) ([]string, bool) {
	var (
		types []string
		ts    int64
		found bool
	)
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if !pinsStackObject(e.Affected, c.InstanceID, c.ObjectEpoch) {
			continue
		}
		for _, m := range e.Mods {
			if m.Kind != ModSetCreatureTypes || (found && e.Timestamp < ts) {
				continue
			}
			types, ts, found = m.Subtypes, e.Timestamp, true
		}
	}
	if !found {
		return nil, false
	}
	ch := effectiveOf(c)
	ch.Subtypes = copyStrings(ch.Subtypes)
	ch.setCreatureTypes(types)
	return ch.Subtypes, true
}
