package game

import "github.com/google/uuid"

// trigger_scaling_replacement.go — #8095: a replacement effect that only
// scales the amount of each event it applies to, with a filter that reads
// only that event, is not a reactor to the trigger-order check.
//
// Doubling Season's "twice that many tokens", Hardened Scales' "that many
// plus one", Angel of Vitality's "that much life plus 1": reactorLocked
// counted every battlefield replacement whose Watches overlap the batch's
// events as a reactor, as if it put something on the stack between the
// items. A replacement puts nothing there. One that scales each event's
// amount by a fixed rule, and decides whether it applies from that event
// alone, applies the same way to each item's event in either order. See
// ADR 0018's amendment of 2026-12-25 (twenty-first).

// ScaledEvent is the one kind of event a ReplacementEffect.ScalesOnly
// declaration scales. Catalog data; never written to disk or sent on the
// wire.
type ScaledEvent string

const (
	// ScaledCounterPlacement: counters an effect puts on a permanent
	// (RepEventCounter, watched as EventCounterPlaced). Never a player's
	// counters, which can take a player out of the game.
	ScaledCounterPlacement ScaledEvent = "counter_placement"
	// ScaledTokenCreation: the tokens a creation makes
	// (RepEventCreateTokens, watched as EventTokenCreated).
	ScaledTokenCreation ScaledEvent = "token_creation"
	// ScaledLifeGain: a gain of life (RepEventLife with a positive
	// delta, watched as EventChangeLife). Never a loss: a loss amplifier
	// changes who can be brought to 0.
	ScaledLifeGain ScaledEvent = "life_gain"
	// ScaledEntryCounters: the counters an entering permanent gets as it
	// enters (RepEventMove onto the battlefield, watched as
	// EventZoneMove), with a ModifyEntersWithCounters modification:
	// Grumgully's "each other non-Human creature you control enters with
	// an additional +1/+1 counter on it" (#8535). The counters are part
	// of the entry (CR 614.1c), so each item's entry gets them in either
	// order. They are still counters put on a permanent (CR 122.6), which
	// the caller adds to what the batch emits (entryCountersEmitLocked).
	ScaledEntryCounters ScaledEvent = "entry_counters"
)

// scaledEventWatch is the one event kind each ScaledEvent is watched as.
var scaledEventWatch = map[ScaledEvent]EventKind{
	ScaledCounterPlacement: EventCounterPlaced,
	ScaledTokenCreation:    EventTokenCreated,
	ScaledLifeGain:         EventChangeLife,
	ScaledEntryCounters:    EventZoneMove,
}

// ScalesAmount reports whether m adds a printed number to, or multiplies
// a printed number into, the event's amount (ModifyAdd, ModifyMultiply).
func (m ReplacementModification) ScalesAmount() bool {
	return (m.op == modificationAdd || m.op == modificationMultiply) && m.n >= 1
}

// WatchOfScaledEvent is the event kind a ScalesOnly declaration of e must
// watch, for the catalog's conformance test. "" for an unknown value.
func WatchOfScaledEvent(e ScaledEvent) EventKind { return scaledEventWatch[e] }

// scalingReplacementSetAside reports a battlefield replacement the
// reactor rule reads past (#8095): it declares ScalesOnly, watches exactly
// that event's kind, declares a modification that only adds to or
// multiplies the amount, and is mandatory. Its source's own changes are
// the rules flag's (markRulesLocked: an item that changes a permanent
// bearing a replacement conflicts with every other item), and a control
// change of the object an event names is a tie on that object.
//
// A token adder (ModifyAddTokens: Stridehangar Automaton's Thopter, Xorn's
// Treasure; #8382) declaring ScaledTokenCreation is read past the same
// way: it adds one fixed group to each creation it applies to, deciding
// from that creation alone, so each item's creation gets the same extra
// token in either order. The extra token is a permanent entering, which
// the caller adds to the batch's entries (tokenAdderEntriesLocked), and
// it must bring nothing onto the battlefield that reacts.
func scalingReplacementSetAside(r *ReplacementEffect) bool {
	if r.ScalesOnly == "" || r.Optional {
		return false
	}
	if r.ScalesOnly == ScaledEntryCounters {
		if r.Modification.op != modificationEntersWithCounters || r.Modification.n < 1 {
			return false
		}
	} else if !r.Modification.ScalesAmount() && !(r.ScalesOnly == ScaledTokenCreation && addedTokenInert(r.Modification)) {
		return false
	}
	want, ok := scaledEventWatch[r.ScalesOnly]
	return ok && len(r.Watches) == 1 && r.Watches[0] == want
}

