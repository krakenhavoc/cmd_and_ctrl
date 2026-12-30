package game

import "github.com/google/uuid"

// dies_move_footprints_8743.go — the trigger-order check's reading of the
// dies and leaves-the-battlefield triggers the trig105 audit left asking
// (#8743, ADR 0018's amendment for it): a creature's own move out of the
// graveyard it died into (Murderous Rider, the Enduring cycle, Otherworldly
// Escort, Ashcloud Phoenix).

const (
	// FootprintPutSourceOnLibraryBottom: the item's source, if it is still
	// the graveyard object it became as it died (CR 400.7), is put on the
	// bottom of its owner's library (Murderous Rider).
	FootprintPutSourceOnLibraryBottom FootprintKind = "put_source_on_library_bottom"

	// FootprintReturnSourceAs: the item's source, if it is still the
	// graveyard object it became, returns to the battlefield under its
	// owner's control with the type line TokenTypeLine and N Counter
	// counters (Enduring Curiosity's "It's an enchantment", Otherworldly
	// Escort's "with four charge counters on it. It's a Spirit
	// Detective"). FootprintReturnSourceFromGraveyard's reading of an entry
	// for a card that comes back changed.
	FootprintReturnSourceAs FootprintKind = "return_source_as"

	// FootprintReturnDeadCardFaceDown: the card whose death triggered the
	// item, if it is in a graveyard, returns to the battlefield face down
	// under the item's controller's control (Ashcloud Phoenix). A face-down
	// permanent has no text of its own (CR 708.2a), so it brings nothing.
	FootprintReturnDeadCardFaceDown FootprintKind = "return_dead_card_face_down"
)

// diesMoveKind reports #8743's step kinds: this file's,
// dies_reward_footprints_8743.go's and graveyard_set_footprints_8743.go's.
// footprintReveals and footprintDecides
// count none of them: each card moves from a graveyard, which everyone sees,
// or is drawn as FootprintDraw draws it, and nothing is picked as the item
// resolves.
func diesMoveKind(k FootprintKind) bool {
	switch k {
	case FootprintPutSourceOnLibraryBottom, FootprintReturnSourceAs, FootprintReturnDeadCardFaceDown,
		FootprintDrawPerSourceCounter, FootprintDrawDamageDealtToSource, FootprintExileDeadCardWithCounter,
		FootprintReturnLandsFromGraveyardTapped, FootprintGainPerGraveyardCreatureExileSource, FootprintReturnDeadCard:
		return true
	}
	return false
}

// diesMoveAccess is what this file's steps add to a triggerAccess.
type diesMoveAccess struct {
	// tucks are the players on the bottom of whose library the item puts a
	// card. Their cards are touched as by a draw, not beyond one:
	// diesMoveConflictLocked asks what else could see the bottom.
	tucks map[uuid.UUID]bool
	// graveyardSets are the players whose graveyard the item reads as a set
	// (graveyard_set_footprints_8743.go).
	graveyardSets map[uuid.UUID]bool
	// returned are the cards the item puts onto the battlefield whose own
	// rules are spent on that entry, triggerAccess.returned for more than one.
	returned map[uuid.UUID]bool
}

// addDiesMoveStepLocked adds one of the steps diesMoveKind lists.
//
// Caller must hold g.mu.
func (g *Game) addDiesMoveStepLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	switch s.Kind {
	case FootprintPutSourceOnLibraryBottom:
		return g.addPutSourceOnLibraryBottomLocked(a, t)
	case FootprintReturnSourceAs:
		return g.addReturnSourceAsLocked(a, t, s)
	case FootprintReturnDeadCardFaceDown:
		return g.addReturnDeadCardFaceDownLocked(a, t)
	case FootprintDrawPerSourceCounter:
		return g.addDrawPerSourceCounterLocked(a, t, s.Counter)
	case FootprintDrawDamageDealtToSource:
		return g.addDrawDamageDealtToSourceLocked(a, t)
	case FootprintExileDeadCardWithCounter:
		return g.addExileDeadCardWithCounterLocked(a, t, s)
	case FootprintReturnLandsFromGraveyardTapped:
		return g.addReturnLandsFromGraveyardTappedLocked(a, t)
	case FootprintGainPerGraveyardCreatureExileSource:
		return g.addGainPerGraveyardCreatureLocked(a, t)
	case FootprintReturnDeadCard:
		return g.addReturnDeadCardLocked(a, t, s.Counter)
	}
	return false
}

