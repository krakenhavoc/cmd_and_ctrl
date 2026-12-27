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
