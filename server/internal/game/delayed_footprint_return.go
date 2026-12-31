package game

import "github.com/google/uuid"

// delayed_footprint_return.go — the footprint of a flicker's delayed
// return (#8039, ADR 0018's amendment of 2026-12-25): "return the exiled
// card to the battlefield under its owner's control at the beginning of
// the next end step" (Flickerwisp, Ghostway, Eerie Interlude, Yorion).
// Its item lists the exiled cards, and the body returns those still in
// exile as one entry (effects.ReturnFromExileTogether). A return is an
// entry, not a removal: what another item can see of it is who each card
// enters under (its owner, maybe not the item's controller),
// whether it is a land, and what the card brings onto the battlefield
// with it.
//
// The step describes a card only when what it brings is nothing another
// item can feel: no triggered ability (its own "when this enters" would
// put an item onto the stack the step does not describe), no static, replacement or
// rules-bearing slot beyond an unconditional "enters tapped" or "enters
// with N counters" of its own, no text the engine leaves to the table,
// not an Aura (it is attached as it enters, CR 303.4f, a choice that
// reads the board), not a battle (its protector is chosen), not a
// creature that would die to its toughness at once, and not a legendary
// permanent its owner already controls one of by that name (CR 704.5j
// makes them choose). Any other card leaves the item undescribed, and the
// batch asks as before.

// addReturnExiledStepLocked adds a FootprintReturnExiled step.
//
// Caller must hold g.mu.
func (g *Game) addReturnExiledStepLocked(a *triggerAccess, s FootprintStep, targets []uuid.UUID) bool {
	entered := false
	counters := false
	for _, id := range targets {
		// A card that is no longer in exile is skipped as the item
		// resolves. It is still read (the caller marks every listed
		// card), so another item that moves it ties with this one.
		if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneExile {
			continue
		}
		c, ok := g.LookupCardForEffect(id)
		if !ok || c.IsToken() || !c.IsPermanent() {
			continue
		}
		withCounters, ok := g.returningCardInertLocked(c)
		if !ok {
			return false
		}
		if s.WithCounters && (c.IsCreature() || c.IsPlaneswalker() || s.CounterOnEach) || c.IsPlaneswalker() {
			withCounters = true
		}
		counters = counters || withCounters
		if withCounters {
			// It enters as a new object (CR 400.7), never a permanent
			// already in play whose row watches its own counters (#8208).
			a.countersOn[id] = true
		}
		a.writes[id] = true
		a.entries = append(a.entries, footprintEntry{controller: c.Owner, nonland: footprintTemplateNonland(c)})
		entered = true
	}
	if entered {
		a.emit(EventETB, EventZoneMove)
		if counters {
			a.emit(EventCounterPlaced)
		}
	}
	return true
}

// returningCardInertLocked reports whether a card returning from exile
// brings nothing onto the battlefield that another item can feel (see
// the file comment), and whether it enters with counters of its own.
//
// Caller must hold g.mu.
func (g *Game) returningCardInertLocked(c Card) (counters, ok bool) {
	if len(triggersOf(&c)) > 0 {
		return false, false
	}
	return g.returningCardRestInertLocked(c)
}

// returningCardRestInertLocked is returningCardInertLocked for everything
// but the card's triggered abilities, which a dies-return reads itself
// (addReturningEntryRowsLocked, #8297).
//
// Caller must hold g.mu.
func (g *Game) returningCardRestInertLocked(c Card) (counters, ok bool) {
	if Unimplemented(c) || c.FaceDown || c.IsBattle() || typeLineHas(c.TypeLine, "aura") {
		return false, false
	}
	owner := g.playerByIDLocked(c.Owner)
	if owner == nil || owner.Eliminated {
		return false, false
	}
	if c.IsCreature() && c.Toughness <= 0 {
		return false, false
	}
	if typeLineHas(c.TypeLine, "legendary") && g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			o := &g.Battlefield.Cards[i]
			if o.Name == c.Name && o.Controller == c.Owner {
				return false, false
			}
		}
	}
	d := catalogDef(catalogAbilityKeyOf(&c))
	if d == nil {
		return false, true
	}
	if len(d.Replacements) > 0 {
		for i := range d.Replacements {
			r := &d.Replacements[i]
			if !r.EntryOnly || !r.SelfEntersTapped && r.SelfEntryCounters == nil {
				return false, false
			}
			counters = counters || r.SelfEntryCounters != nil
		}
		rest := *d
		rest.Replacements = nil
		d = &rest
	}
	if len(d.Static) > 0 && allSelfOnlyAbilityStatics(d.Static) {
		// A keyword or a restriction on the returning permanent itself
		// (Bloodghast's "can't block" and its haste, #10346) changes no
		// other object, and nothing in the batch reads it: its entry is
		// already described.
		rest := *d
		rest.Static = nil
		d = &rest
	}
	global, own := defBearsRules(d)
	return counters, !global && !own
}

