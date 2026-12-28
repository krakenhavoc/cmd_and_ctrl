package game

import (
	"errors"

	"github.com/google/uuid"
)

// entry_choice.go — "as this permanent enters, you may pay N life"
// (the Ravnica shockland cycle, CR 614.1c + CR 119.4).
//
// The shape is a replacement effect with a decision inside it, which
// is the one thing the CR 614 pipeline could not previously express.
// The pipeline is synchronous, but it already knows how to STOP: the
// CR 616 ordering prompt and the "may" prompt both bail
// with errReplacementPending and resume from a stashed frame. This
// file adds a third bail of the same family — the difference is that
// answering it costs life, and that the replacement applies when the
// player says NO rather than when they say yes.
//
//	"you may pay 2 life. If you don't, it enters tapped."
//	 ^ decline → Replace runs → ev.EntersTapped = true
//	 ^ pay     → Replace never runs → the land enters untapped
//
// Everything here runs PRE-push, so the permanent's entry is what
// gets replaced. The observable difference from the OnETB workaround
// this superseded (enter tapped, then untap) is that there is no
// tapped window, no untap event, and no trip through the stack — the
// shockland tests count tap events to pin exactly that.

// PendingChoiceEntryPayLife is the "as this enters, you may pay N
// life" prompt. Answered with the same `{apply: bool}` payload as
// the other yes/no kinds — `true` pays, `false` declines — and
// routed by kind in the actions dispatcher.
//
// Declared here rather than in pending_choice.go's const block on
// purpose: the kind, its queue path, its resume path and the
// battlefield-entry push it settles into are one mechanism, and
// keeping them in one file is what makes it reviewable.
//
// The chooser is the entering permanent's controller. PayCost
// carries the human-readable payment ("2 life") for the prompt; the
// authoritative number lives on the effect's EntryLifeCost.
const PendingChoiceEntryPayLife PendingChoiceKind = "entry_pay_life"

// offerEntryLifePaymentLocked handles an applicable replacement that
// charges life to decline. Returns true when a prompt was queued and
// the caller should bail with errReplacementPending.
//
// Returns false when no prompt is possible:
//
//   - the payer can't be identified, or can't legally pay (CR 119.4:
//     a player may pay N life only if their life total is at least
//     N; CR 119.8: a player whose life total can't change may not pay
//     any of it, #1200). A player at 1 life does not get to pay 2, and
//     asking a question whose only answer is "no" is worse than not
//     asking.
//   - the entry can't be resumed (see ReplacementEvent.entryResumable).
//     Pausing an entry site that has no resume would strand the card
//     in its old zone; taking the un-paid branch instead costs the
//     player a choice they'd usually take, which is the weaker and
//     therefore safer failure.
//
// In every one of those cases the replacement is applied inline,
// unprompted — the player "doesn't pay", so the permanent enters
// tapped.
//
// Caller must hold g.mu.
func (g *Game) offerEntryLifePaymentLocked(ev *ReplacementEvent, chosen activeReplacement) bool {
	cost := chosen.effect.EntryLifeCost
	payer := g.entryChoicePlayerLocked(ev, chosen)
	p := g.playerByIDLocked(payer)
	if cost > 0 && ev.entryResumable && p != nil && !p.Eliminated && g.CanPayLifeLocked(p, cost) {
		g.queueEntryPayLifePromptLocked(ev, chosen, payer, cost)
		return true
	}
	// Unaffordable, unattributable or unresumable: the player
	// "doesn't", so the replacement applies.
	g.markReplacementAppliedLocked(ev, chosen.id)
	if chosen.effect.Replace != nil {
		if err := chosen.effect.Replace(ev, g, chosen.source); err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, ErrorMsg: err.Error()})
		}
	}
	return false
}

// entryChoicePlayerLocked resolves WHO an entry replacement's own
// question is put to. The effect's own Controller hook wins (a card
// knows best — for an entering permanent it reads ev.Actor / the
// card's controller), then the generic affected-player rule.
//
// Shared with the reveal-from-hand branch (entry_reveal.go) and named
// for the question rather than for the payment, because the rule was
// never about life: it is "whose permanent is entering".
//
// Caller must hold g.mu.
func (g *Game) entryChoicePlayerLocked(ev *ReplacementEvent, chosen activeReplacement) uuid.UUID {
	if chosen.effect.Controller != nil {
		if id := chosen.effect.Controller(ev, g, chosen.source); id != uuid.Nil {
			return id
		}
	}
	return affectedPlayerForEvent(ev, []activeReplacement{chosen}, g)
}

