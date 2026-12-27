package game

import "github.com/google/uuid"

// sagas.go is the S27 Saga lifecycle (CR 714): the lore counter a
// Saga enters with, the turn-based action that advances it, the
// chapter events that fire off each advance, and the state-based
// action that sacrifices a finished Saga.
//
// Everything here keys off the card's SUBTYPE, not off the catalog.
// A Saga nobody has written a Spec for still enters with a lore
// counter and still advances every precombat main phase — the
// counters are visible on the board, so a player can read the
// chapter off the card and resolve it by hand exactly as the
// pre-S14 sandbox intends. What the catalog adds is the chapter
// ABILITIES (declared with effects.ChapterTrigger) and, as a
// consequence, the final chapter number that the CR 704.5s sacrifice
// needs. A Saga with no declared chapters therefore never
// self-sacrifices, which is the conservative direction: the card
// sits on the battlefield accruing counters rather than vanishing at
// a chapter the engine guessed at.
//
// Three CR rules split across three call sites:
//
//	714.3a  "This Saga enters with a lore counter on it"
//	        → sagaEntersWithLoreCounterLocked, from fireETBHookLocked
//	714.3c  "As a player's precombat main phase begins, that player puts a lore counter on each Saga
//	        they control with one or more chapter abilities"
//	        → advanceSagasForActiveSeatLocked, from the
//	          StepPrecombatMain entry hook; a Saga that has lost its
//	          abilities gets none, and a Saga with bedtime story
//	          (Night of the Flying Merfolk) gets no entry counter and
//	          gets this one as its controller's end step begins instead
//	          (advanceBedtimeStorySagasForActiveSeatLocked)
//	704.5s  a Saga at or past its final chapter, with no chapter
//	        ability of its own still on the stack, is sacrificed
//	        → sagasReadyToSacrificeLocked, from stateBasedActionsLocked
//
// And the chapter abilities themselves (CR 714.2b: "When one or more
// lore counters are put onto this Saga …") fire from wherever the lore
// counters come from — the entry counter, the turn-based action, a
// proliferate, a read-ahead entry (read_ahead.go) — because they fire
// from the one place a counter is put on anything: applyCounterByLocked
// calls loreCountersPutLocked (#2123).
//
// The "still on the stack" clause in the last one is the whole
// reason the rule is worded that way: the final chapter has to
// RESOLVE before the Saga leaves, or Elspeth Conquers Death's third
// chapter would return nothing.

// SagaSubtype is the subtype that makes a permanent a Saga.
const SagaSubtype = "saga"

// IsSaga reports whether the card is a Saga right now, after
// continuous effects. Reads the effective subtypes, so a permanent
// that was turned into a Saga (nothing prints that today) would
// count and a Saga whose types were overwritten would not.
func IsSaga(c Card) bool { return c.HasSubtype(SagaSubtype) }

// SagaFinalChapter returns the highest chapter number the card's
// catalog entry declares, or 0 when the card has no catalog entry,
// no chapter abilities, or no catalog is wired at all.
//
// Derived from the declared triggers rather than stored as its own
// field: the final chapter IS "the biggest number printed on the
// card", so deriving it means a card file that adds a chapter IV can
// never forget to bump a second declaration out of sync with it.
func SagaFinalChapter(c Card) int {
	if CatalogTriggers == nil {
		return 0
	}
	// TriggersForCard: a Saga under a CR 613.1f ability-removing
	// effect has no chapter abilities, so it has no final chapter
	// number — and sagasReadyToSacrificeLocked already declines to
	// sacrifice a Saga whose final chapter is 0, which is what
	// CR 714.4 wants for a Saga that has nothing left to count
	// towards. The designation gate rides along for free; no printed
	// Saga gates a chapter, and one that did would count only the
	// chapters it currently has.
	final := 0
	for _, t := range TriggersForCard(c) {
		if t.Chapter > final {
			final = t.Chapter
		}
	}
	return final
}

