package game

import "github.com/google/uuid"

// trigger_induced_entries.go — #9791 (the trig130 audit of token chains).
// A token maker beside a "whenever a creature enters" watcher asked for an
// order on every board: Siege-Gang Commander's Goblins beside Impact
// Tremors and Soul Warden, Hornet Queen's Insects beside Champion of
// Lambholt. The watcher's triggers for the new tokens go on the stack
// above the items still waiting, so where they land depends on the order.
// They are now read as more items of the batch, as #8152 reads a draw
// watcher's: when they commute with every item, the order can't show.

// inducedEntryCap is the most items inducedEntryItemsLocked reads for one
// row. A larger count keeps the reactor rule's prompt.
const inducedEntryCap = 48

// tokenStepCount is how many tokens a token step's footprint entry stands
// for: N, or -1 when the step counts them as it resolves.
func tokenStepCount(s FootprintStep) int {
	if s.N <= 0 || s.AmountFromNontokenDeaths {
		return -1
	}
	return s.N
}

// tokenCreationScaleLocked is the most a token creation can be multiplied
// by the replacements on the battlefield that reactorLocked reads past
// (scalingReplacementSetAside, #8095): Doubling Season's and Parallel
// Lives' x2, Ojer Taq's x3, an adder of n's 1+n. It is the product over
// all of them, which is at least what any one creation gets, whoever
// controls them. ok is false beside a token adder that makes a token of
// its own (#8382): that is a separate entry this does not count.
//
// Caller must hold g.mu.
func (g *Game) tokenCreationScaleLocked() (scale int, ok bool) {
	scale = 1
	if CatalogReplacements == nil || g.Battlefield == nil {
		return scale, true
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		for _, r := range CatalogReplacements(catalogAbilityKeyOf(c)) {
			if r.ScalesOnly != ScaledTokenCreation || !scalingReplacementSetAside(&r) {
				continue
			}
			if _, _, adds := r.Modification.AddsTokens(); adds {
				return 0, false
			}
			switch r.Modification.op {
			case modificationMultiply:
				scale *= r.Modification.n
			case modificationAdd:
				scale *= 1 + r.Modification.n
			default:
				return 0, false
			}
			if scale > inducedEntryCap {
				return 0, false
			}
		}
	}
	return scale, true
}