// queueEntryPayLifePromptLocked queues the pay-life prompt and
// stashes the continuation frame the resume path re-enters with.
//
// Caller must hold g.mu.
func (g *Game) queueEntryPayLifePromptLocked(
	ev *ReplacementEvent,
	chosen activeReplacement,
	payer uuid.UUID,
	cost int,
) {
	reason := chosen.effect.PromptQuestion
	if reason == "" {
		reason = chosen.effect.Label
	}
	var source uuid.UUID
	if chosen.source != nil {
		source = chosen.source.InstanceID
	}
	g.QueueChoiceForEffect(PendingChoice{
		Kind:                 PendingChoiceEntryPayLife,
		Chooser:              payer,
		Count:                1,
		Source:               source,
		Reason:               reason,
		PayCost:              lifeCostString(cost),
		LifeCost:             cost,
		ReplacementEffectIDs: []ReplacementEffectID{chosen.id},
		replacementResume: &replacementResumeFrame{
			ev:         ev,
			applicable: []activeReplacement{chosen},
		},
	})
}

// lifeCostString renders a life payment for the prompt ("2 life").
func lifeCostString(n int) string {
	if n <= 0 {
		return ""
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits) + " life"
}

// ResolveEntryPayLife processes a resolve_choice action for a
// PendingChoiceEntryPayLife entry. `pay` is the controller's answer:
//
//	true  — pay the life; the replacement never fires, so the
//	        permanent enters the way it was going to (untapped).
//	false — decline; the replacement fires (enters tapped).
//
// A "pay" the player can no longer afford — life can change between
// the prompt and the answer — degrades to a decline rather than
// paying them into a negative total.
//
// Either way the apply-loop is re-entered so CR 616.1 can pick up
// anything newly applicable, and the settled event is then pushed
// through applyResolvedReplacementEventLocked, which is what
// actually puts the permanent onto the battlefield.
//
// Caller must NOT hold g.mu.
func (g *Game) ResolveEntryPayLife(choiceID, chooserID uuid.UUID, pay bool) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	idx := -1
	for i, c := range g.PendingChoices {
		if c != nil && c.ID == choiceID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return ErrPendingChoiceNotFound
	}
	choice := g.PendingChoices[idx]
	if choice.Kind != PendingChoiceEntryPayLife {
		return ErrInvalidParam
	}
	if choice.Chooser != chooserID {
		return ErrNotTheChooser
	}
	frame := choice.replacementResume
	g.dequeueChoiceLocked(idx)
	if frame == nil || frame.ev == nil || len(frame.applicable) == 0 {
		return ErrInvalidParam
	}

	ev := frame.ev
	chosen := frame.applicable[0]
	// The decision is made once per event either way, so the effect
	// is marked applied before anything else — a "pay" must not leave
	// the effect eligible to be gathered again on the next iteration.
	g.markReplacementAppliedLocked(ev, chosen.id)

	paid := false
	if pay {
		cost := chosen.effect.EntryLifeCost
		if p := g.playerByIDLocked(chooserID); cost > 0 && g.CanPayLifeLocked(p, cost) {
			var source uuid.UUID
			if chosen.source != nil {
				source = chosen.source.InstanceID
			}
			// #793: the cost path. A shockland's "you may pay 2 life"
			// is a cost paid inside a replacement's own resume, so a
			// CR 616 prompt on it would nest one paused pipeline
			// inside another — the permanent entering untapped on the
			// strength of a payment still waiting to be ordered. It
			// settles in one step instead (CR 119.4 still applies the
			// life-loss replacements; see payLifeAsCostLocked).
			if err := g.PayLifeForEffect(source, chooserID, cost); err != nil {
				g.EmitEvent(Event{Kind: EventEffectError, ErrorMsg: err.Error()})
			} else {
				paid = true
			}
		}
	}
	if !paid && chosen.effect.Replace != nil {
		if err := chosen.effect.Replace(ev, g, chosen.source); err != nil {
			g.EmitEvent(Event{Kind: EventEffectError, ErrorMsg: err.Error()})
		}
	}

	out, err := g.applyReplacementsLocked(ev)
	if errors.Is(err, errReplacementPending) {
		// Another branch-point; the chain keeps unrolling.
		return nil
	}
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		g.clearReplacementEventLocked(ev.ID)
		return err
	}
	defer g.clearReplacementEventLocked(ev.ID)
	// #478: through the shared finisher the other two resumes use,
	// rather than this path's own copy of it. The copy returned nil for
	// a CANCELLED event, which was harmless while the only entry that
	// could ask for life was a land play with nothing waiting on it —
	// and drops a search's shuffle and its caller's Then now that a
	// fetched shockland can be asked.
	return g.finishSettledReplacementLocked(ev, out)
}

