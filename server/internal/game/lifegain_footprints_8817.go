package game

import "github.com/google/uuid"

// lifegain_footprints_8817.go — what the trigger-order check reads of five
// "whenever you gain life" rows that were closures (#8817, ADR 0018's
// amendment for it):
//
//   - FootprintCounterOnEachPermanentOfSubtypes: Blech, Loafing Pest;
//   - FootprintCountersOnSourceThenUntap: Prize Pig;
//   - FootprintStep.FullPartyN, on FootprintCounterOnTargets: The Destined
//     White Mage;
//   - FootprintStep.Keywords, on FootprintGrantTargets: Spider-Man, Peter
//     Parker.
//
// Heroic Feast needs none of these: FootprintCounterOnTargets already
// writes every chosen target.

const (
	// FootprintCounterOnEachPermanentOfSubtypes: N +1/+1 counters on each
	// permanent the item's controller controls with one or more of
	// Subtypes, as the source's text names them (CR 612.2), read as the
	// item resolves ("each Pest, Bat, Insect, Snake, and Spider you
	// control"). A permanent with two of them is one member of the set.
	// Unlike FootprintCounterOnEachSubtype it names one set by several
	// types, and a permanent in it need not be a creature.
	FootprintCounterOnEachPermanentOfSubtypes FootprintKind = "counter_on_each_permanent_of_subtypes"
	// FootprintCountersOnSourceThenUntap: some counters of kind Counter on
	// the item's source, then, at N or more of them, all of them come off
	// and the source untaps. Everything it reads and changes is the source
	// (its counters of that kind and whether it is tapped), so any other
	// item that touches the source ties with it, below the threshold and
	// above it. How many counters is the item's own (the life gained), so
	// two items of one source tie too: three then one leaves one counter,
	// one then three leaves none. The kind must be one no rule reads.
	FootprintCountersOnSourceThenUntap FootprintKind = "counters_on_source_then_untap"
)

// partySubtypes are the four creature types of a party (CR 700.8). They
// are the rules', not words of a card's text, so no text change moves
// them.
var partySubtypes = []string{"Cleric", "Rogue", "Warrior", "Wizard"}

// addCounterOnEachPermanentOfSubtypesLocked adds a
// FootprintCounterOnEachPermanentOfSubtypes step: each permanent in the
// set is written, and the set itself is read.
//
// Caller must hold g.mu.
func (g *Game) addCounterOnEachPermanentOfSubtypesLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if len(s.Subtypes) == 0 || s.N <= 0 || s.Counter != CounterPlusOne {
		return false
	}
	words := g.TextReaderForEffect(t).TextSubtypes(s.Subtypes...)
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller != t.Controller {
			continue
		}
		for _, w := range words {
			if c.HasSubtype(w) {
				a.reads[c.InstanceID] = true
				a.writes[c.InstanceID] = true
				a.countersOn[c.InstanceID] = true
				break
			}
		}
	}
	a.traitReads = true
	a.permanentSubtypeReads = append(a.permanentSubtypeReads, words...)
	a.emit(EventCounterPlaced)
	return true
}

// addCountersOnSourceThenUntapLocked adds a
// FootprintCountersOnSourceThenUntap step. The removal is a counter event
// as the placement is, and the untap is declared whether or not the count
// could reach N.
//
// Caller must hold g.mu.
func (g *Game) addCountersOnSourceThenUntapLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.N <= 0 || !inertCounterKind(s.Counter) {
		return false
	}
	a.ownReads = true
	a.reads[t.SourceCardID] = true
	a.countersOn[t.SourceCardID] = true
	if findBattlefieldCard(g, t.SourceCardID) != nil {
		a.writes[t.SourceCardID] = true
	}
	a.emit(EventCounterPlaced, EventUntapCard)
	return true
}

