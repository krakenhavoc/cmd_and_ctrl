package game

// keyword_upkeep_footprints_9493.go — the trigger-order check's reading of
// three keyword upkeeps (#9493, ADR 0018's amendment for it): cumulative
// upkeep (CR 702.24a), echo (CR 702.30a) and fading (CR 702.32a).
//
// Cumulative upkeep and echo are written with steps the check already
// reads: the age counter (FootprintCounterOnSource), the payment
// (FootprintMayPayMana) and the sacrifice for a decline
// (FootprintSacrificeSource), as #9282's "sacrifice it unless you pay"
// rows are. What those steps don't say is what each keyword announces as
// it is answered, which a "whenever its cumulative upkeep is paid" row
// (Balduvian Fallen) or "when a player doesn't pay" row (Heart of
// Bogardan) watches. This file's two announce steps say it.
//
// Fading's step is its own kind. FootprintRemoveCounterFromSource refuses a
// fade counter on purpose (inertCounterKind): Saproling Burst's Saprolings
// take their size from its fade counters, so taking one changes permanents
// other than the source.

const (
	// FootprintAnnounceCumulativeUpkeep: the item's source's cumulative
	// upkeep is announced as paid or not paid, with the age counters it
	// has (EventCumulativeUpkeepPaid, EventCumulativeUpkeepNotPaid). It
	// follows the payment steps it announces, and reads the source's
	// counters.
	FootprintAnnounceCumulativeUpkeep FootprintKind = "announce_cumulative_upkeep"
	// FootprintAnnounceEchoPaid: the item's source's echo cost is
	// announced as paid (EventEchoPaid).
	FootprintAnnounceEchoPaid FootprintKind = "announce_echo_paid"
	// FootprintRemoveFadeCounterOrSacrificeSource: one fade counter is
	// removed from the item's source; if it has none, its controller
	// sacrifices it (fading's upkeep trigger, CR 702.32a). Nobody chooses:
	// whether there is a counter is read as the item resolves. The source
	// is read and written, and its counters. With no fade counter on it
	// now, the step is FootprintSacrificeSource's; with one, it is the
	// removal alone, since only another item that writes the source could
	// take that counter first. Refused while a permanent linked to the
	// source is on the battlefield (Saproling Burst's Saprolings, whose
	// size is its fade counters, CR 607.1d) and while the source has a
	// static ability of its own, either of which can read the count.
	FootprintRemoveFadeCounterOrSacrificeSource FootprintKind = "remove_fade_counter_or_sacrifice_source"
)

// keywordUpkeepKind reports this file's step kinds. None of them shows a
// hidden card, and none leaves anything to a player: the one decision, the
// payment, is FootprintMayPayMana's. So footprintReveals and
// footprintDecides count none of them.
func keywordUpkeepKind(k FootprintKind) bool {
	switch k {
	case FootprintAnnounceCumulativeUpkeep, FootprintAnnounceEchoPaid, FootprintRemoveFadeCounterOrSacrificeSource:
		return true
	}
	return false
}

// addKeywordUpkeepStepLocked adds one of this file's steps.
//
// Caller must hold g.mu.
func (g *Game) addKeywordUpkeepStepLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	src := t.SourceCardID
	switch s.Kind {
	case FootprintAnnounceCumulativeUpkeep:
		a.reads[src] = true
		a.countersOn[src] = true
		a.emit(EventCumulativeUpkeepPaid, EventCumulativeUpkeepNotPaid)
		return true
	case FootprintAnnounceEchoPaid:
		a.reads[src] = true
		a.emit(EventEchoPaid)
		return true
	case FootprintRemoveFadeCounterOrSacrificeSource:
		return g.addRemoveFadeCounterLocked(a, t)
	}
	return false
}

// addRemoveFadeCounterLocked adds a FootprintRemoveFadeCounterOrSacrificeSource
// step.
//
// Caller must hold g.mu.
func (g *Game) addRemoveFadeCounterLocked(a *triggerAccess, t *StackItem) bool {
	src := t.SourceCardID
	a.reads[src] = true
	a.countersOn[src] = true
	z := g.findCardZoneLocked(src)
	if z == nil || z.Kind != ZoneBattlefield {
		// The body does nothing to a source that has left (CR 400.7).
		return true
	}
	c, ok := g.LookupCardForEffect(src)
	if !ok {
		return false
	}
	if d := catalogDef(catalogAbilityKeyOf(&c)); d != nil && len(d.Static) > 0 {
		return false
	}
	for i := range g.Battlefield.Cards {
		if l := g.Battlefield.Cards[i].CreatedWith; l.ID == src {
			return false
		}
	}
	a.writes[src] = true
	if c.Counters[CounterFade] > 0 {
		// A counter is there to remove, so the source stays. Only
		// another item that changes the source's counters could take
		// the last one first, and that item writes the source too.
		a.emit(EventCounterPlaced)
		return true
	}
	return g.addFootprintStepLocked(a, t, FootprintStep{Kind: FootprintSacrificeSource}, nil)
}