// deadSourceCardLocked reads the card an item's source became as it died.
// here is false when that object is gone, or was a token: the item then does
// nothing, and nothing brings the object back. ok is false for an item that
// doesn't name its object, and for a melded or merged permanent's card, whose
// other cards the item would move too (CR 712.21c, 730.3c).
//
// Caller must hold g.mu.
func (g *Game) deadSourceCardLocked(a *triggerAccess, t *StackItem) (c Card, here, ok bool) {
	ref := t.SourceObject
	if ref.ID == uuid.Nil || ref.ID != t.SourceCardID {
		return Card{}, false, false
	}
	a.reads[ref.ID] = true
	z := g.findCardZoneLocked(ref.ID)
	if z == nil || z.Kind != ZoneGraveyard || g.cardObjectEpochLocked(ref.ID) != ref.Epoch+1 {
		return Card{}, false, true
	}
	return g.deadCardLocked(ref.ID)
}

// deadEventCardLocked is deadSourceCardLocked for the card the item's
// triggering death names, wherever its body looks for no more than "in a
// graveyard". Two items of one ability name different cards (ownReads).
//
// Caller must hold g.mu.
func (g *Game) deadEventCardLocked(a *triggerAccess, t *StackItem) (c Card, here, ok bool) {
	if t.Trigger == nil || t.Trigger.Event.Kind != EventLTB || t.Trigger.Event.CardID == uuid.Nil {
		return Card{}, false, false
	}
	dead := t.Trigger.Event.CardID
	a.reads[dead] = true
	a.ownReads = true
	if z := g.findCardZoneLocked(dead); z == nil || z.Kind != ZoneGraveyard {
		return Card{}, false, true
	}
	return g.deadCardLocked(dead)
}

// deadCardLocked is the card id in a graveyard, for the two readers above.
//
// Caller must hold g.mu.
func (g *Game) deadCardLocked(id uuid.UUID) (c Card, here, ok bool) {
	c, found := g.LookupCardForEffect(id)
	if !found || len(c.SplitSiblings) > 0 || c.MeldSplitFrom.ID != uuid.Nil {
		return Card{}, false, false
	}
	return c, !c.IsToken(), true
}

// addGraveyardLeaveLocked adds the card c leaving its owner's graveyard. Its
// owner's cards are touched, but not beyond a draw: no library is, and what
// reads a graveyard ties through beyondDraw or a read of its own. A static
// that sizes creatures by graveyards can kill one as the card goes, as for
// FootprintExileGraveyardCardByType.
//
// Caller must hold g.mu.
func (g *Game) addGraveyardLeaveLocked(a *triggerAccess, c Card) {
	a.writes[c.InstanceID] = true
	a.cards[c.Owner] = true
	a.emit(EventZoneMove)
	g.graveyardLeaveMayShrinkLocked(a)
}

// graveyardLeaveMayShrinkLocked marks an item that takes cards out of a
// graveyard while a static could size a creature by them. One that reads
// only permanents sees no graveyard, and nor does a lord's fixed bonus,
// which reads only the creature it gives it to and the lord (PerObject,
// #10216).
//
// Caller must hold g.mu.
func (g *Game) graveyardLeaveMayShrinkLocked(a *triggerAccess) {
	if st := g.layerStaticsSkippingLocked(func(s *StaticAbility, _ *Card) bool { return s.GrowsWithPermanents || s.PerObject }); st.ptTaxOpen {
		a.shrinks, a.shrinkCard = true, st.ptOpenCard
		a.emit(EventLTB)
	}
}

// addPutSourceOnLibraryBottomLocked adds a FootprintPutSourceOnLibraryBottom
// step. A commander is refused: its owner may put it into the command zone
// instead (CR 903.9), a choice the step doesn't describe.
//
// Caller must hold g.mu.
func (g *Game) addPutSourceOnLibraryBottomLocked(a *triggerAccess, t *StackItem) bool {
	c, here, ok := g.deadSourceCardLocked(a, t)
	if !ok || !here {
		return ok
	}
	if c.CommanderForEffect() {
		return false
	}
	g.addGraveyardLeaveLocked(a, c)
	if a.diesMoves.tucks == nil {
		a.diesMoves.tucks = map[uuid.UUID]bool{}
	}
	a.diesMoves.tucks[c.Owner] = true
	return true
}

// addReturnSourceAsLocked adds a FootprintReturnSourceAs step. The entry is
// diesReturnStepLocked's, for the card as it will enter: its new type line
// replaces the printed types and creature types from the moment it lands
// (CR 205.1a, 614.12), so an entry filter sees that line too.
//
// Caller must hold g.mu.
func (g *Game) addReturnSourceAsLocked(a *triggerAccess, t *StackItem, s FootprintStep) bool {
	if s.TokenTypeLine == "" || (s.Counter == "") != (s.N <= 0) {
		return false
	}
	c, here, ok := g.deadSourceCardLocked(a, t)
	if !ok || !here {
		return ok
	}
	if !c.IsPermanent() {
		return false
	}
	c.TypeLine = s.TokenTypeLine
	g.addGraveyardLeaveLocked(a, c)
	entry := len(a.entries)
	if !g.diesReturnStepLocked(a, t, c, s.Counter) {
		return false
	}
	a.entries[entry].typeLine = c.TypeLine
	a.entries[entry].changeling = templateHasChangeling(c)
	return true
}