// addPartyRead records that the item asks whether its controller has
// a full party as it resolves (CR 700.8c). Which creatures are in the
// party is read by countedTypesConflictLocked: the entry of a creature
// with a party type is subtypeReads', and a counter on a creature already
// there changes nothing the party counts.
func (a *triggerAccess) addPartyRead() {
	a.partyReads = true
	a.subtypeReads = append(a.subtypeReads, partySubtypes...)
}

// countedTypesConflictLocked is accessesConflictLocked's question for a set
// b reads by type (FootprintCounterOnEachPermanentOfSubtypes, a party):
// whether a, resolving first, can change which permanents are in it.
//
//   - a puts a permanent with one of the types onto the battlefield under
//     b's controller, or gives a permanent a type. One an adder on the
//     board makes beside a's own token counts (entryJoinsReadSetLocked).
//   - a changes who controls a permanent: one that joins the set is not an
//     object b reads yet.
//   - b counts a party, and a takes a permanent off the battlefield. One in
//     b's other set is an object b reads, so that is an object tie.
//   - a changes something, and a static on the board could then give or
//     take a type (typesMayShiftLocked).
//   - a can take a player out of the game who owns a permanent b's
//     controller controls, or controls one b's controller owns: it leaves
//     with them or comes back (CR 800.4a).
//
// Caller must hold g.mu.
func (g *Game) countedTypesConflictLocked(a, b *triggerAccess, eliminable map[uuid.UUID]bool, statics func() layerStatics) triggerOrderWhy {
	if len(b.permanentSubtypeReads) == 0 && !b.partyReads {
		return triggerOrderWhy{}
	}
	what := "permanents by their types"
	if b.partyReads {
		what = "your party"
	}
	changed := triggerOrderWhy{reason: TriggerOrderReasonCondition, card: g.whyCardNameLocked(b.source), counts: what}
	if len(b.permanentSubtypeReads) > 0 && (a.grantsTypes || g.entryHasSubtypeLocked(a, b.controller, b.permanentSubtypeReads)) {
		return changed
	}
	if a.emits[EventControlChanged] {
		return changed
	}
	if b.partyReads && (a.emits[EventLTB] || a.mayPutCreatureCard() && statics().pt) {
		return changed
	}
	removes := false
	for _, p := range sortedIDs(eliminable) {
		if !g.accessCanEliminateLocked(a, p) {
			continue
		}
		removes = true
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Owner == p && c.Controller == b.controller || c.Owner == b.controller && c.Controller == p {
				return triggerOrderWhy{reason: TriggerOrderReasonElimination, player: p}
			}
		}
	}
	if (removes || a.writesAnything() && !(a.writesOnlyLife() && !statics().anyLife)) && g.typesMayShiftLocked(b) {
		return changed
	}
	return triggerOrderWhy{}
}

// entryHasSubtypeLocked reports whether a can put a permanent onto the
// battlefield under player p that could have one of subtypes, a creature
// or not.
//
// Caller must hold g.mu.
func (g *Game) entryHasSubtypeLocked(a *triggerAccess, p uuid.UUID, subtypes []string) bool {
	if a.emits[EventETB] && len(a.entries) == 0 {
		return true
	}
	entries := g.entriesWithAddersLocked(a)
	if len(entries) == 0 {
		return false
	}
	change := g.boardTypeChangesLocked()
	for _, e := range entries {
		if e.controller == p && e.mayHaveSubtype(subtypes, change.any()) {
			return true
		}
	}
	return false
}

// entriesWithAddersLocked is what a puts onto the battlefield with the
// token a token adder on the board makes beside each one a creates
// (tokenAdderEntriesLocked): Chatterfang's Squirrel beside a Treasure.
//
// Caller must hold g.mu.
func (g *Game) entriesWithAddersLocked(a *triggerAccess) []footprintEntry {
	return append(a.entries[:len(a.entries):len(a.entries)], g.tokenAdderEntriesLocked(a.emits)...)
}

