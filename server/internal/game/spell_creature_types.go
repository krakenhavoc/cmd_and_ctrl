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
		// S8-32 (Wickerwing Effigy): "it becomes a black Bird in
		// addition to its other colors and types": addSubtypes records
		// pinned to the spell, applied after a set with an earlier
		// timestamp and dropped by a later one (CR 613.7).
		adds []timedSubtypes
	)
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if !pinsStackObject(e.Affected, c.InstanceID, c.ObjectEpoch) {
			continue
		}
		for _, m := range e.Mods {
			switch m.Kind {
			case ModAddSubtypes:
				adds = append(adds, timedSubtypes{ts: e.Timestamp, subtypes: m.Subtypes})
			case ModSetCreatureTypes:
				if found && e.Timestamp < ts {
					continue
				}
				types, ts, found = m.Subtypes, e.Timestamp, true
			}
		}
	}
	if !found && len(adds) == 0 {
		return nil, false
	}
	ch := effectiveOf(c)
	ch.Subtypes = copyStrings(ch.Subtypes)
	if found {
		ch.setCreatureTypes(types)
	}
	for _, a := range adds {
		if found && a.ts < ts {
			continue
		}
		for _, s := range a.subtypes {
			if !typeListHas(ch.Subtypes, s) {
				ch.Subtypes = append(ch.Subtypes, s)
			}
		}
	}
	return ch.Subtypes, true
}

// timedSubtypes is one addSubtypes record's subtypes and timestamp.
type timedSubtypes struct {
	ts       int64
	subtypes []string
}