// AddsEntryCounters reports whether m makes a permanent enter with n
// additional counters of one kind (ModifyEntersWithCounters), and
// returns the kind and n.
func (m ReplacementModification) AddsEntryCounters() (string, int, bool) {
	if m.op != modificationEntersWithCounters || m.n < 1 {
		return "", 0, false
	}
	return m.counter, m.n, true
}

// entryCountersEmitLocked reports whether a battlefield entry-counter
// replacement that reactorLocked reads past (ScaledEntryCounters, #8535)
// may put counters on a permanent the batch puts onto the battlefield: a
// creature under the replacement's controller, as far as the entries
// say. Those counters are put on it as it enters (CR 122.6), so the
// caller records the batch as putting counters, on objects it can't
// name: a row that watches counters being put still reacts. Blunt on
// purpose: it doesn't read the replacement's own filter (non-Human).
//
// Caller must hold g.mu.
func (g *Game) entryCountersEmitLocked(emits map[EventKind]bool, entries batchEntries) bool {
	if !(emits[EventETB] || emits[EventZoneMove]) || CatalogReplacements == nil || g.Battlefield == nil {
		return false
	}
	var typesChange *boardTypeChange
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(c)) {
			if r.ScalesOnly != ScaledEntryCounters || !scalingReplacementSetAside(&r) {
				continue
			}
			if typesChange == nil {
				v := g.boardTypeChangesLocked()
				typesChange = &v
			}
			if entries.mayMatch(c.Controller, EntryWatch{Creature: true, YourControl: true}, *typesChange, false, false) {
				return true
			}
		}
	}
	return false
}

// AddsTokens reports whether m appends a fixed group of a printed token
// to a creation (ModifyAddTokens), and returns that token and how many.
func (m ReplacementModification) AddsTokens() (Card, int, bool) {
	if m.op != modificationAddTokens || m.token == nil || m.n < 1 {
		return Card{}, 0, false
	}
	return *m.token, m.n, true
}

// addedTokenInert reports whether m adds a token that brings nothing onto
// the battlefield that reads or changes the game (tokenTemplateInert) and
// no keyword trigger: one that would watch the batch's own events. A
// token with its own "when this token dies" (#8409) isn't read past here:
// no item records its watches. Nor is one sized by the graveyards (#8617).
func addedTokenInert(m ReplacementModification) bool {
	tok, _, ok := m.AddsTokens()
	if !ok {
		return false
	}
	selfDies, graveyardCDA, inert := tokenTemplateInert(tok.TokenKey, false)
	return inert && !graveyardCDA && len(selfDies) == 0 && len(tokenKeywordWatches(tok.TokenKey, tok.Keywords)) == 0
}

// tokenAdderEntriesLocked is the permanents the battlefield's token adders
// that reactorLocked reads past (#8382) can put onto the battlefield in a
// batch that creates a token: each adder's token, under its controller,
// as an entry filter must see it. Read for any batch that creates a
// token, whoever creates it, which is wider than the adder's own filter
// and so only ever costs a prompt.
//
// Caller must hold g.mu.
func (g *Game) tokenAdderEntriesLocked(emits map[EventKind]bool) []footprintEntry {
	if !emits[EventTokenCreated] || CatalogReplacements == nil || g.Battlefield == nil {
		return nil
	}
	var out []footprintEntry
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(c)) {
			tok, _, adds := r.Modification.AddsTokens()
			if !adds || !scalingReplacementSetAside(&r) {
				continue
			}
			mv, mvKnown := templateManaValue(tok)
			out = append(out, footprintEntry{controller: c.Controller, nonland: footprintTemplateNonland(tok), typeLine: tok.TypeLine, changeling: templateHasChangeling(tok),
				token: true, power: tok.Power, powerKnown: templatePowerKnown(tok), untapped: !tok.Tapped, noManaCost: tok.ManaCost == "", manaValue: mv, manaValueKnown: mvKnown})
		}
	}
	return out
}