// typesMayShiftLocked reports whether a static on the battlefield or an
// emblem could change which permanents are in the set b reads by type, as
// the board changes: one in layer 4 or a copy effect, whatever it reads
// ("each creature with a counter on it is a Zombie", "as long as you
// control three artifacts, this is a creature"). Two are read past. One
// that changes only subtypes (SubtypesOnly) gives land types (CR 205.3i:
// Dryad of the Ilysian Grove's basic ones, Dune Chanter's Deserts), which
// no set here names (TestSubtypesOnlyStaticsGiveOnlyLandTypes). A God's
// devotion only takes its own creature type away, so it matters only on a
// God that has one of the types.
//
// Caller must hold g.mu.
func (g *Game) typesMayShiftLocked(b *triggerAccess) bool {
	zones := []*Zone{g.Battlefield}
	for _, p := range g.Seats {
		if p != nil {
			zones = append(zones, p.Emblems)
		}
	}
	for _, z := range zones {
		if z == nil {
			continue
		}
		for i := range z.Cards {
			c := &z.Cards[i]
			key := catalogAbilityKeyOf(c)
			d := catalogDef(key)
			if d == nil || key == RingEmblemKey {
				// The Ring makes its bearer legendary, and no more.
				continue
			}
			for _, st := range d.Static {
				if st.Layer != Layer1Copy && (st.Layer != Layer4Type || st.SubtypesOnly) {
					continue
				}
				if st.SelfOnly && st.DevotionGateThreshold > 0 && !hasOneSubtype(c, b.subtypeReads) && !hasOneSubtype(c, b.permanentSubtypeReads) {
					continue
				}
				return true
			}
		}
	}
	return false
}

// hasOneSubtype reports a card with one or more of subtypes.
func hasOneSubtype(c *Card, subtypes []string) bool {
	for _, s := range subtypes {
		if c.HasSubtype(s) {
			return true
		}
	}
	return false
}

// countersAndGrantsCommuteOn is plusCountersCommuteOn for items that may
// also give their target a keyword that no counter step reads
// (sparesPlusCounters): Spider-Man's counter and indestructible beside
// Ajani's Pridemate's own counter on the same Pridemate. The object ends
// with the same counters and the same keyword, and nothing dies between
// the two items, so the keyword saves nothing in one order alone.
func countersAndGrantsCommuteOn(a, b *triggerAccess, id uuid.UUID) bool {
	x, y := *a, *b
	x.steps, y.steps = withoutSpareGrants(a.steps), withoutSpareGrants(b.steps)
	return plusCountersCommuteOn(&x, &y, id)
}

// withoutSpareGrants is steps without the grants sparesPlusCounters allows.
func withoutSpareGrants(steps []FootprintStep) []FootprintStep {
	out := make([]FootprintStep, 0, len(steps))
	for _, s := range steps {
		if !sparesPlusCounters(s) {
			out = append(out, s)
		}
	}
	return out
}

// sparesPlusCounters reports a grant of indestructible alone to the chosen
// targets. It stops only a destroy (CR 702.12b), so it changes neither
// whether a +1/+1 counter can be put on the object nor whether the object
// is a legal target. Hexproof, shroud or protection would.
func sparesPlusCounters(s FootprintStep) bool {
	return s.Kind == FootprintGrantTargets && len(s.Keywords) == 1 && s.Keywords[0] == "indestructible"
}

// thresholdAmountsDiffer reports a batch of one source's
// FootprintCountersOnSourceThenUntap items whose triggering events carry
// different amounts, and that source. Each adds its own amount and then
// checks the count, so they are not copies of one trigger: Prize Pig with
// none, after gains of 3 and of 1, keeps one ribbon or none.
func thresholdAmountsDiffer(items []*StackItem, accs []triggerAccess) (uuid.UUID, bool) {
	for i, t := range items {
		if t.Trigger == nil || items[0].Trigger == nil || t.Trigger.Event.Amount == items[0].Trigger.Event.Amount {
			continue
		}
		for _, s := range accs[i].steps {
			if s.Kind == FootprintCountersOnSourceThenUntap {
				return t.SourceCardID, true
			}
		}
	}
	return uuid.Nil, false
}