// sagaEntersWithLoreCounterLocked puts the CR 714.3 entry lore
// counter on a Saga that has just crossed onto the battlefield, and
// fires the chapter events for whatever chapters that counter
// reached.
//
// Routed through AddCounterForEffect — the CR 614 replacement
// pipeline — for the same reason the starting-loyalty stamp is: the
// counter is put on "as it enters", which is a counter-placement
// event Doubling Season replaces. A Saga entering under a Doubling
// Season really does enter on chapter II, and a direct map write
// would silently skip that.
//
// The already-has-counters guard makes the call idempotent for the
// entry paths that fire the ETB hook more than once, and keeps a
// Saga that somehow entered with counters from a different effect
// from double-stamping.
//
// `ev` is the entry event the Saga landed from, nil for a landing with no
// window behind it.
//
// Caller must hold g.mu.
func (g *Game) sagaEntersWithLoreCounterLocked(cardID uuid.UUID, ev *ReplacementEvent) {
	card := findBattlefieldCard(g, cardID)
	if card == nil || !IsSaga(*card) {
		return
	}
	if card.Counters[CounterLore] > 0 {
		return
	}
	// CR 714.3a is the ability of a Saga WITHOUT read ahead. A Saga
	// with it chose its lore count as it entered (CR 714.3b,
	// read_ahead.go), so it gets no second counter here — unless the
	// catalog has no chapters for it, in which case there was no number
	// to choose and it is the sandbox Saga the file header describes.
	g.RecomputeLayersIfStaleLocked()
	if card = findBattlefieldCard(g, cardID); card == nil {
		return
	}
	if sagaEnteredWithReadAhead(card, ev) {
		return
	}
	// Bedtime story: "Don't put a lore counter on this Saga as it enters."
	if sagaHasBedtimeStory(card) {
		return
	}
	// #1282: the chapter check rides the placement, not the next line.
	// The placement can pause on a CR 616 ordering prompt (a Doubling
	// Season beside a second lore-counter replacement) and return with
	// nothing placed; read on the next line, the lore count was still
	// zero and chapter I was lost. The chapters fire when the counter
	// really lands, inline or from the resume, from
	// applyCounterByLocked (loreCountersPutLocked).
	//
	// #3942, CR 122.6a: an "enters with" counter is put by the
	// permanent's controller, not by whoever's spell put it there.
	err := g.AddCounterByForEffect(card.Controller, cardID, CounterLore, 1)
	if err != nil {
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			Source:   cardID,
			ErrorMsg: err.Error(),
		})
	}
}

// sagaEnteredWithReadAhead reports whether the Saga that just landed chose
// its lore count as it entered (CR 714.3b), so CR 714.3a's counter is not
// owed.
//
// The answer is the entry window's, not the board's now (CR 614.12, as
// entryLostOwnAbilitiesLocked reads it): a Barbara Wright entering beside
// the Saga gives it read ahead once both are on the battlefield, but the
// Saga was never asked for a chapter, so it enters with one lore counter.
// A landing with no window behind it is judged as it stands.
func sagaEnteredWithReadAhead(card *Card, ev *ReplacementEvent) bool {
	if ev != nil && ev.lookAhead != nil {
		la := ev.lookAhead.result
		return la.readAhead && la.finalChapter > 0
	}
	return HasKeyword(card, KeywordReadAhead) && SagaFinalChapter(*card) > 0
}

// advanceSagasForActiveSeatLocked is the CR 714.3 turn-based action
// at the start of the active player's precombat main phase: one lore
// counter onto each Saga that player controls with one or more chapter
// abilities. Under shared team turns each active player does it (CR 805.4).
//
// Routed through the CR 614 window (#3942), marked
// CounterFromTurnBasedAction. A replacement watches for an event
// whatever causes it (CR 614.1), and CR 714.3c says "that player puts a
// lore counter", so Vorinclex, Monstrous Raider doubles the lore
// counter on your Saga and halves an opponent's to none. A replacement
// worded "if an EFFECT would put" (Doubling Season) does not apply,
// because a turn-based action is not an effect (CR 614.16): it doubles
// a Saga's entry counter and does nothing at all on later turns. This
// used to write the counter directly, which got Doubling Season right
// and every replacement that names no effect wrong.
//
// It cannot pause: the action happens as the phase begins, with no
// priority window to ask a CR 616 ordering question in, so the window
// settles now (addCounterMustSettleNowLocked), as a mana ability's
// does.
//
// The set of Sagas is collected before any counter is placed:
// placing one emits a chapter event, a chapter ability can queue a
// trigger, and the trigger harvester runs synchronously inside
// EmitEvent, so holding a pointer into g.Battlefield.Cards across
// the loop would dangle.
//
// Caller must hold g.mu.
func (g *Game) advanceSagasForActiveSeatLocked() {
	g.advanceActivePlayersSagasLocked(false)
}