// markReplacementAppliedLocked records that one effect has had its
// shot at this event (CR 614.5), allocating the per-event map when
// the resume path is the first thing to touch it.
//
// Caller must hold g.mu.
func (g *Game) markReplacementAppliedLocked(ev *ReplacementEvent, id ReplacementEffectID) {
	if ev == nil {
		return
	}
	if g.replacementsAppliedThisEvent == nil {
		g.replacementsAppliedThisEvent = make(map[ReplacementEventID]map[ReplacementEffectID]bool)
	}
	if _, ok := g.replacementsAppliedThisEvent[ev.ID]; !ok {
		g.replacementsAppliedThisEvent[ev.ID] = make(map[ReplacementEffectID]bool)
	}
	g.replacementsAppliedThisEvent[ev.ID][id] = true
}

// executeEntryToBattlefieldLocked is the ONE finisher for a settled
// battlefield ENTRY: it performs the move with the settled event's
// payload and then runs what the effect that asked for it still owed.
//
// It started life as the resume half alone, and closed a hole that
// predates the shocklands: every battlefield-ENTRY path bails on
// errReplacementPending and trusts the resume path to finish the job,
// but applyResolvedReplacementEventLocked only ever implemented the
// battlefield-LEAVE case, so a paused entry left the card sitting in
// its old zone forever.
//
// #478 made it the finisher for the INLINE path too, for the three
// effect-side entries that reach it through
// enterBattlefieldThroughPipelineLocked — the library search, the exile
// return and the reanimation. Each of those used to have its own copy
// of the push, which is how an entry that paused and one that did not
// drift apart; there is one copy now, and the resume runs exactly the
// code the unpaused path runs. Five sites feed it:
//
//   - the land-play branch, whose push this reproduces exactly;
//   - (since S16.5) stack resolution, which reproduces it PLUS the two
//     jobs only stack resolution does — the resolved Aura's attach and
//     evoke's sacrifice trigger — off the StackItem the event carries;
//   - (since #478) the search, the exile return and the reanimation,
//     whose extra duties ride on ev.entryTail.
//
// The card is located live rather than trusted from ev.OldZone: the
// prompt is asynchronous, and the answer arrives in a later action. But
// the move is REFUSED when the card has left the zone the window opened
// over — it was milled, drawn or exiled while the question was open, so
// this entry can never happen and moving it from wherever it is now
// would rip it out of a zone nobody asked about. Same rule
// pausedZoneChangeStaleLocked prunes by; this is the backstop for a
// departure the prune does not run at.
//
// Returns the entering permanent's ID — the NEW one when the entry
// minted a new object (CR 400.7) — and uuid.Nil when nothing entered.
//
// Caller must hold g.mu.
func (g *Game) executeEntryToBattlefieldLocked(ev *ReplacementEvent) (entered uuid.UUID, err error) {
	defer func() {
		// #3955: the entry of a land played from outside the game is over,
		// whether it landed, was redirected or failed, and the card index
		// stops seeing the container's card.
		if g.outsideEntering == ev.CardID {
			g.outsideEntering = uuid.Nil
		}
		if tailErr := g.runEntryTailLocked(ev, entered); tailErr != nil && err == nil {
			err = tailErr
		}
	}()
	if ev.NewZone != ZoneBattlefield {
		// ADR 0098 Decision 4: the window REDIRECTED the entry — Mox
		// Diamond's "if you don't, put it into its owner's graveyard",
		// and whatever a later replacement did to that (CR 616.2). It
		// never enters (CR 614.6), so nothing entered, and the tail is
		// told so.
		err := g.moveRedirectedEntryLocked(ev)
		// CR 614.6: a later replacement that sent the land elsewhere
		// leaves the declared sacrifice (Land Equilibrium) standing.
		g.queueSacrificesAfterEntryLocked(ev)
		return uuid.Nil, err
	}
	if g.findCardZoneLocked(ev.CardID) == g.Battlefield {
		// Something already resolved the entry; don't double-push.
		return ev.CardID, nil
	}
	l, ok, err := g.landEntryLocked(ev)
	if err != nil || !ok {
		return uuid.Nil, err
	}
	g.runAsEntersOthersLocked([]entryLanding{l})
	// A land played through a permission that says "it gains ..." (Serra
	// Paragon): registered against the permanent it became, before its
	// entry is announced, like the spell's riders.
	if ev.landPlay {
		g.grantGainsForCastLocked(l.entered, ev.landGains)
	}
	g.announceEntryLocked(l)
	g.runEntryHooksLocked(l)
	// #1069: the card has left the zone it came from, and an open
	// choose_cards prompt that still offers it there is offering an
	// answer its own resolver would refuse — a graveyard pick whose
	// candidate this reanimation just took. The entry side's one prune
	// door (battlefield_entry.go). Last, and before the deferred entry
	// tail for the reason executeZoneRouteLocked runs its route tail
	// after its prunes: a withdrawal settles a run leg, and that
	// continuation is the rest of somebody's card.
	g.pruneChoicesAfterArrivalLocked()
	// #4797: a reflexive trigger an entry replacement declared ("enter as
	// a copy … When you do, exile that card", Superior Spider-Man) is
	// created now that the permanent has landed where the replacement
	// left it (move_reflexive.go). An exit gets the same from
	// runMoveTailLocked; this finisher is the entry's.
	g.queueReflexiveTriggersAfterMoveLocked(ev)
	return l.entered, nil
}