// inducedEntryItemsLocked finds the "whenever a creature enters" rows on
// the battlefield that the check can read as more items of the batch
// (#9791, beside #8152's draws and #8553's gains). Each permanent the
// batch puts onto the battlefield that the row's entry filter may see
// (entryWatchSetAsideLocked, read one entry at a time) triggers it once,
// and its item goes on the stack above the batch items still waiting.
// Read as items of the batch, they must commute with all of them, and
// their losses count toward who could leave the game.
//
//   - The row watches only EventETB and declares a footprint, with no
//     "you may", target, mode, Build, state or intervening "if". Its
//     item must not read what entered (ownReads, or the entering object
//     among its reads and writes: Trostani's toughness, Ogre
//     Battledriver's pump), and must not put a permanent onto the
//     battlefield or move a card: those would trigger it, or another
//     watcher, again. It may draw (#10321): the draw watchers are read
//     after it, over every item's draws. One exception reads what
//     entered: a row whose whole footprint untaps the permanent that
//     entered (Amulet of Vigor's "untap it", #10321). That permanent is
//     new (CR 400.7), so no item of the batch names it, and an untap
//     commutes with anything else that happens to it but a tap, which
//     no batch item can aim at it. A second untap finds it untapped
//     (CR 701.26b).
//   - Nothing in the batch may take the watcher off the battlefield or
//     change it: no item writes it, makes anything leave the
//     battlefield or moves a card. An item that only puts +1/+1
//     counters on it, under no static that reads them, may (#9843).
//   - Every entry must say how many objects it is. A token step counts
//     N times the token-creation replacements' scale
//     (tokenCreationScaleLocked), which is at least what is made. More
//     items than the batch causes can only make it ask more: a row with
//     "only once each turn" is read as triggering on every entry.
//
// Anything else keeps the reactor rule's prompt.
//
// Caller must hold g.mu.
func (g *Game) inducedEntryItemsLocked(accs []triggerAccess) ([]*StackItem, []triggerAccess, map[inducedRow]bool) {
	if g.Battlefield == nil {
		return nil, nil, nil
	}
	var entries []footprintEntry
	for i := range accs {
		a := &accs[i]
		if !a.emits[EventETB] {
			continue
		}
		if len(a.entries) == 0 || a.emits[EventLTB] || a.nonTokenZoneMove {
			return nil, nil, nil
		}
		entries = append(entries, a.entries...)
	}
	if len(entries) == 0 {
		return nil, nil, nil
	}
	for i := range accs {
		if accs[i].emits[EventLTB] || accs[i].nonTokenZoneMove || accs[i].rules {
			return nil, nil, nil
		}
	}
	scale, scaled := g.tokenCreationScaleLocked()
	if !scaled {
		return nil, nil, nil
	}
	etb := map[EventKind]bool{EventETB: true}
	var powerChanges *bool
	entryPowerChanges := func() bool {
		if powerChanges == nil {
			v := g.boardChangesEntryPowerLocked()
			powerChanges = &v
		}
		return *powerChanges
	}
	var typesChange *boardTypeChange
	var items []*StackItem
	var out []triggerAccess
	var rows map[inducedRow]bool
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		for _, t := range triggersOf(c) {
			if len(t.Watches) != 1 || t.Watches[0] != EventETB || t.Enters || t.State != "" || t.StateWatch != nil ||
				t.OptionalPrompt != nil || t.Targets != nil || t.TargetsFrom != nil || t.TargetsFromReadsBoard ||
				t.Modes != nil || t.Build != nil || len(t.Footprint) == 0 || len(t.Zones) > 0 {
				continue
			}
			plain := true
			for _, s := range t.Footprint {
				if s.Kind == FootprintCondition || s.Kind == FootprintMayPayMana || s.Kind == FootprintPayEnergy {
					plain = false
				}
			}
			ref := triggeredAbilityRefFor(t)
			if !plain || ref == nil {
				continue
			}
			untapsEntered := untapsTheEnteredOnly(t)
			n, ok := 0, true
			for _, e := range entries {
				if g.entryWatchSetAsideLocked(t, c, etb, batchEntries{entries: []footprintEntry{e}}, &typesChange) {
					continue
				}
				// A power filter beside an entry whose power the footprint
				// doesn't know (a Tarmogoyf token's CDA, #8617), or on a
				// board where something could change an entering token's
				// power (an anthem, #8494), may or may not see it: then
				// whether the row triggers can depend on the order.
				if t.EntryWatch.MinPower > 0 && (!e.powerKnown || entryPowerChanges()) {
					ok = false
				}
				switch {
				case e.count < 0:
					ok = false
				case e.count == 0 && !e.token:
					n++
				case e.count == 0:
					n += scale
				default:
					n += e.count * scale
				}
			}
			if !ok || n > inducedEntryCap {
				return nil, nil, nil
			}
			if n == 0 {
				continue
			}
			for j := range accs {
				// An item that only puts +1/+1 counters on the watcher
				// (Champion of Lambholt's own, #9843) neither takes it off
				// the battlefield nor changes what it watches: a.rules is
				// false, so no static of the watcher's reads them.
				if accs[j].writes[c.InstanceID] && !plusCounterOnlyAccess(&accs[j]) {
					return nil, nil, nil
				}
			}
			// The item the harvester would build (buildTriggerItemBodyLocked),
			// for an entering object that is not yet on the battlefield.
			subject := uuid.New()
			item := NewTriggeredItem(c, t.Key)
			item.Body, item.Params.Ability = CatalogTriggeredBodyKey, ref
			item.Trigger = &TriggerContext{Event: Event{Kind: EventETB, Actor: c.Controller, CardID: subject}}
			if untapsEntered {
				item.Trigger.Object = &ObjectSnapshot{ID: subject}
			}
			if t.XFromCast {
				item.XValue = c.CastX()
			}
			item.GrantedBy = triggerGrantor(t, c)
			a, described := g.triggerAccessLocked(item)
			// A draw (Garruk's Uprising, #10321) moves a card between two
			// hidden zones and triggers no entry watcher. It is read
			// below with the batch's own draws: a described draw
			// watcher's items join the batch (inducedDrawItemsLocked
			// counts every item's draws), and any other still asks as
			// a reactor.
			readsEntered := a.ownReads || a.reads[subject] || a.writes[subject]
			if untapsEntered {
				readsEntered = false
			}
			if !described || a.optional || readsEntered ||
				a.emits[EventETB] || a.emits[EventZoneMove] || a.emits[EventLTB] ||
				len(a.entries) > 0 || a.rules {
				return nil, nil, nil
			}
			a.source = c.InstanceID
			for k := 0; k < n; k++ {
				items = append(items, item)
				out = append(out, a)
			}
			if rows == nil {
				rows = map[inducedRow]bool{}
			}
			rows[inducedRow{c.InstanceID, t.Key}] = true
		}
	}
	return items, out, rows
}

// untapsTheEnteredOnly reports a row whose footprint is one step that
// untaps the permanent whose entering triggered it (FootprintUntapSubject,
// Amulet of Vigor, #10321).
func untapsTheEnteredOnly(t TriggeredAbility) bool {
	return len(t.Footprint) == 1 && t.Footprint[0].Kind == FootprintUntapSubject
}