// advanceBedtimeStorySagasForActiveSeatLocked is bedtime story's
// turn-based action (Night of the Flying Merfolk, a Mystery Booster 2
// playtest card the Comprehensive Rules do not cover): "Put a lore
// counter on it at the beginning of your end step rather than your main
// phase." CR 714.3c's action, moved to the beginning of the active
// player's end step, for the Sagas with bedtime story only; the precombat
// main phase skips them. Caller must hold g.mu.
func (g *Game) advanceBedtimeStorySagasForActiveSeatLocked() {
	g.advanceActivePlayersSagasLocked(true)
}

// advanceActivePlayersSagasLocked has each active player, the active seat
// first, put one lore counter on each Saga they control whose bedtime
// story (sagaHasBedtimeStory) is `bedtime`. Caller must hold g.mu.
func (g *Game) advanceActivePlayersSagasLocked(bedtime bool) {
	for _, id := range g.activeTeamPlayersLocked() {
		if g.playerInGameLocked(id) {
			g.advancePlayersSagasLocked(id, bedtime)
		}
	}
}

// advancePlayersSagasLocked is one player's part of that action. Caller
// must hold g.mu.
func (g *Game) advancePlayersSagasLocked(player uuid.UUID, bedtime bool) {
	g.RecomputeLayersIfStaleLocked()
	var sagas []uuid.UUID
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Controller == player && IsSaga(*c) && !sagaLostItsChapters(c) && sagaHasBedtimeStory(c) == bedtime {
			sagas = append(sagas, c.InstanceID)
		}
	}
	for _, id := range sagas {
		g.advanceSagaLocked(id, player)
	}
}

// sagaLostItsChapters reports whether an effect has left this Saga with no
// chapter abilities (Urza's Saga under Blood Moon, a Summon under
// Humility), so CR 714.3c puts no lore counter on it. A Saga the catalog
// has no chapters for is not one: it prints chapters the engine does not
// know, and advances as the file header describes.
func sagaLostItsChapters(c *Card) bool {
	return c.lostAllAbilities() && SagaFinalChapter(*c) == 0
}

// sagaHasBedtimeStory reports whether a Saga has bedtime story right now:
// its catalog entry declares it (CardDef.BedtimeStory), read through the
// ability key it has now, and it has a chapter ability. A Saga that lost
// its abilities (CR 613.1f) has no bedtime story, and advances in neither
// phase (sagaLostItsChapters).
func sagaHasBedtimeStory(c *Card) bool {
	d := catalogDef(catalogAbilityKeyOf(c))
	return d != nil && d.BedtimeStory && SagaFinalChapter(*c) > 0
}

// advanceSagaLocked has `player` put one lore counter on the named
// Saga (CR 714.3c); the placement fires the chapter events it crossed
// (loreCountersPutLocked). Caller must hold g.mu.
func (g *Game) advanceSagaLocked(cardID, player uuid.UUID) {
	card := findBattlefieldCard(g, cardID)
	if card == nil || !IsSaga(*card) {
		return
	}
	if _, err := g.addCounterMustSettleNowLocked(&ReplacementEvent{
		Kind:                       RepEventCounter,
		CounterTarget:              cardID,
		CounterName:                CounterLore,
		CounterDelta:               1,
		CounterPlacer:              player,
		CounterFromTurnBasedAction: true,
	}); err != nil {
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			Source:   cardID,
			ErrorMsg: err.Error(),
		})
	}
}