// entryLanding is one permanent that has LANDED on the battlefield and
// not yet been announced: the first half of
// executeEntryToBattlefieldLocked, handed to the second.
//
// The finisher used to be one function, which is right for one card
// and wrong for a simultaneous entry (#1322, #1324): CR 603.6a checks
// every permanent on the battlefield "including the newcomers" against
// the event that put them there, so a batch has to land ALL of its
// cards before it announces ANY of them. Splitting the finisher at that
// seam lets the batch (entry_batch.go) run the same landing and the
// same announcement the single-card entry runs, rather than a copy of
// each that drifts — the batch's old phase 2 had already missed the
// CR 707.2 copy and the CR 400.7 reset, the two things a Clone put by
// Genesis Wave and a creature returned from exile by Sword of Hearth
// and Home need.
type entryLanding struct {
	ev *ReplacementEvent
	// moved is the permanent as it landed — after the CR 400.7 reset,
	// the provenance stamp and the CR 707.2 copy — which is the value
	// the ETB hook is keyed on.
	moved Card
	// srcKind is the zone it came from; "" for a created token, which
	// comes from no zone (CR 111.1).
	srcKind ZoneKind
	// srcOwner is the owner of the zone it came from (the graveyard's
	// owner, for "enters from your graveyard"); uuid.Nil for a token and
	// for a shared zone.
	srcOwner uuid.UUID
	// entered is its battlefield ID: the NEW one when the entry minted
	// a new object.
	entered uuid.UUID
	// doors are the Room doors the landing unlocked as it entered
	// (CR 709.5d), announced after EventETB (CR 709.5h).
	doors DoorMask
	// played is CR 305.4's distinction, carried from the settled
	// event's landPlay flag to the record announceEntryLocked reads
	// rather than reaching back into ev for it: true for the one
	// entry that is a land PLAY (CR 305.1), false for every "put"
	// path and for a token, which was never played. See Event.Played.
	played bool
	// landOrdinal is, for a land play, how many lands its player has
	// played this turn counting this one (#6213, Event.LandOrdinal).
	landOrdinal int
	// playedFromExile is the card as it sat in exile, for a land PLAYED
	// from exile (#2651): its CR 607.2a link, which MoveCard clears, is
	// copied onto the Played EventZoneMove. Nil for every other entry.
	playedFromExile *Card
}

