package game

import "github.com/google/uuid"

// dies_return_entry_footprint.go — the returning card's own "When this
// enters" triggers, read as part of its undying, persist or oildying
// return (#8297, owner decision of 2026-12-27).
//
// Kitchen Finks returns, its own trigger goes on the stack above every
// item still waiting (CR 603.3), and it resolves before the next of them.
// So in every order the return and the trigger are one step after the
// other, with nothing of the batch between, unless a player responds. The
// check reads the two as one item: the steps of the trigger are added to
// what the return reads and writes, and to its folded steps, which the
// "you may" rule reads (optionalOrderShows).
//
// No trigger exists yet, so what its row reads off the triggering event,
// off its source or off a target can't be read here. Only rows whose steps
// are about their controller alone (foldableDiesReturnEntryStep) are
// folded in, and only while nothing can make them trigger twice, not at
// all, or for someone else:
//
//   - The row triggers on every entry of its own object. One narrowed by
//     an "if" (WhenThisEntersIf) may read the board another item changes,
//     and the registry marks it out (TriggeredAbility.OwnEntryRow).
//   - It has no "you may", no mode, no Build and no gate.
//   - The card returns under the player who controlled it. One that
//     returns to another player has a trigger that player controls, and
//     the item's rules about its controller would ask about the wrong
//     player.
//   - No permanent doubles or stops triggers (Panharmonicon, Torpor Orb).
//     A second trigger would lose, gain or draw twice as much.
//
// A target is picked as the trigger is put on the stack, partway through
// the batch. "Target opponent" (Geralf's Messenger) is the one clause
// described: every opponent still in the game is read as the one it could
// be, as inducedGainItemsLocked reads one, and the pick as a "you may" is,
// since a card another item shows first could change it. A hexproof opponent
// can't be picked, which only narrows that, and ruleStaticConflictLocked
// asks when the batch could start or stop the hexproof (#8440); a player's
// shroud or protection still makes the board opaque. Any other target can be a permanent the batch puts onto or takes
// off the battlefield (Murderous Redcap's), so its row stays undescribed.
//
// A row that can't trigger on the card's entry at all (Persistent
// Constrictor's upkeep) is read for what it watches afterwards
// (addReturningWatchRowLocked, #8743).
//
// Every other caller of returningCardInertLocked (a flicker's return,
// Agyrem's, Ink-Eyes') still refuses any triggered ability: the decision
// is about dies-returns.

// OwnEntryRowKind says how a "When this enters" row may be read before its
// object has entered (TriggeredAbility.OwnEntryRow). Catalog data; never
// written to disk or sent on the wire.
type OwnEntryRowKind string

const (
	// OwnEntryPlain: the row triggers on every entry of its own object,
	// and asks for no target, mode or "you may".
	OwnEntryPlain OwnEntryRowKind = "plain"
	// OwnEntryTargetsOpponent: the same, with exactly one target, an
	// opponent of the controller and nothing narrower.
	OwnEntryTargetsOpponent OwnEntryRowKind = "targets_opponent"
)

// foldableDiesReturnEntryStep reports a step that means the same thing
// before its trigger exists as when it resolves: one about its controller,
// or each of their opponents, with a printed number. A step that names its
// source, a target or its triggering event is refused, and so is damage,
// whose source is the returned creature as it is by then (its lifelink or
// deathtouch), and a token whose number or counters are read off the game.
func foldableDiesReturnEntryStep(s FootprintStep) bool {
	if s.AmountFromItem || s.AmountFromEvent || s.AmountFromSubject || s.AmountFromTarget || s.AmountFromNontokenDeaths || s.AmountFromCastCount || len(s.Options) > 0 ||
		s.TokenAttacking || s.TokenForAttacker || s.TokenAttackingEachOpponent || s.TokenForEachPlayer || s.TokenPlusOneCounters != 0 || s.TokenCountersFromSpellMV {
		return false
	}
	switch s.Kind {
	case FootprintGainLife, FootprintLoseLife, FootprintLoseLifeEachOpponent, FootprintDraw, FootprintMill, FootprintScry,
		FootprintSurveil, FootprintCreateToken, FootprintInvestigate, FootprintEnergy, FootprintPlayerCounter, FootprintMonarch:
		return true
	}
	return false
}

