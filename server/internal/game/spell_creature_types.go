package game

import (
	"slices"
	"sort"
)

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
	type rec struct {
		ts  int64
		mod Mod
	}
	var recs []rec
	for i := range g.ScopedEffects {
		e := &g.ScopedEffects[i]
		if !pinsStackObject(e.Affected, c.InstanceID, c.ObjectEpoch) {
			continue
		}
		for _, m := range e.Mods {
			// S9-15 (#6479): "becomes a Zombie in addition to its other
			// types" (Halana and Alena and Gisa and Geralf) adds a subtype
			// to the spell, in timestamp order with any set (CR 613.7).
			if m.Kind == ModSetCreatureTypes || m.Kind == ModAddSubtypes {
				recs = append(recs, rec{e.Timestamp, m})
			}
		}
	}
	if len(recs) == 0 {
		return nil, false
	}
	sort.SliceStable(recs, func(i, j int) bool { return recs[i].ts < recs[j].ts })
	ch := effectiveOf(c)
	ch.Subtypes = copyStrings(ch.Subtypes)
	for _, r := range recs {
		if r.mod.Kind == ModSetCreatureTypes {
			ch.setCreatureTypes(r.mod.Subtypes)
			continue
		}
		for _, sub := range r.mod.Subtypes {
			if !slices.Contains(ch.Subtypes, sub) {
				ch.Subtypes = append(ch.Subtypes, sub)
			}
		}
	}
	return ch.Subtypes, true
}