// landEntryLocked performs the move a settled entry event describes and
// applies everything that has to be true of the permanent BEFORE any
// event about it fires: controller, tapped, attacking, face-down state
// or public knowledge, provenance, copy, counters and the land-drop
// tally. It emits nothing; announceEntryLocked does.
//
// ok is false, with a nil error, when nothing entered: the card is
// already on the battlefield, or it left the zone the window opened
// over while the question was open.
//
// Caller must hold g.mu.
func (g *Game) landEntryLocked(ev *ReplacementEvent) (l entryLanding, ok bool, err error) {
	var (
		srcKind    ZoneKind
		srcOwner   uuid.UUID
		moved      Card
		stackEpoch int
		// ADR 0141, CR 702.103b: the spell was bestowed, so the
		// permanent it becomes is a bestowed Aura. Read off the stack
		// card before MoveCard clears it (CR 400.7).
		bestowed bool
		// #2651: a land played from exile, read before MoveCard.
		playedFromExile *Card
	)
	src := g.findCardZoneLocked(ev.CardID)
	switch src {
	case g.Battlefield:
		return entryLanding{}, false, nil
	case nil:
		// #762: a CREATED TOKEN, staged in Game.enteringTokens while
		// its entry window was open. It is minted rather than moved —
		// a token comes from no zone at all (CR 111.1) — so it is
		// pushed here and its arrival announces EventTokenCreated
		// rather than a zone move. Everything after that point is the
		// entry every other permanent takes, which is the whole point
		// of it being on this path.
		tok, found := g.takeEnteringTokenLocked(ev.CardID)
		if !found {
			return entryLanding{}, false, ErrCardNotFound
		}
		g.Battlefield.PushTop(tok)
		moved = tok
	default:
		if src.Kind != ev.OldZone {
			return entryLanding{}, false, nil
		}
		srcKind = src.Kind
		srcOwner = src.Owner
		if src.Kind == ZoneStack {
			// ADR 0104: the object's epoch AS A SPELL, read before
			// MoveCard bumps it (CR 400.7) — the key the records
			// that changed its control are pinned by.
			for i := range src.Cards {
				if src.Cards[i].InstanceID == ev.CardID {
					stackEpoch = src.Cards[i].ObjectEpoch
					bestowed = src.Cards[i].Bestowed && ev.stackItem != nil
					break
				}
			}
		}
		if src.Kind == ZoneExile && ev.landPlay {
			for i := range src.Cards {
				if src.Cards[i].InstanceID == ev.CardID {
					before := src.Cards[i]
					playedFromExile = &before
					break
				}
			}
		}
		m, err := MoveCard(src, g.Battlefield, ev.CardID)
		if err != nil {
			return entryLanding{}, false, err
		}
		moved = m
	}
	entered := moved.InstanceID
	if ev.entryTail != nil && ev.entryTail.newObject {
		// CR 400.7, and it happens FIRST: the reset zeroes the tapped
		// flag and the counters, so the settled EntersTapped and
		// EntersWithCounters below have to be applied to the new object
		// rather than to the one that is about to be wiped.
		if newID := g.resetAsNewObjectLocked(entered); newID != uuid.Nil {
			// #5877: an "until" return's follow-up names the card it
			// returns; it follows the card to the new object, before
			// EventETB, so it can trigger on that object's entry.
			g.followUntilThenLocked(entered, newID)
			entered = newID
			moved.InstanceID = newID
		}
	}
	// ADR 0137 / CR 702.167c: what a craft ability exiled to put this
	// permanent here. After the reset above, which clears it, and well
	// before EventETB, so Jadeheart Attendant's enters trigger finds it.
	if ev.entryTail != nil && len(ev.entryTail.craftedWith) > 0 {
		if c := findBattlefieldCard(g, entered); c != nil {
			c.CraftedWith = cloneObjectRefs(ev.entryTail.craftedWith)
			moved.CraftedWith = cloneObjectRefs(ev.entryTail.craftedWith)
		}
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID != entered {
			continue
		}
		if ev.Actor != uuid.Nil {
			g.Battlefield.Cards[i].Controller = ev.Actor
		} else if g.Battlefield.Cards[i].Controller == uuid.Nil {
			g.Battlefield.Cards[i].Controller = g.Battlefield.Cards[i].Owner
		}
		if ev.EntersTapped {
			g.Battlefield.Cards[i].Tapped = true
		}
		break
	}
	// CR 506.3c (#1227): PUT onto the battlefield attacking, never
	// declared — so the attack-declaration lock-in must not mistake
	// this for a staged declaration and announce it. Read off the
	// settled EVENT for the reason EntersTapped is, which is what
	// makes this one line serve both the minted-token branch above
	// (whose creation seeded EntersAttacking off the token) and every
	// card that reaches this door. Before phase 3's EventETB, so an
	// entering attacker's own ETB trigger finds it attacking.
	g.stampEntryAttackerLocked(entered, ev.EntersAttacking)
	// S10-08 (CR 509.4): put onto the battlefield blocking, never
	// declared, read off the settled event for the same reason.
	g.stampEntryBlockerLocked(entered, ev.EntersBlocking)
	if ev.FaceDown != FaceDownNone {
		// CR 708.5, ADR 0082 decision 3: a FACE-DOWN entry — a
		// manifest, or a spell cast face down — lands as a CR 708.2
		// object whose CONTROLLER is its only knower. This REPLACES
		// the public marking below rather than adding to it: the
		// battlefield is a public zone and this is not a public
		// object.
		//
		// It runs before the provenance stamp and well before
		// EventETB, so CatalogKey has already gone silent by the time
		// fireETBHookLocked reads it — a face-down permanent runs no
		// ETB trigger and no "as enters" hook, which is CR 708.2a
		// falling out rather than a special case. `moved` is stamped
		// too because that copy is what the ETB hook is keyed on.
		g.applyFaceDownLandingLocked(g.Battlefield, entered, ev.FaceDown, ev.FaceDownListed)
		moved.SetFaceDownListed(ev.FaceDown, ev.FaceDownListed)
	} else {
		g.markCardKnownInZoneLocked(g.Battlefield, entered)
	}
	// CR 400.7d (#653, #664): what the spell that became this
	// permanent was cast for — the alternative cost AND the optional
	// additional costs, one record. Before the copy and the counters,
	// so nothing can land between the permanent arriving and the
	// record being true of it, and well before EventETB, because both
	// "sacrifice it unless it escaped" and "if it was kicked" are
	// triggers harvested off that event and have to find the answer
	// already there. After the CR 400.7 reset above, which would
	// otherwise wipe it. A nil stackItem is every entry that was not a
	// resolving spell, and writes nothing. See cast_provenance.go.
	g.stampCastProvenanceLocked(entered, ev.stackItem)
	moved.Provenance = g.CastProvenanceForEffect(entered)
	// CR 607.2q (#4687): a card exiled to pay for this spell (the
	// Champions' "behold a Kithkin and exile it") was linked to the spell
	// object; it is linked to the permanent from now on, before EventETB.
	if srcKind == ZoneStack && ev.stackItem != nil {
		g.relinkCostExilesLocked(PermissionCardRef{ID: ev.CardID, Epoch: stackEpoch}, entered)
	}
	// ADR 0141, CR 702.103b: a bestowed spell becomes a bestowed Aura.
	// After the CR 400.7 reset, and before the Aura attach and
	// EventETB in announceEntryLocked, so the attach finds an Aura and
	// an enters trigger finds no creature.
	if bestowed {
		g.seedBestowedEntryLocked(entered, &moved)
	}
	// ADR 0154's 2026-10-23 amendment: a card returning as an Aura is
	// one from the moment it lands, before the host is attached and
	// before EventETB, so an enters trigger finds an Aura and no creature.
	if ev.entersAsAura {
		g.seedReturnedAuraEntryLocked(entered, &moved)
	}
	// ADR 0210, CR 614.1c: a card put onto the battlefield as a
	// different type ("They are Food artifacts", "They're an artifact")
	// is that type from the moment it lands: after the CR 400.7 reset,
	// and before the zone move and EventETB, so an enters trigger looking
	// for a creature finds none.
	g.applyEntryOverwriteLocked(entered, ev)
	// ADR 0104 (CR 110.2b, CR 400.7a): a permanent spell whose control
	// was changed on the stack keeps that change as a permanent, and
	// its default controller is the player who put the spell on the
	// stack. Before any event about the entry goes out, so nothing
	// sees a permanent whose control has not settled.
	if srcKind == ZoneStack && ev.stackItem != nil {
		g.inheritSpellControlLocked(entered, ev.CardID, stackEpoch, ev.stackItem, ev.Actor)
	}
	// CR 707.2 — the copy lands before the counters and before any
	// event, so an ETB trigger never sees the permanent as its own
	// printed self.
	if copied, ok := g.applyEntersAsCopyLocked(ev, entered); ok {
		moved = copied
	}
	g.applyEntryCountersLocked(entered, ev.EntersWithCounters, ev)
	g.applyEntersDevouredLocked(entered, ev.EntersDevoured)
	g.applyEntersDevouredTallyLocked(entered, ev.EntersDevouredTally)
	// S82 GAP12 (borrowed_face.go): "that card becomes this creature's
	// back face", before any event about the entry, so daybound's
	// "enters transformed" at night sees a double-faced permanent.
	if ev.EntersWithBackFace != nil {
		g.applyEntersWithBackFaceLocked(entered, ev.EntersWithBackFace)
		if c := findBattlefieldCard(g, entered); c != nil {
			moved.Faces, moved.Layout = c.Faces, c.Layout
		}
	}
	g.applyEntersTributePaidLocked(entered, ev.EntersTributePaid)
	// ADR 0090, CR 722.3a: "this creature enters prepared". After the
	// copy above, so a Clone copying a preparation card prepares the
	// prepare spell it copied, and before EventETB.
	g.applyEntersPreparedLocked(entered, ev.EntersPrepared)
	// ADR 0103, CR 709.5d: a Room spell's cast door, given as the
	// permanent enters and before EventETB, so the door's statics apply
	// as it arrives. After the copy above: a Clone-like entry of a Room
	// is not the spell that was cast, and its doors stay locked.
	doors := g.applyEntersUnlockedLocked(entered, ev.EntersUnlocked)
	// Per-turn land-drop tally. The land branch in CastSpell bumps
	// this on the path where nothing pauses; this branch is the same
	// land play finishing after a prompt, and it was never bumping
	// it — so every shockland played since PR #268, and now every
	// MDFC land back, was a land drop the legal-move enumerator
	// never saw. Found by the MDFC back-face test; the bug is older
	// and applies to the whole pay-life cycle.
	//
	// CR 305.2: a land PLAY is a land drop and nothing else is. The
	// flag says which entry this is (#478) — inferring it from "a land
	// with no StackItem" was true while the land play and stack
	// resolution were the only resumable entries and would count a
	// fetched, reanimated or blinked land now that they are not.
	//
	// ADR 0102: the drop is the PLAYER's, read off landPlayer, because
	// Actor is the would-be controller and an entry-controller effect
	// can rewrite it.
	landPlayer := ev.landPlayer
	if landPlayer == uuid.Nil {
		landPlayer = ev.Actor
	}
	landOrdinal := 0
	if ev.landPlay && landPlayer != uuid.Nil {
		if g.LandsPlayedThisTurn == nil {
			g.LandsPlayedThisTurn = make(map[uuid.UUID]int)
		}
		g.LandsPlayedThisTurn[landPlayer]++
		landOrdinal = g.LandsPlayedThisTurn[landPlayer]
	}
	// CR 702.145b: at night a daybound permanent enters transformed. Turned
	// over as it lands, before any event about any permanent entering with
	// it, so a created token is turned over too (its arrival is no zone
	// move) and none of a group is seen on its front face and transformed.
	turned := g.dayNightEntryLocked(entered)
	if doors != 0 || turned {
		if c := findBattlefieldCard(g, entered); c != nil {
			moved = *c
		}
	}
	return entryLanding{ev: ev, moved: moved, srcKind: srcKind, srcOwner: srcOwner, entered: entered, played: ev.landPlay, landOrdinal: landOrdinal, doors: doors, playedFromExile: playedFromExile}, true, nil
}