// addReturningEntryRowsLocked adds what the "When this enters" triggers of
// c do to a, the access of the item t that returns c. False when c has a
// triggered ability it can't read that way.
//
// Caller must hold g.mu.
func (g *Game) addReturningEntryRowsLocked(a *triggerAccess, t *StackItem, c Card) bool {
	rows := triggersOf(&c)
	for i := range rows {
		r := &rows[i]
		if graveyardOnlyRow(r) {
			// It works only while its card is in a graveyard, and the card
			// is on the battlefield now (Bloodghast's landfall, #10346).
			continue
		}
		if !triggerWatches(r.Watches, EventETB) {
			// It can't trigger on the card's own entry (#8743).
			if !addReturningWatchRowLocked(a, r) {
				return false
			}
			continue
		}
		if c.Owner != t.Controller || g.hasTriggerModifierLocked() || !r.Enters || r.State != "" || len(r.Footprint) == 0 {
			return false
		}
		item := NewTriggeredItem(&c, r.Key)
		item.Controller, item.Owner = c.Owner, c.Owner
		switch r.OwnEntryRow {
		case OwnEntryPlain:
			for _, s := range r.Footprint {
				if !foldableDiesReturnEntryStep(s) || !g.addFootprintStepLocked(a, item, s, nil) {
					return false
				}
				if s.Kind == FootprintGainLife {
					a.entryGain += s.N
				}
			}
		case OwnEntryTargetsOpponent:
			if !g.addReturningOpponentRowLocked(a, item, r) {
				return false
			}
		default:
			return false
		}
		a.folded = append(a.folded, r.Footprint...)
		// The trigger itself is put on the stack partway through the batch.
		a.emit(EventTriggerPlaced)
	}
	return !returningRowsSeeOwnItem(a)
}

// addReturningOpponentRowLocked adds a row with one "target opponent": its
// loss of life falls on each opponent in turn, a superset of what it does,
// and who it is gets picked partway through the batch.
//
// Caller must hold g.mu.
func (g *Game) addReturningOpponentRowLocked(a *triggerAccess, item *StackItem, r *TriggeredAbility) bool {
	for _, s := range r.Footprint {
		if s.Kind != FootprintTargetPlayerLosesLife {
			if !foldableDiesReturnEntryStep(s) || !g.addFootprintStepLocked(a, item, s, nil) {
				return false
			}
			if s.Kind == FootprintGainLife {
				a.entryGain += s.N
			}
			continue
		}
		if s.AmountFromItem {
			return false
		}
		for _, p := range g.Seats {
			if p == nil || p.Eliminated || !g.IsOpponent(item.Controller, p.ID) {
				continue
			}
			item.Targets = []TargetRef{{Kind: TargetPlayer, ID: p.ID}}
			if !g.addFootprintStepLocked(a, item, s, nil) {
				return false
			}
		}
		item.Targets = nil
	}
	a.optional, a.picks, a.entryPick, a.chooser = true, true, true, item.Controller
	a.emit(EventBecomesTarget, EventTargetsChosen)
	return true
}

// picksAfterAnotherDecides reports an item whose entry trigger picks a
// target beside one another player decides: seeing that decision first can
// change the pick.
func picksAfterAnotherDecides(a, b *triggerAccess) bool {
	return a.entryPick && b.optional && a.chooser != b.chooser
}