// tokenReplacementSetAside reports a battlefield replacement the reactor
// rule reads past for a batch (#10130): it declares
// TokensUnderControllerOnly, watches only token creations, and the
// batch's entries are all known and put no token onto the battlefield
// under controller, the replacement's controller. Every token a step
// creates is an entry with its controller, and so is a token adder's
// (tokenAdderEntriesLocked), so a creation it could apply to is one of
// them. A change of the source's controller partway through the batch is
// the rules flag's, as for scalingReplacementSetAside.
func tokenReplacementSetAside(r *ReplacementEffect, controller uuid.UUID, entries batchEntries) bool {
	if !r.TokensUnderControllerOnly || len(r.Watches) != 1 || r.Watches[0] != EventTokenCreated || entries.unknown {
		return false
	}
	for _, e := range entries.entries {
		if e.token && e.controller == controller {
			return false
		}
	}
	return true
}

// landEntryReplacementSetAside reports a battlefield replacement the
// reactor rule reads past for a batch (#9896): it declares
// LandEntriesOnly, watches only zone moves, and the batch's entries are
// all known and put no land onto the battlefield, under any player.
// Horizon Explorer's "lands you control enter untapped" then applies to
// nothing the batch does. typesChange reports whether a static on the
// board could give an entering token a card type it was not printed with:
// then any entry might be a land, and the replacement still counts.
func landEntryReplacementSetAside(r *ReplacementEffect, entries batchEntries, typesChange func() bool) bool {
	if !r.LandEntriesOnly || len(r.Watches) != 1 || r.Watches[0] != EventZoneMove || entries.unknown {
		return false
	}
	return !entries.mayLetALandEnter(uuid.Nil, false, typesChange())
}

// CreatureEntryScope is whose creature entries a replacement declaring
// ReplacementEffect.CreatureEntriesOnly applies to (#9896). The zero value
// declares nothing.
type CreatureEntryScope int

const (
	// CreatureEntriesUndeclared is the zero value: the declaration is
	// unset.
	CreatureEntriesUndeclared CreatureEntryScope = iota
	// CreatureEntriesYours is a creature entering under the source's
	// controller.
	CreatureEntriesYours
	// CreatureEntriesNotYours is a creature entering under any player but
	// the source's controller: an opponent, and conservatively a teammate.
	CreatureEntriesNotYours
)

// creatureEntryReplacementSetAside reports a battlefield replacement the
// reactor rule reads past for a batch (#9896): it declares
// CreatureEntriesOnly, watches only zone moves, and the batch's entries
// are all known and put no creature onto the battlefield on the declared
// side of controller, the replacement's controller. A row whose one change
// is "enters tapped" (Kinjalli's Sunwing) also reads past an entry known to
// enter tapped already: tapping it changes nothing (CR 614.1c), and the
// Modification is held to what Replace does. typesChange reports whether a
// static on the board could give an entering token a card type it was not
// printed with: then any entry might be a creature.
func creatureEntryReplacementSetAside(r *ReplacementEffect, controller uuid.UUID, entries batchEntries, typesChange func() bool) bool {
	if r.CreatureEntriesOnly == CreatureEntriesUndeclared || len(r.Watches) != 1 || r.Watches[0] != EventZoneMove || entries.unknown {
		return false
	}
	tapsOnly := r.Modification.op == modificationEntersTapped
	for _, e := range entries.entries {
		switch r.CreatureEntriesOnly {
		case CreatureEntriesYours:
			if e.controller != controller {
				continue
			}
		case CreatureEntriesNotYours:
			if e.controller == controller {
				continue
			}
		default:
			return false
		}
		if tapsOnly && e.tapped {
			continue
		}
		if !e.mayBeCreature(typesChange()) {
			continue
		}
		return false
	}
	return true
}
