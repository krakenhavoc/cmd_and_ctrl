package game

// subtype_condition_footprint_9311.go — an intervening "if" that asks
// whether the item's controller controls a permanent of a subtype (#9311,
// ADR 0018's amendment for it): Ophiomancer's "if you control no Snakes".
//
// A board condition (FootprintCondBoard) reads the whole battlefield, so
// Ophiomancer asked beside every token maker. What "you control no Snakes"
// reads is the set of permanents of those subtypes its controller controls,
// which #8817's countedTypesConflictLocked already weighs for
// FootprintCounterOnEachPermanentOfSubtypes: another item changes it only
// by putting a permanent that could have one of the types onto the
// battlefield under that player, by giving a permanent a type, by changing
// who controls a permanent, or by changing a permanent while a static on
// the board could give or take a type. A permanent already in the set is an
// object the condition reads, so an item that changes or removes it ties.

// FootprintCondControlsSubtype: whether the item's controller controls a
// permanent with one or more of the step's Subtypes, as the source's text
// names them (CR 612.2), read as the item resolves. The condition may ask
// either way ("a Snake", "no Snakes"); the read is the same.
const FootprintCondControlsSubtype FootprintCond = "controls_subtype"

// addControlsSubtypeConditionLocked adds a FootprintCondControlsSubtype
// read. It refuses a subtype a token can be treated as (Bin Chicken's Food
// and Junk, token_treatment.go), which no set of printed subtypes shows.
//
// Caller must hold g.mu.
func (g *Game) addControlsSubtypeConditionLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if len(s.Subtypes) == 0 {
		return false
	}
	words := g.TextReaderForEffect(t).TextSubtypes(s.Subtypes...)
	for _, w := range words {
		for _, pair := range tokenTreatmentPairs {
			if pair.partner(w) != "" {
				return false
			}
		}
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != t.Controller {
			continue
		}
		for _, w := range words {
			if c.HasSubtype(w) {
				a.reads[c.InstanceID] = true
				break
			}
		}
	}
	a.permanentSubtypeReads = append(a.permanentSubtypeReads, words...)
	return true
}