// entryGainNearLethalLocked reports a player whose life the batch's losses
// would bring down to what their returning creatures' own triggers gain, or
// less: Kitchen Finks beside Midnight Reaper at 3 life. The gain is on no
// stack yet and a player can respond before it is, so how low the losses
// take that player first is left to them (#8297, the owner's limit). It is
// wider than batchEliminableLocked, which asks when they could reach 0.
//
// Caller must hold g.mu.
func (g *Game) entryGainNearLethalLocked(accs []triggerAccess, loss map[uuid.UUID]int) (uuid.UUID, bool) {
	gain := map[uuid.UUID]int{}
	for i := range accs {
		gain[accs[i].controller] += accs[i].entryGain
	}
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || gain[p.ID] == 0 {
			continue
		}
		n := loss[p.ID]
		for _, q := range g.TeammatesLocked(p) {
			n += loss[q.ID]
		}
		if n > 0 && p.Life-n <= gain[p.ID] {
			return p.ID, true
		}
	}
	return uuid.Nil, false
}

// addReturningCreatureDeathLocked reads a creature that could die again as
// its dies-return puts it back (CR 704.5f), a death the return itself does
// not name. While a static could lower its toughness, the item counts as
// taking a creature off the battlefield. False when the check can't say
// what follows:
//
//   - persist's -1/-1 counter beside a replacement that adds counters
//     (Doubling Season): it may get enough of them to die;
//   - such a static beside an entry-counter replacement (Grumgully): a
//     +1/+1 counter takes the persist counter away (CR 704.5q), so the
//     creature could die, return and trigger again.
//
// Caller must hold g.mu.
func (g *Game) addReturningCreatureDeathLocked(a *triggerAccess, c Card, counter string) bool {
	if !c.IsCreature() {
		return true
	}
	_, lowered := g.enteringToughnessStaticLocked()
	if CatalogReplacements != nil && g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			for _, r := range CatalogReplacements(catalogAbilityKeyOf(&g.Battlefield.Cards[i])) {
				if counter == CounterMinusOne && !r.EntryOnly && triggerWatches(r.Watches, EventCounterPlaced) || lowered && r.ScalesOnly == ScaledEntryCounters {
					return false
				}
			}
		}
	}
	if lowered {
		a.emit(EventLTB)
	}
	return true
}

// grantsTriggersToEntriesLocked reports a static on the battlefield or an
// emblem that grants an ability bundle with a triggered ability in it: a
// permanent entering could get one the check has not read off its card.
//
// Caller must hold g.mu.
func (g *Game) grantsTriggersToEntriesLocked() bool {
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
			d := catalogDef(catalogAbilityKeyOf(&z.Cards[i]))
			if d == nil {
				continue
			}
			for j := range d.Static {
				st := &d.Static[j]
				if st.SelfOnly || st.FixedPT {
					continue
				}
				for _, name := range st.GrantAbilities {
					if b := catalogDef(GrantKey(name)); b != nil && len(b.Triggered) > 0 {
						return true
					}
				}
			}
		}
	}
	return false
}

// diesReturnStepLocked is the entry half of a dies-return for the card c it
// returns, with counters of the kind counter unless it is "": false when the
// check can't describe it.
//
// Caller must hold g.mu.
func (g *Game) diesReturnStepLocked(a *triggerAccess, t *StackItem, c Card, counter string) bool {
	counters, ok := g.returningCardRestInertLocked(c)
	if !ok || g.grantsTriggersToEntriesLocked() {
		return false
	}
	if !counters {
		// Its own "enters tapped" is spent on this entry. "Enters with
		// counters" may count them off the board, so that card still
		// counts as one that bears rules (markRulesLocked).
		a.returned = c.InstanceID
	}
	if !g.addReturningCreatureDeathLocked(a, c, counter) {
		return false
	}
	a.writes[c.InstanceID] = true
	a.cards[c.Owner] = true
	a.entries = append(a.entries, footprintEntry{controller: c.Owner, nonland: footprintTemplateNonland(c)})
	a.emit(EventETB, EventZoneMove)
	if counter != "" || counters {
		a.emit(EventCounterPlaced)
	}
	return g.addReturningEntryRowsLocked(a, t, c)
}

// graveyardOnlyRow reports a row that functions only from a graveyard
// (CR 113.6k): Bloodghast's "return this card from your graveyard".
func graveyardOnlyRow(r *TriggeredAbility) bool {
	return len(r.Zones) == 1 && r.Zones[0] == ZoneGraveyard
}