// allSelfOnlyAbilityStatics reports statics that are each declared SelfOnly
// and add only keywords or restrictions to their own permanent (layer 6):
// none removes abilities, grants a bundle or borrows one, and none works
// from another zone.
func allSelfOnlyAbilityStatics(sts []StaticAbility) bool {
	for i := range sts {
		st := &sts[i]
		if !st.SelfOnly || st.Layer != Layer6Ability || st.RemovesAbilities || len(st.GrantAbilities) > 0 || st.Borrows != nil ||
			st.GrantsFixedBundle || len(st.Zones) > 0 || len(st.AffectsZones) > 0 || st.AffectsSpells {
			return false
		}
	}
	return true
}

// addReturnFromGraveyardStepLocked adds a FootprintReturnFromGraveyard
// step (Agyrem's end-step return to the battlefield, #8089). A card the
// item lists twice (as a card and as its Params.Object) is one entry.
//
// Caller must hold g.mu.
func (g *Game) addReturnFromGraveyardStepLocked(a *triggerAccess, targets []uuid.UUID) bool {
	return g.addReturnFromGraveyardWithCounterLocked(a, targets, "")
}

// addReturnFromGraveyardWithCounterLocked is addReturnFromGraveyardStepLocked
// for a step whose cards enter with a counter of the kind named (Mirko,
// Obsessive Theorist's finality counter, #10099): each card that returns
// carries counters as it enters, read as a card that enters with its own
// counters is.
//
// Caller must hold g.mu.
func (g *Game) addReturnFromGraveyardWithCounterLocked(a *triggerAccess, targets []uuid.UUID, counter string) bool {
	seen := map[uuid.UUID]bool{}
	legends := map[string]bool{}
	entered := false
	for _, id := range targets {
		if seen[id] {
			continue
		}
		seen[id] = true
		// A card no longer in a graveyard is skipped as the item
		// resolves. It is still read (the caller marks every listed
		// card), so another item that moves it ties with this one.
		if z := g.findCardZoneLocked(id); z == nil || z.Kind != ZoneGraveyard {
			continue
		}
		c, ok := g.LookupCardForEffect(id)
		if !ok || c.IsToken() || !c.IsPermanent() {
			continue
		}
		withCounters, ok := g.returningCardInertLocked(c)
		if !ok {
			return false
		}
		// Two legends of one name: one goes back (CR 704.5j). A creature a
		// static shrinks as it lands could die (CR 704.5f). Both #8743.
		if typeLineHas(c.TypeLine, "legendary") && legends[c.Name] || !g.addReturningCreatureDeathLocked(a, c, "") {
			return false
		}
		legends[c.Name] = true
		if withCounters || counter != "" || c.IsPlaneswalker() {
			// It enters as a new object (CR 400.7) with counters of its
			// own, as addReturnExiledStepLocked reads a planeswalker.
			a.countersOn[id] = true
			a.emit(EventCounterPlaced)
		}
		a.writes[id] = true
		a.cards[c.Owner] = true
		a.entries = append(a.entries, footprintEntry{controller: c.Owner, nonland: footprintTemplateNonland(c)})
		entered = true
	}
	if entered {
		a.emit(EventETB, EventZoneMove)
		g.graveyardLeaveMayShrinkLocked(a)
	}
	return true
}