// loreCountersPutLocked is CR 714.2b's trigger event: lore counters
// were just put on `cardID`, taking it from `before` to `after`. A Saga
// on the battlefield fires the chapters it crossed.
//
// Called by applyCounterByLocked for every positive lore placement, so
// every source of lore counters — the entry counter, the turn-based
// action, proliferate, a read-ahead entry, a counter a player adds by
// hand — fires chapters the same way, and none fires them twice.
//
// Caller must hold g.mu.
func (g *Game) loreCountersPutLocked(cardID uuid.UUID, before, after int) {
	card := findBattlefieldCard(g, cardID)
	if card == nil || !IsSaga(*card) {
		return
	}
	// #3192: "during any turn you put a lore counter on this Saga" reads
	// this. A fresh slice, never an append into shared capacity: the undo
	// clone holds the backing array too.
	put := make([]PermissionCardRef, len(g.TurnTally.LoreCounterPut))
	copy(put, g.TurnTally.LoreCounterPut)
	g.TurnTally.LoreCounterPut = append(put, PermissionCardRef{ID: cardID, Epoch: card.ObjectEpoch})
	g.fireSagaChaptersLocked(*card, before, after)
}

// fireSagaChaptersLocked emits one EventSagaChapter per chapter
// number in (from, to], in ascending order (CR 714.2b — a chapter
// ability triggers when the counter count becomes greater than or
// equal to its number and was previously less). Chapters beyond the
// card's final one are not emitted: CR 714.4 caps the Saga at its
// last chapter, and a card that gained an extra lore counter from
// somewhere has nothing left to trigger.
//
// Read ahead (CR 702.155a): on the turn a Saga with read ahead
// entered, a chapter fires only if the Saga now has exactly that
// chapter's number of lore counters, so the chapters it skipped never
// trigger. See readAheadRestrictsLocked.
//
// Caller must hold g.mu.
func (g *Game) fireSagaChaptersLocked(saga Card, from, to int) {
	if to <= from {
		return
	}
	final := SagaFinalChapter(saga)
	exactOnly := g.readAheadRestrictsLocked(saga.InstanceID)
	for n := from + 1; n <= to; n++ {
		if final > 0 && n > final {
			return
		}
		if exactOnly && n != to {
			continue
		}
		g.EmitEvent(Event{
			Kind:   EventSagaChapter,
			Actor:  saga.Controller,
			Source: saga.InstanceID,
			Target: saga.InstanceID,
			CardID: saga.InstanceID,
			Amount: n,
		})
	}
}

// sagasReadyToSacrificeLocked returns the battlefield Sagas the
// CR 704.5s state-based action sacrifices right now: lore counters
// at or past the final chapter, and no chapter ability of that Saga
// waiting on the stack or in the trigger queue.
//
// A Saga with no declared chapters (final == 0) is never returned —
// see the file header.
//
// Caller must hold g.mu.
func (g *Game) sagasReadyToSacrificeLocked() []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if !IsSaga(c) {
			continue
		}
		final := SagaFinalChapter(c)
		if final <= 0 || c.Counters[CounterLore] < final {
			continue
		}
		if g.sagaHasChapterOnStackLocked(c.InstanceID) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	return out
}

// sagaHasChapterOnStackLocked reports whether a triggered ability
// sourced from this Saga is still on the stack or still queued to go
// there. Both halves matter: a chapter harvested during the
// precombat-main turn-based action sits on PendingTriggers until the
// next APNAP drain, and the SBA loop runs between those two points.
// Sacrificing there would lose the final chapter entirely, which is
// the exact thing CR 704.5s's "and isn't the source of a chapter
// ability that has triggered but not yet left the stack" clause
// exists to prevent.
//
// Any triggered ability from the Saga counts, not only a chapter
// one: nothing else on a printed Saga triggers, and distinguishing
// them would need a marker on the stack item that carried no other
// information.
//
// Caller must hold g.mu.
func (g *Game) sagaHasChapterOnStackLocked(sagaID uuid.UUID) bool {
	for _, item := range g.StackMeta {
		if item != nil && item.Kind == StackItemTriggered && item.SourceCardID == sagaID {
			return true
		}
	}
	for _, item := range g.PendingTriggers {
		if item != nil && item.SourceCardID == sagaID {
			return true
		}
	}
	// A chapter that is waiting on a player's answer — an optional
	// "you may" prompt, or a target pick — has triggered and has not
	// yet left the stack either. The PendingChoice holds the trigger
	// OFF both queues above until it is answered, so without this the
	// Saga would be sacrificed out from under a prompt nobody could
	// usefully answer.
	for _, ch := range g.PendingChoices {
		if ch != nil && ch.Source == sagaID {
			return true
		}
	}
	return false
}
