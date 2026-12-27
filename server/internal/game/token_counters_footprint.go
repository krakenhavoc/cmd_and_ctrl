package game

import "github.com/google/uuid"

// token_counters_footprint.go — two steps the trigger-order independence
// check reads (#8673, trig98):
//
//   - a FootprintCreateToken step that then puts +1/+1 counters on the
//     token it made (FootprintStep.TokenPlusOneCounters and
//     TokenCountersFromSpellMV): Deekah, Fractal Theorist's "create a 0/0
//     Fractal. Put X +1/+1 counters on it, where X is that spell's mana
//     value";
//   - FootprintTransformSourceAtCounters: Primal Amulet's "Then if there
//     are four or more charge counters on it, you may remove those
//     counters and transform it", described only while no order of the
//     batch can bring the source to the threshold.

// FootprintTransformSourceAtCounters: "then if this has N or more
// <Counter> counters on it, [you may remove them and] transform it"
// (Primal Amulet, #8673). The transform itself is not described: the
// step is accepted only while the source, with the counters this item's
// own FootprintCounterOnSource steps add, holds fewer than N, and the
// batch check (counterThresholdReachedLocked) still asks when the
// batch's items between them could reach N. Below the threshold the step
// reads the source's counters and does nothing else. The item stays
// interchangeable with a copy of itself (it sets no ownReads): two such
// items of one source that can't reach N each put one counter on it.
const FootprintTransformSourceAtCounters FootprintKind = "transform_source_at_counters"

// addTokenCountersLocked reads the "put N +1/+1 counters on it" half of a
// FootprintCreateToken step into a, after the token's entry was added.
// N is the step's TokenPlusOneCounters, or the triggering spell's mana
// value as the item would read it now (on the stack or as it last
// existed there, CR 608.2h) for TokenCountersFromSpellMV. No described
// step changes a spell on the stack, so no other item of the batch can
// change that number. The counters go on the new token only, which no
// other item can name, so the step emits EventCounterPlaced without
// saying where (batchCounters.unknown): a counter watcher on the board
// keeps the batch asking. The token's power at its entry stays what the
// template says, but it doesn't stay there, so it is no longer known.
//
// Refused when N is 0 or less: the token is then a 0/0 that dies to
// state-based actions after the item resolves (CR 704.5f), and its death
// triggers would land partway through the batch, which no step declares
// (ThisGetsUntilEOT's negative pump is refused for the same reason).
//
// Caller must hold g.mu.
func (g *Game) addTokenCountersLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	n := s.TokenPlusOneCounters
	if s.TokenCountersFromSpellMV {
		if t.Trigger == nil || (t.Trigger.Event.Kind != EventCast && t.Trigger.Event.Kind != EventSpellCopied) {
			return false
		}
		mv, ok := g.LastKnownSpellManaValueForEffect(t.Trigger.Event.CardID)
		if !ok {
			return false
		}
		a.reads[t.Trigger.Event.CardID] = true
		n = mv
	}
	if n <= 0 || len(a.entries) == 0 {
		return false
	}
	a.entries[len(a.entries)-1].powerKnown = false
	a.emit(EventCounterPlaced)
	return true
}

// addTransformAtCountersLocked reads a FootprintTransformSourceAtCounters
// step into a.
//
// Caller must hold g.mu.
func (g *Game) addTransformAtCountersLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.Counter == "" || s.N <= 0 {
		return false
	}
	a.reads[t.SourceCardID] = true
	z := g.findCardZoneLocked(t.SourceCardID)
	if z == nil || z.Kind != ZoneBattlefield {
		// Gone: no counter was put on it, and nothing transforms.
		return true
	}
	c, ok := g.LookupCardForEffect(t.SourceCardID)
	if !ok || c.Counters[s.Counter]+a.sourceCounters[s.Counter] >= s.N {
		return false
	}
	// A replacement that adds counters (Doubling Season, Hardened
	// Scales) could put more on it than the steps say.
	if g.counterPlacementReplacedLocked() {
		return false
	}
	if a.counterThresholds == nil {
		a.counterThresholds = map[string]int{}
	}
	if have, set := a.counterThresholds[s.Counter]; !set || s.N < have {
		a.counterThresholds[s.Counter] = s.N
	}
	return true
}

// counterPlacementReplacedLocked reports a replacement on the battlefield
// that watches counters being put, other than one that applies only to
// its own object's entry: it could change how many a step puts.
//
// Caller must hold g.mu.
func (g *Game) counterPlacementReplacedLocked() bool {
	if CatalogReplacements == nil || g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(&g.Battlefield.Cards[i])) {
			if !r.EntryOnly && (len(r.Watches) == 0 || triggerWatches(r.Watches, EventCounterPlaced)) {
				return true
			}
		}
	}
	return false
}

// counterThresholdReachedLocked reports a source whose
// FootprintTransformSourceAtCounters threshold the batch's items could
// reach between them: its counters now, plus every counter of that kind
// the batch's items put on it. An item of another source that puts
// counters on it (a proliferate, a targeted counter), or an item of the
// same source that puts counters on it without counting them
// (sourceCounters), could add any number, so it counts as reaching it.
//
// Caller must hold g.mu.
func (g *Game) counterThresholdReachedLocked(accs []triggerAccess) (uuid.UUID, bool) {
	for i := range accs {
		id := accs[i].source
		for kind, n := range accs[i].counterThresholds {
			c, ok := g.LookupCardForEffect(id)
			if !ok {
				return id, true
			}
			total := c.Counters[kind]
			for j := range accs {
				if !accs[j].countersOn[id] {
					continue
				}
				if accs[j].source != id || len(accs[j].sourceCounters) == 0 {
					return id, true
				}
				total += accs[j].sourceCounters[kind]
			}
			if total >= n {
				return id, true
			}
		}
	}
	return uuid.Nil, false
}
