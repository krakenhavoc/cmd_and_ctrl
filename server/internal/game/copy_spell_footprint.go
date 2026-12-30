package game

import (
	"slices"

	"github.com/google/uuid"
)

// copy_spell_footprint.go — the trigger-order check's reading of "copy
// that spell" on a cast trigger (FootprintCopyTriggeringSpell), and of a
// counter taken off the item's own source
// (FootprintRemoveCounterFromSource). ADR 0018's amendment for #8616.

// inertCounterKind reports a counter that does nothing by itself: no rule
// reads it, so taking one off changes only what a card's own text counts.
func inertCounterKind(kind string) bool {
	if kind == "" || IsKeywordCounter(kind) {
		return false
	}
	if _, _, pt := ParsePTCounter(kind); pt {
		return false
	}
	switch kind {
	case CounterPlusOne, CounterMinusOne, CounterLoyalty, CounterDefense, CounterLore, CounterStun,
		CounterShield, CounterFinality, CounterLevel, CounterTime, CounterFade, CounterAge, CounterCharge:
		return false
	}
	return true
}

// InertCounterKind is inertCounterKind for internal/legal, which asks it
// about a counter an activation's cost removes (#7787).
func InertCounterKind(kind string) bool { return inertCounterKind(kind) }

// lastCounterTakenLocked reports a permanent whose last counter of some
// kind the batch's FootprintRemoveCounterFromSource steps could take
// between them. A static of its own can turn off there (Arixmethes stops
// being a land), partway through the batch, which the other items'
// footprints don't account for.
//
// Caller must hold g.mu.
func (g *Game) lastCounterTakenLocked(accs []triggerAccess) (uuid.UUID, bool) {
	taken := map[uuid.UUID]map[string]int{}
	for i := range accs {
		for kind, n := range accs[i].takenCounters {
			id := accs[i].source
			if taken[id] == nil {
				taken[id] = map[string]int{}
			}
			taken[id][kind] += n
			c, ok := g.LookupCardForEffect(id)
			if have := c.Counters[kind]; !ok || (have > 0 && have <= taken[id][kind]) {
				return id, true
			}
		}
	}
	return uuid.Nil, false
}

// ownCounterThresholdCrossedLocked reports a permanent with a static
// that turns on at a count of its own counters
// (StaticAbility.WhileOwnCounterAtLeast, #8709) whose count the batch
// could carry across that count: Voice of the Blessed at three +1/+1
// counters gains flying from its fourth, and Beastmaster Ascension's
// anthem (StaticAbility.AnthemWhileOwnCounter, #10049) at six beside two
// of its quest counters. objectInertLocked (or, for the anthem,
// counterWriteInertLocked) sets the static aside, but it switches partway
// through the batch, which the other items' footprints don't account
// for. The count is known only for an item of the permanent's own whose
// every step is a counter on or off its source, or a step that touches
// no permanent; any other item that changes the permanent could change
// the count by an amount the check can't bound, so it keeps the prompt.
//
// Caller must hold g.mu.
func (g *Game) ownCounterThresholdCrossedLocked(accs []triggerAccess) (uuid.UUID, bool) {
	if g.Battlefield == nil {
		return uuid.Nil, false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		d := catalogDef(catalogAbilityKeyOf(c))
		if d == nil {
			continue
		}
		for _, st := range d.Static {
			kind, n := st.WhileOwnCounter, st.WhileOwnCounterAtLeast
			if st.AnthemWhileOwnCounter != "" {
				// A threshold anthem (#10049): the same count, read the
				// same way, whatever the static reaches.
				kind, n = st.AnthemWhileOwnCounter, st.AnthemWhileOwnCounterAtLeast
			}
			if kind == "" || n <= 1 {
				continue
			}
			have := c.Counters[kind]
			low, high := have, have
			// A replacement that adds counters as they are placed
			// (Hardened Scales, Doubling Season) adds more than the
			// footprints say (#8723).
			if have < n && g.counterPlacementReplacedLocked() {
				for j := range accs {
					if accs[j].writes[c.InstanceID] || accs[j].countersOn[c.InstanceID] {
						return c.InstanceID, true
					}
				}
			}
			for j := range accs {
				a := &accs[j]
				if !a.writes[c.InstanceID] && !a.countersOn[c.InstanceID] {
					continue
				}
				if a.source != c.InstanceID || !stepsOnlyCountSource(a.steps) {
					// Another item's counters, when every step it has
					// adds a known number of them or touches only
					// players (#8723): Cathars' Crusade's one.
					add, known := countersAddedTo(a, c.InstanceID, kind)
					if !known {
						return c.InstanceID, true
					}
					high += add
					continue
				}
				high += a.sourceCounters[kind]
				low -= a.takenCounters[kind]
			}
			if (have < n) != (high < n) || (have < n) != (low < n) {
				return c.InstanceID, true
			}
		}
	}
	return uuid.Nil, false
}