// announceEntryLocked emits what a landed permanent's arrival owes the
// event log — the zone move (or, for a created token, the creation),
// the resolved Aura's attach and EventETB — in the order the single
// entry has always used. The catalog's AsEnters hook is not here; see
// runEntryHooksLocked.
//
// Caller must hold g.mu.
func (g *Game) announceEntryLocked(l entryLanding) {
	ev := l.ev
	if l.srcKind == "" && ev.entryConjured() {
		// ADR 0099 amendment 2026-11-24 (#5948): a conjured card came
		// from no zone and is not a token, so its arrival is a plain
		// move from no zone, the shape a spawned card's has. The log
		// skips it: EventConjured already announced the card.
		g.EmitEvent(Event{
			Kind:    EventZoneMove,
			Actor:   ev.Actor,
			CardID:  l.entered,
			NewZone: ZoneBattlefield,
		})
	} else if l.srcKind == "" && ev.entryTokenNotCreated() {
		// #4994: the token a copy of a permanent spell becomes is not
		// "created" (CR 111.13, CR 608.3f), so its arrival is a move
		// from no zone, the shape a spawn's arrival has: every entry
		// reader sees it, and no creation watcher or tally does. It is
		// a new object all the same, so it gets its source ordinal as an
		// EventTokenCreated would give it (EmitEvent).
		g.noteCreatedSourceLocked(l.entered)
		g.EmitEvent(Event{
			Kind:        EventZoneMove,
			Actor:       ev.Actor,
			CardID:      l.entered,
			NewZone:     ZoneBattlefield,
			BecameToken: true,
		})
	} else if l.srcKind == "" {
		// #762: a created token arrived from no zone, so the
		// announcement is the creation itself (CR 111.1). One event,
		// never two — a token that also emitted a zone move would be
		// counted twice by everything watching permanents arrive.
		g.EmitEvent(Event{
			Kind:   EventTokenCreated,
			Actor:  ev.Actor,
			Source: ev.Source,
			CardID: l.entered,
			Played: l.played,
			// #6213: which land play of the turn this was.
			LandOrdinal: l.landOrdinal,
		})
	} else {
		move := Event{
			Kind:    EventZoneMove,
			Actor:   ev.Actor,
			CardID:  l.entered,
			OldZone: l.srcKind,
			NewZone: ZoneBattlefield,
			Played:  l.played,
			// #6213: which land play of the turn this was.
			LandOrdinal: l.landOrdinal,
		}
		if l.played {
			// #2651: a land played from exile carries its link.
			stampPlayedExiledWith(&move, l.playedFromExile)
		}
		g.EmitEvent(move)
	}
	// #1593: an "as this enters … until end of turn" copy gets its end
	// here, once the zone move above has stamped the object the
	// record has to name, and before EventETB.
	g.settleTimedEntryCopyLocked(ev, l.entered)
	// ADR 0160: an "as this enters, exchange text boxes" choice gets its
	// records here, for the same reason — they pin the stamped object —
	// and before EventETB, so the gained text's enters triggers fire.
	g.settleEntryTextExchangeLocked(ev, l.entered)
	// CR 702.136a (#1556): riot's "it gains haste", once the zone move
	// has stamped the object the record pins, and before EventETB.
	g.grantRiotHasteLocked(ev, l.entered)
	// Dracoplasm: "its power becomes the total power ... of those
	// creatures", a never-ending base size pinned to the permanent, in the
	// same window and for the same reason.
	g.grantEntryBasePTLocked(ev, l.entered)
	// S16.5: the two jobs stack resolution does that no other entry
	// site does. Both need the StackItem, which is why carrying it
	// across the pause is what made the stack site resumable at all.
	// The Aura attach goes between the zone-move and the ETB so an
	// ETB trigger already sees the attachment, exactly as the
	// un-paused path orders it.
	if ev.stackItem != nil {
		g.attachResolvedAuraLocked(l.entered, ev.stackItem)
		// #5929: a permanent spell that entered as a copy of an Aura (Copy
		// Enchantment) chose its host as it entered (CR 303.4f).
		g.attachEnteringAuraLocked(l.entered, ev)
	} else {
		// CR 303.4f (#3158): an Aura put onto the battlefield enters
		// attached to the host its window settled, at the same point.
		g.attachEnteringAuraLocked(l.entered, ev)
	}
	// CR 702.131d, 702.195c: a player this arrival gives the city's blessing
	// or an enduring story has it before anything triggers on the arrival.
	g.settleEarnedDesignationsLocked()
	etb := Event{
		Kind:             EventETB,
		Actor:            ev.Actor,
		CardID:           l.entered,
		EnteredFrom:      l.srcKind,
		EnteredFromOwner: l.srcOwner,
	}
	// #3933: which spell or ability put it here, when one is resolving
	// and the permanent is not that spell itself.
	if ev.stackItem == nil {
		g.stampEntryProvenanceLocked(&etb)
	}
	// #5746: who put it there, for "whenever a player puts a Swamp onto
	// the battlefield" (Thelon's Chant). The same reading Arboria's tally
	// takes just below.
	etb.PutBy = g.entryPutterLocked(l)
	g.EmitEvent(etb)
	// #1997: who put it there, for "during their last turn" (Arboria).
	g.notePermanentPutLocked(l)
	// ADR 0103, CR 709.5h: "when you unlock this door" triggers on a
	// door unlocked as the permanent enters, too. After EventETB, in
	// the same batch.
	if l.doors != 0 {
		if c := findBattlefieldCard(g, l.entered); c != nil {
			actor := ev.Actor
			if actor == uuid.Nil {
				actor = c.Controller
			}
			g.announceDoorsUnlockedLocked(*c, l.doors, actor, true)
		}
	}
}