// addReturnDeadCardFaceDownLocked adds a FootprintReturnDeadCardFaceDown
// step: a 2/2 creature with no name, text or types beyond creature (CR
// 708.2a) enters under the item's controller. A static that could lower its
// toughness makes the item one that takes a creature off the battlefield, as
// addReturningCreatureDeathLocked's does. Turning it up is a special action
// a player takes, not something the batch does.
//
// Caller must hold g.mu.
func (g *Game) addReturnDeadCardFaceDownLocked(a *triggerAccess, t *StackItem) bool {
	c, here, ok := g.deadEventCardLocked(a, t)
	if !ok || !here {
		return ok
	}
	if !c.IsPermanent() || g.grantsTriggersToEntriesLocked() {
		return false
	}
	g.addGraveyardLeaveLocked(a, c)
	a.entries = append(a.entries, footprintEntry{controller: t.Controller, nonland: true, typeLine: "Creature"})
	a.emit(EventETB)
	if _, lowered := g.enteringToughnessStaticLocked(); lowered {
		a.emit(EventLTB)
	}
	return true
}

// addReturningWatchRowLocked reads a triggered ability of a returning card
// that isn't "When this enters": Persistent Constrictor's "At the beginning
// of each opponent's upkeep", Enduring Curiosity's "Whenever a creature you
// control deals combat damage to a player". It watches from the battlefield
// once the card is there, so it sees what the items after its own cause and
// not what those before did (landWatches, as for a land's other rows,
// #8572). Combat damage is dealt by no item (CR 510.2). False for a state
// trigger, one that works from another zone, and one this item could trigger
// itself, whose trigger nothing here reads.
func addReturningWatchRowLocked(a *triggerAccess, r *TriggeredAbility) bool {
	if r.State != "" || len(r.Watches) == 0 || !battlefieldRow(r) {
		return false
	}
	for _, k := range r.Watches {
		if k == EventDealDamage && r.DamageWatch.CombatOnly {
			continue
		}
		a.landWatches[k] = true
	}
	return true
}

// returningRowsSeeOwnItem reports whether an event the item itself causes is
// one its returning card's other rows watch.
func returningRowsSeeOwnItem(a *triggerAccess) bool {
	for k := range a.landWatches {
		if a.emits[k] {
			return true
		}
	}
	return false
}

// movesOnlyNamedCards reports a footprint whose every step leaves library
// bottoms and graveyards alone but for the cards it writes: it draws from
// the top of a library, moves a named card out of a graveyard, makes tokens
// or changes a life total. A kind it does not list counts as touching more, as
// does a mill or a scry folded in from a returning card's entry.
func movesOnlyNamedCards(a *triggerAccess) bool {
	for _, s := range a.steps {
		if diesMoveKind(s.Kind) {
			continue
		}
		switch s.Kind {
		case FootprintGainLife, FootprintLoseLife, FootprintLoseLifeEachOpponent, FootprintTargetPlayerLosesLife,
			FootprintLeaverControllerLosesLife, FootprintDamageEachOpponent, FootprintDamageController,
			FootprintDraw, FootprintDrawEachPlayer, FootprintLeaverControllerDraws,
			FootprintLeaverOpponentsDraw, FootprintLeaverOpponentsGainLife,
			FootprintCreateToken, FootprintInvestigate,
			FootprintReturnSourceFromGraveyard, FootprintReturnFromGraveyard:
		default:
			return false
		}
	}
	return len(a.steps) > 0 && len(a.beyondDraw) == 0 && !a.graveyardFeed
}

// diesMoveConflictLocked is accessesConflictLocked's question for this
// file's steps.
//
// a puts a card on the bottom of a library b touches. A draw takes the same
// cards from the top either way: while the batch draws no more than the
// library holds, none of them is the card a put there, and more than that is
// the elimination rule's. A second card put on the bottom, and anything else
// b does to that library, can show the order.
//
// b reads which cards are in a graveyard, and a could add one.
//
// Caller must hold g.mu.
func (g *Game) diesMoveConflictLocked(a, b *triggerAccess) triggerOrderWhy {
	for p := range a.diesMoves.tucks {
		if b.cards[p] && (b.diesMoves.tucks[p] || !movesOnlyNamedCards(b)) {
			return triggerOrderWhy{reason: TriggerOrderReasonLibrary}
		}
	}
	if len(b.diesMoves.graveyardSets) > 0 && mayAddToGraveyard(a) {
		return triggerOrderWhy{reason: TriggerOrderReasonLibrary}
	}
	return triggerOrderWhy{}
}