// stepsOnlyCountSource reports a footprint whose steps change no
// permanent but by putting counters on its source or taking them off.
func stepsOnlyCountSource(steps []FootprintStep) bool {
	if len(steps) == 0 {
		return false
	}
	for _, s := range steps {
		switch s.Kind {
		case FootprintCounterOnSource, FootprintRemoveCounterFromSource,
			FootprintGainLife, FootprintLoseLife, FootprintLoseLifeEachOpponent, FootprintTargetPlayerLosesLife, FootprintDraw:
		default:
			return false
		}
	}
	return true
}

// addCopyTriggeringSpellLocked reads a FootprintCopyTriggeringSpell step
// into a. The copy is read off the spell as the item would copy it now,
// on the stack or as it last existed there (CR 608.2h).
//
// Caller must hold g.mu.
func (g *Game) addCopyTriggeringSpellLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if t.Trigger == nil || t.Trigger.Event.Kind != EventCast || s.Subtype == "" {
		return false
	}
	spell := t.Trigger.Event.CardID
	src, item, ok := g.stackSpellLocked(spell)
	if !ok {
		src, item, ok = g.lastKnownSpellLocked(spell)
	}
	if !ok || src.FaceDown || src.Layout == LayoutTransform || len(src.GrantedAbilities) > 0 || len(src.CopyLostAbilities) > 0 ||
		len(item.Targets) > 0 || len(item.Modes) > 0 || len(item.Spliced) > 0 || spellPrintsCantBeCopied(src) {
		return false
	}
	v := CopiableValuesOf(src)
	v.SetPowerToughness(s.N, s.N)
	v.AddCardType("Creature")
	v.AddSubtype(s.Subtype)
	src.setPrintedValues(v)
	src.effective = nil
	if src.IsLegendary() && g.legendCouldMeetCopyLocked(t, src.Name) {
		return false
	}
	// Two copies are of one spell, whichever is made first; each item
	// reads the spell its own event names.
	a.reads[spell] = true
	a.ownReads = true
	a.emit(EventSpellCopied, EventResolve)
	if d := catalogDef(catalogKeyOf(&src)); d != nil && (d.EntersWithCountersFromCast != nil || len(d.Replacements) > 0) {
		// The copy keeps the X and the costs paid (CR 707.10), so it
		// enters with the counters they give it.
		a.emit(EventCounterPlaced)
	}
	folded, ok := g.addTokenCopyLocked(a, t, src, footprintEntry{
		controller: t.Controller, nonland: footprintTemplateNonland(src), typeLine: src.TypeLine, token: true,
		power: s.N, powerKnown: true, changeling: templateHasChangeling(Card{Keywords: src.Keywords}),
	}, false)
	a.folded = append(a.folded, folded...)
	return ok
}

// legendCouldMeetCopyLocked reports whether a legendary token called name
// that t makes could share the battlefield with another of its name under
// t's controller before the batch is done (CR 704.5j): one is there now,
// or another waiting item copies the same spell.
//
// Caller must hold g.mu.
func (g *Game) legendCouldMeetCopyLocked(t *StackItem, name string) bool {
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == t.Controller && c.Name == name {
			return true
		}
	}
	return slices.ContainsFunc(g.PendingTriggers, func(o *StackItem) bool {
		return o != nil && o != t && o.ID != t.ID && o.Label == t.Label && o.Trigger != nil && o.Trigger.Event.CardID == t.Trigger.Event.CardID
	})
}