// runEntryHooksLocked runs the catalog's AsEnters hook for a landed and
// announced permanent, and evoke's sacrifice trigger for a resolved
// spell. It is a step of its own because a simultaneous entry announces
// every card before it runs the first hook (entry_batch.go), so a hook
// that looks at the board sees the whole batch.
//
// Caller must hold g.mu.
func (g *Game) runEntryHooksLocked(l entryLanding) {
	key := CatalogKey(l.moved)
	// ADR 0160: a permanent that entered exchanging text boxes runs the
	// gained text's hook; l.moved predates the exchange.
	if c := findBattlefieldCard(g, l.entered); c != nil && c.TextBox != nil {
		key = catalogKeyOf(c)
	}
	g.fireETBHookLocked(l.entered, key, l.ev)
	if l.ev.stackItem != nil {
		// S9-15: "enters with your choice of" a counter kind, a spell
		// mark's choice, asked as it enters (spell_entry_choice_mark.go).
		g.queueChosenEntryCountersLocked(l.entered, l.ev.stackItem)
		g.queueAltCostEntryTriggerLocked(l.moved, l.ev.stackItem)
		// #3156: a spell cast with its own flash when a sorcery
		// couldn't have been is sacrificed at the next cleanup step.
		g.scheduleOwnFlashCleanupSacrificeLocked(l.entered, l.ev.stackItem)
	}
	// ADR 0170 amendment 2026-11-30 (Land Equilibrium): "puts that land
	// onto the battlefield then sacrifices a land of their choice", the
	// second half of the modified entry (CR 614.6), asked now that the
	// land has landed and been announced.
	g.queueSacrificesAfterEntryLocked(l.ev)
}
