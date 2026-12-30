package game

import (
	"errors"

	"github.com/google/uuid"
)

// zone_route.go is the engine's ONE zone-change path for an
// effect-driven move into a zone other than the battlefield.
//
// AMENDED BY ADR 0115 (commanders die, CR 903.9a). The history below
// is written for the CR 903.9 replacement as it was: one built-in that
// rewrote a commander's move into a library, hand, graveyard or exile.
// Since ADR 0115 PR 3 that built-in applies to a HAND or LIBRARY
// destination only (CR 903.9b). A commander headed for a graveyard or
// exile goes through this primitive like any other card and lands, so
// it dies, is milled, discarded or exiled with every trigger of that
// move, and the CR 903.9a state-based action (commander_return.go)
// asks its owner afterwards. Everything below about a commander's
// PAUSE now describes a bounce or a tuck, and the pause machinery
// still serves any other optional ("may") exit replacement.
//
// Why it exists (#529). CR 903.9 — "if a commander would be put into
// a library, hand, graveyard or exile from anywhere, its owner may
// put it into the command zone instead" — is implemented as a CR 614
// replacement effect (commanderZoneReplacement, builtin_replacements.go).
// A replacement effect only ever fires for a mover that ASKS: it needs
// a RepEventMove pushed through applyReplacementsLocked. Before this
// file exactly two callers did that, both battlefield → graveyard, so
// a commander that was countered, exiled, bounced, tucked or milled
// took a raw MoveCard and its owner was never offered the choice.
// "From anywhere" was honoured from one place.
//
// Patching the six callers would have fixed the six callers. The
// defect is structural: the replacement window was opened by
// individual movers instead of by the primitive they share, so a
// seventh mover reintroduces it for free. So the window moves down
// here, and the movers above are reduced to descriptions of a
// destination.
//
// The battlefield ENTRY side keeps its own path
// (executeEntryToBattlefieldLocked): an entry owes enters-tapped,
// enters-with-counters, enters-as-a-copy and the ETB fire, none of
// which an exit has any use for. This file is the exit half.
//
// #707 folded the sandbox move in. MoveCardByIDAsCommander used to
// keep its own pipeline call, on the grounds that it accepts an
// arbitrary source AND destination — the battlefield included — which
// an exit primitive has no business expressing. True of half of it:
// the half whose destination is the battlefield or the stack is an
// ENTRY and still runs inline over there. The other half IS an exit,
// and keeping its own pipeline call meant keeping its own resume,
// which it never had — a commander moved out of a graveyard, a hand,
// a library or the stack by hand paused on the CR 903.9 prompt and
// the move was simply lost, both answers alike. The exit primitive's
// resume finishes a move from whatever zone the card was in when the
// window opened, so folding the admin exit in gave it one for free.
//
// What this deliberately does not do:
//
//   - routeBattlefieldCardToOwnerGraveyardLocked keeps its own. The
//     destroy / sacrifice / SBA route zeroes battlefield-only state
//     before the move and owes a different fallback when the owner
//     has left the table; it already had a faithful resume of its
//     own before this file existed, and folding the two together
//     would be a second change riding on this one.
//
//   - A batch exit (Farewell, Evacuation — simultaneous.go) that
//     pauses on one card finishes the rest and lets the paused one
//     land when its owner answers. So a card whose exit pauses leaves
//     the battlefield a moment after the rest of the board rather than
//     simultaneously with it, and its leaves-the-battlefield event
//     falls outside that batch. Holding a whole simultaneous exit open
//     across a player prompt needs a continuation frame the engine
//     does not have yet (#478). Before ADR 0115 that was every
//     commander caught in a wrath; a destroyed commander no longer
//     pauses, so it now dies in the batch with everything else.
//
// #853 folded the DISCARD in — the last exit that still moved a card
// with a raw MoveCard, and therefore the last one that never opened
// the window. It brought the other half of a pausable move with it:
// the route's continuation, which a caller with more to do hands over
// instead of writing it on the next line. A multi-card discard
// sequences itself through it rather than looping, and discard.go says
// why. (It was a closure, zoneRoute.then; since #4253 it is data on the
// route, and #4361 S17 deleted the closure.)
//
// #866 made that sequencing ONE body (now routeAllKeyedLocked,
// route_batch_keyed.go) shared by every batched exit, and #893 put the
// mill on it too. The mill above is therefore both shapes at once, on one
// implementation: MillToZoneKeyedForEffect sequences through the
// continuation, because a caller that reads what was milled cannot be
// told while a commander's prompt is open, and the fire-and-forget
// MillToZoneForEffect keeps the loop that proceeds AROUND a paused
// card, because nothing is waiting on its answer and a mill must not
// re-read the top of the library.

// zoneRoute describes one card's motion into a zone, together with
// the bookkeeping that particular route owes beyond the physical
// move. It is the whole input to routeCardToZoneLocked, and it is
// stashed on the ReplacementEvent so a CR 903.9 pause can be
// finished faithfully from the resume path — a tucked commander whose
// owner declines still goes to the BOTTOM of the library if that is
// what the tucking effect said.
type zoneRoute struct {
	// simultaneousEntry is the already-settled entry paired with this
	// sacrifice. It lands before the exit is announced, then announces after
	// it, so each event sees the finished board (Goblin Welder, #1943).
	simultaneousEntry *settledExchangeEntry
	// CardID is the card to move. Its current zone is found by scan,
	// so a caller never has to name the source.
	CardID uuid.UUID

	// Dst is the destination zone kind. DstOwner names the seat for a
	// per-player destination; uuid.Nil means "the card's owner",
	// which is what CR 903.9's "its owner's" destinations all want.
	Dst      ZoneKind
	DstOwner uuid.UUID

	// Actor is stamped on the emitted events. uuid.Nil for routes
	// with no single responsible player.
	Actor uuid.UUID

	// ToBottom sends a ZoneLibrary destination to the bottom rather
	// than the top (Condemn, "put it on the bottom of its owner's
	// library").
	ToBottom bool

	// Depth places a ZoneLibrary destination N cards down from the
	// top — Teferi, Hero of Dominaria's "third from the top" is 3.
	// Zero and 1 both mean the top, which is the default every other
	// library route wants. ToBottom wins if both are set.
	//
	// It rides the route rather than being applied by the caller for
	// the same reason ToBottom does: a commander tucked to depth
	// whose owner is asked about the command zone and declines still
	// lands at the right depth, because nothing has moved until the
	// prompt is answered.
	Depth int

	// FaceDown exiles the card face down in this state (CR 406.3a) —
	// FaceDownExiled for Necropotence, FaceDownForetold for foretell
	// (#658). The zero value, FaceDownNone, is an ordinary face-up
	// move.
	//
	// Face-down exile is the one destination that must NOT mark the
	// table as knowers: who may look is the kind's answer, written by
	// applyFaceDownLandingLocked. See ADR 0069 decision 2 and
	// ExileTopFaceDownForEffect.
	FaceDown FaceDownKind

	// HiddenBy is the hideaway link a FaceDownHidden exile lands with
	// (CR 702.75a, ADR 0091): the permanent object whose hideaway is
	// exiling the card. Stamped BEFORE the face-down knowers are
	// computed, because that permanent's controller is who may look.
	// Meaningless without FaceDown, and ignored on a redirected move —
	// a commander that took the command zone was never hidden.
	HiddenBy PermissionCardRef

	// ExiledWith is the CR 607.2a link a RESOLVING ABILITY's exile lands
	// with (ADR 0155 §8, amending ADR 0066's 2026-10-07 amendment): the
	// source object whose linked ability is exiling the card ("exile
	// target creature … all creature cards exiled with it"). It seeds
	// ReplacementEvent.ExiledWith, the field a replacement exile
	// (Valgavoth) already fills, so both are stamped onto the card by the
	// same two landing functions, and only when the card really lands in
	// exile: a commander its owner moves to the command zone, or a card a
	// replacement sends to a graveyard, is linked to nothing. Set by
	// Game.ExileLinkedForEffect; the zero ref everywhere else.
	ExiledWith PermissionCardRef

	// ExiledWithAbility is which ability of the ExiledWith object is
	// exiling the card (#2651, CR 607.2a): the resolving item's catalog
	// row. Not set by callers: routeCardToZoneLocked fills it from the
	// item resolving when the route names a link (linkedExileAbilityLocked),
	// so every linked verb, hideaway's included, carries it without
	// threading the item through.
	ExiledWithAbility AbilityRef

	// Mill flags a mill (CR 701.17) so the completed move emits
	// EventMill rather than EventZoneMove. Only honoured when the
	// move actually lands in a graveyard: a commander redirected to
	// the command zone was never put into a graveyard, so it was
	// never milled, and no mill payoff should see it.
	Mill bool

	// Discard flags a discard (CR 701.9a) so the completed move emits
	// EventDiscardCard rather than EventZoneMove — the single event
	// every "whenever you discard a card" payoff keys on, and the one
	// Syr Konrad's "put into a graveyard from anywhere other than the
	// battlefield" clause counts a hand card by.
	//
	// Unlike Mill it is honoured WHEREVER the card lands (#853). A
	// commander whose owner takes CR 903.9's offer was still moved out
	// of their hand by a discard, so the discard happened and its
	// payoffs see it; what changed is only where the card ended up.
	// A mill is the other way round because CR 701.17a defines the
	// keyword action by its destination ("puts the top N cards of
	// their library into their graveyard") while CR 701.9a defines a
	// discard by its SOURCE ("move it from its owner's hand").
	Discard bool

	// DiscardCause is why the discard is happening — an effect's
	// instruction, a cost, or the cleanup step's turn-based action. It
	// rides onto the RepEventDiscard this route opens, where Library of
	// Leng and the rest of the cause-sensitive family read it, and onto
	// the EventDiscardCard the completed move emits. Meaningless unless
	// Discard is set; the empty value is normalised to
	// DiscardCauseEffect. #650.
	DiscardCause DiscardCause

	// Source is the card whose effect asked for the move, stamped on
	// the emitted event. The Discard leg has always carried one; #931
	// gave the plain move and the mill one too, because surveil's
	// graveyard leg names the card that surveilled and its EventMill
	// carried that before the leg went through this route. uuid.Nil
	// everywhere else leaves the event exactly as it was.
	Source uuid.UUID

	// MustSettleNow forbids this move from pausing on a player prompt:
	// the pipeline applies what it gathered and skips anything that
	// would ask a question rather than queueing one (see
	// ReplacementEvent.mustSettleNow).
	//
	// What sets it is a card moved to pay a COST (CR 601.2h /
	// CR 602.2b): a discard, a return to hand, an exile from hand or
	// graveyard. Costs are paid as one indivisible step, so a prompt in
	// the middle would leave a spell on the stack with its cost half
	// paid — the argument payLifeAsCostLocked makes for the other half
	// of the same cost line. A commander among those cards is not
	// denied CR 903.9 by it: the owner is asked BEFORE the payment
	// begins (#1397, cost_commander_choice.go), and commanderAnswer
	// below carries the answer onto the move, where the gather applies
	// it without asking.
	MustSettleNow bool

	// Countered flags a counterspell, whose completed move emits
	// EventCounterSpell INSTEAD of EventZoneMove (the historic shape
	// — counter watchers key on it and a zone move would double-
	// count).
	//
	// There is deliberately no flag for retiring the stack item any
	// more (#1318, ADR 0013 §5ad). It used to be DropStackMeta, set by
	// the counter / return-to-hand exit and the sandbox move and by
	// nothing else, so an airbend or any other plain exile of a spell
	// moved the card and left its StackMeta entry behind — a spell
	// record with no card, which the resolver could never clear, and
	// the table wedged. Whether a move retires the record is a fact
	// about the SOURCE zone, so executeZoneRouteLocked reads it there:
	// every card that leaves the stack by this route takes its record
	// with it.
	Countered bool

	// Resolved marks an instant or sorcery card put into its owner's
	// graveyard from the stack as the last step of its own resolution
	// (CR 608.2n), as opposed to one countered or removed by CR 608.2b.
	// It rides onto the completed EventZoneMove (Event.Resolved), and
	// only when the card really landed in a graveyard: haunt on a spell
	// reads it (CR 702.55a, #6083). Set by routeStackCardToGraveyardLocked
	// on its one resolving call.
	Resolved bool

	// Cause is what moved the card (#1320, move_cause.go): a cost, a
	// special action, a rule or a manual move, named by the caller that
	// knows it. Left zero, routeCardToZoneLocked fills it from the
	// resolving stack item — the effect case, which every effect exit
	// shares and so none of them has to name.
	Cause MoveCause

	// Sacrifice says this battlefield exit is a SACRIFICE (CR 701.21a)
	// rather than a destruction, so the leg announces EventSacrifice
	// while the permanent is still on the battlefield, before the
	// window opens over its move. Only meaningful with
	// ViaBattlefieldLeave, which is the only route a sacrifice takes.
	//
	// It also picks the rule the leg's "this way" answer is read by:
	// routeLegLandedLocked sends a sacrifice to sacrificedThisWayLocked
	// rather than to destroyedThisWayLocked. #910.
	//
	// It is deliberately NOT a flavour of Destruction below, and the
	// template says so by building on battlefieldExitRoute: a sacrifice
	// is not a destruction (CR 701.21a), so the CR 701.19 regeneration
	// built-in must never see one.
	Sacrifice bool

	// CostOf is, on a sacrifice paid as an activated ability's cost, the
	// permanent whose ability it is (#4427): the announcement names it
	// as the cost's source (Event.CauseSource), so the log can tell a
	// permanent sacrificed for its own ability (a fetch land, a
	// Treasure) from one sacrificed to another's. uuid.Nil on every
	// other route, a spell's cost included. Read only by that
	// announcement, before the move's CR 614 window opens, so a paused
	// frame's mirror does not carry it (and a cost settles without
	// pausing, MustSettleNow).
	CostOf uuid.UUID

	// ViaBattlefieldLeave says the physical move belongs to
	// executeBattlefieldLeaveLocked rather than to
	// executeZoneRouteLocked — the destroy / sacrifice / SBA exit,
	// which keeps its own mover for the reasons listed at the top of
	// this file and is the one exit in the engine that does.
	//
	// Such a route carries no destination of its own (the event's
	// NewZone is authoritative there, as it is everywhere else); it
	// rides along for its continuation, so a caller that has to know what the
	// destruction actually DID gets the same continuation every other
	// exit already had. #815.
	ViaBattlefieldLeave bool

	// Destruction marks this exit as a DESTRUCTION (CR 701.8a) rather
	// than a sacrifice, a legend-rule death, an illegally attached
	// Aura or a zero-counter state-based action, all of which take the
	// same ViaBattlefieldLeave exit. It rides onto
	// ReplacementEvent.Destruction, where the CR 701.19 regeneration
	// built-in reads it. #667.
	//
	// CantBeRegenerated is the rider a destroying effect prints
	// alongside it (CR 701.19c). Meaningless without Destruction.
	Destruction       bool
	CantBeRegenerated bool

	// StateBased marks a Destruction performed by a state-based action
	// (CR 704.5g, 704.5h) rather than by an effect. It rides onto
	// ReplacementEvent.StateBasedDestruction, where the CR 122.1c
	// shield-counter built-in reads it (#2000). Meaningless without
	// Destruction.
	StateBased bool

	// simultaneousExit carries the pre-move copies for a destroy batch
	// whose current leg may pause. The snapshot has to be active around
	// the physical move on BOTH paths: the inline path and the later
	// replacement-prompt resume. Keeping it only on the caller's stack
	// loses it while the prompt is open, so a watcher that died earlier
	// in the wipe cannot see the resumed leg leave (#815).
	//
	// Read-only after construction. Unexported engine plumbing.
	simultaneousExit []Card

	// AsCommander is the sandbox move_card action's "yes, send this
	// commander back to the command zone" flavour flag (#707). It is
	// NOT a gate on the CR 903.9b built-in — that gate was dropped in
	// #171 and the replacement has been destination-only ever since —
	// and it rides the route only so the breadcrumb on the event
	// (ReplacementEvent.asCommanderMove) survives a pause along with
	// everything else the move was asked for. Its one effect since
	// ADR 0115 is moveCardByRefLocked's: for a graveyard or exile
	// destination it pre-answers CR 903.9a once the move has landed
	// (returnCommanderPreAnsweredLocked).
	AsCommander bool

	// commanderAnswer is the CR 903.9 answer the card's owner gave
	// BEFORE the move (#1397): a cost payment asks first and then
	// settles (cost_commander_choice.go), so the question cannot be
	// asked here. It rides onto ReplacementEvent.commanderAnswer, where
	// the gather reads it. Zero — unasked — everywhere else.
	commanderAnswer commanderZoneAnswer

	// The route's continuation, as data. It is the rest of whatever asked
	// for the move, run once this one has reached a TERMINAL outcome —
	// landed, replaced away (CR 614.10), or asked for a move that was not
	// one. A pause is not terminal: the resume reaches it later, through
	// executeZoneRouteLocked. #853: it exists because a move can PAUSE,
	// and a caller with more to do cannot just do it on the next line.
	// Cleared THROUGH the pointer as it runs (runRouteTailLocked), which
	// is why cloneReplacementResume gives an undo snapshot its own copy of
	// the route. At most one is set. (#4361 S17 deleted the closure form,
	// `then`, once its last writer, an entry choice's sacrifice, was
	// keyed.)
	//
	// faceDownLegs is one leg of a face-down exile batch (#4253 slice 3,
	// exile_face_down_keyed.go).
	faceDownLegs *faceDownExileRun

	// batchLegs is one leg of a route batch (#4253 slice 9,
	// route_batch_keyed.go), and discardLegs one leg of a discard batch
	// (discard_keyed.go).
	batchLegs   *routeBatchRun
	discardLegs *discardBatchRun
}

// hasTail reports whether the route carries a continuation.
func (r *zoneRoute) hasTail() bool {
	return r != nil && (r.faceDownLegs != nil || r.batchLegs != nil || r.discardLegs != nil)
}

// detachTail takes the continuation off the route and returns a route
// value that still carries it, for a caller that runs it later (the ADR
// 0178 life-after-move sequence, a discard that became an entry).
func (r *zoneRoute) detachTail() zoneRoute {
	out := *r
	r.faceDownLegs, r.batchLegs, r.discardLegs = nil, nil, nil
	return out
}

// runRouteTailLocked runs a settled route's continuation exactly once.
// The continuation is cleared before it runs, so a tail that re-enters
// the pipeline on the same route value cannot run itself twice.
//
// Every TERMINAL outcome of a routed move goes through here — landed,
// cancelled, or never a move at all — because a caller sequencing a
// batch through the tail has to be told even when the answer is
// "nothing happened", or it waits forever. A PAUSE is not terminal:
// the resume reaches this function later, through
// executeZoneRouteLocked.
//
// Caller must hold g.mu.
func (g *Game) runRouteTailLocked(r *zoneRoute) error {
	if r != nil && r.simultaneousEntry != nil {
		l, ok, err := g.landSimultaneousEntryLocked(r)
		if err != nil {
			return err
		}
		if ok {
			g.runAsEntersOthersLocked([]entryLanding{l})
			g.announceEntryLocked(l)
			g.runEntryHooksLocked(l)
			g.pruneChoicesAfterArrivalLocked()
		}
	}
	if r == nil {
		return nil
	}
	if legs := r.faceDownLegs; legs != nil {
		r.faceDownLegs = nil
		return g.runFaceDownExileStepLocked(legs)
	}
	if legs := r.batchLegs; legs != nil {
		r.batchLegs = nil
		return g.runRouteBatchLegLocked(r, legs)
	}
	if legs := r.discardLegs; legs != nil {
		r.discardLegs = nil
		return g.runDiscardBatchLegLocked(legs)
	}
	return nil
}

// abandonZoneRouteLocked is the terminal outcome a paused route reaches
// when its prompt is taken AWAY rather than answered. Two things do
// that, and before #865 both simply discarded the frame:
//
//   - the prompt is DROPPED because its chooser left the game
//     (cleanupStackForEliminatedLocked, CR 800.4a);
//   - the prompt is PRUNED because the card moved by some other route
//     while the question was open, so the move it is asking about can
//     never happen (pruneStaleZoneChangeChoicesLocked / #605, and its
//     answer-path twin dropStaleReplacementResumeLocked).
//
// Despite the name it is the abandon-side dispatcher for EVERY
// replacement event kind, not just a routed exit: every caller reaches
// it with whatever frame the discarded prompt was holding, and the
// switch inside decides what that kind owes. #982's enumeration test
// reads that switch, so a new kind cannot arrive here undecided.
//
// NOTHING MOVES and no event is emitted. A paused route has moved
// nothing (see routeCardToZoneLocked), so the card is still in its old
// zone and the route's own bookkeeping never happened — which is the
// same shape a CR 614.10 cancellation has, and the reason a discard
// abandoned here fires no EventDiscardCard: CR 701.9a defines a
// discard as the move OUT of the hand, and there was none.
//
// WHAT IT OWES IS THE CONTINUATION. #808 made "the player left" a
// terminal outcome of the life and damage tails for exactly this
// reason: a caller sequencing a batch through a continuation has to be
// told even when the answer is "nothing happened", or it waits
// forever. Without this a two-card discard stopped after the first
// card and a wipe stopped after the commander — the rest of the batch,
// and the caller's own "then draw two" / "for each creature destroyed
// this way", were dropped on the floor with the frame.
//
// The leg is reported as NOT LANDED, and it reports itself: every
// reader of a route's outcome reads the live board rather than being
// handed a verdict (destroyedThisWayLocked, landedInZoneLocked), and
// the board still has the card where it was. So an abandoned leg is
// not counted as destroyed, exiled, bounced or discarded, and needs no
// flag to say so.
//
// Caller must hold g.mu, and must already have taken the prompt out of
// g.PendingChoices.
func (g *Game) abandonZoneRouteLocked(frame *replacementResumeFrame) error {
	if frame == nil || frame.ev == nil {
		return nil
	}
	ev := frame.ev
	// The CR 614.5 once-per-event bookkeeping the abandoned event was
	// holding: nothing else will release it now.
	g.clearReplacementEventLocked(ev.ID)
	// One arm per ReplacementEventKind, for the reason
	// finishSettledReplacementLocked's switch carries: #982's
	// enumeration test (replacement_kind_gate_test.go) reads this
	// switch, so a new kind cannot reach the abandon path with nobody
	// deciding what it owes. Naming the kinds that owe NOTHING is half
	// the value — the keyword action was silently one of them until the
	// test said so.
	switch ev.Kind {
	case RepEventCreateTokens:
		// #762: an abandoned CREATION makes nothing, and the rest of
		// the card behind it still has to be told. Nothing is staged
		// yet — the tokens are not minted until the window settles.
		return g.abandonTokenCreationLocked(ev)
	case RepEventKeywordAction:
		// #982: and an abandoned KEYWORD ACTION, which this path was
		// missing. "Scry 2, then draw a card" whose CR 616 ordering
		// prompt is taken away has scried nothing and still owes the
		// draw — the same call finishSettledReplacementLocked makes for
		// a cancelled one. Before this the continuation went out with
		// the frame.
		return g.abandonKeywordActionLocked(ev)
	case RepEventRollDice:
		// #4307: unreachable. A roll's window never pauses
		// (mustSettleNow), so it has no prompt to drop or prune.
		return nil
	case RepEventCopySpell:
		// #5918: unreachable. A copy instruction's window never pauses
		// (mustSettleNow), so it has no prompt to drop or prune.
		return nil
	case RepEventMill:
		// #569: an abandoned MILL has read no cards off the library —
		// the plan is made after the amount settles — and the caller
		// reading "the cards milled this way" still has to be told.
		return g.abandonMillLocked(ev)
	case RepEventMove, RepEventDiscard:
		// ADR 0102: a card an entry-controller effect re-stamped goes
		// back to what it carried. A no-op for every other move.
		g.restoreEntryControllerLocked(ev)
		// #762: an abandoned ENTRY of a CREATED TOKEN leaves the token
		// staged and unentered. It never reached the battlefield, so it
		// never existed (CR 111.1). A no-op for every other entry.
		g.dropEnteringTokenLocked(ev.CardID)
		if err := g.runRouteTailLocked(ev.zoneRoute); err != nil {
			return err
		}
		// #478: a paused ENTRY is abandoned the same way and owes the
		// same answer. A fetch whose entry prompt is taken away — its
		// chooser left, or the card left the library by another route
		// while the question was open — moved nothing, and the search
		// behind it has to be told so, or its shuffle and its caller's
		// Then wait forever. A move carries a route or an entry tail,
		// never both, so this is one call and a no-op for every exit.
		// Since #762 a token creation threads the rest of its batch
		// through the same tail.
		return g.runEntryTailLocked(ev, uuid.Nil)
	case RepEventCounterSpell:
		// #4056: an abandoned counter countered nothing — the spell is
		// still on the stack — and the effect behind it ("if that spell
		// is countered this way, …") still has to be told it was not.
		return g.runRouteTailLocked(ev.zoneRoute)
	case RepEventLife, RepEventDamage:
		// finishDroppedReplacementLocked settles these two itself, with
		// their own tails and an amount of zero, and never reaches
		// here; the prune and the stale-resume paths only ever hold a
		// zone change. Nothing to do either way — the tail has already
		// run, and running it again through the cleared pointer would
		// be a no-op rather than a second payout.
		return nil
	case RepEventDraw, RepEventCounter, RepEventStepTransition, RepEventProduceMana, RepEventExtraTurn:
		// No continuation exists on any of the five, so an abandoned
		// one owes nobody an answer. A cancelled step transition is a
		// SKIP and does move the cursor (CR 500.11), but only when its
		// prompt is ANSWERED — one taken away leaves the step where it
		// was, which a player can always advance.
		//
		// #1222: a mana production never gets here at all, because it
		// sets mustSettleNow and so never queues the prompt this path
		// drops. Written down rather than left to the fall-through, for
		// the reason the switch exists (#982).
		return nil
	}
	return nil
}

// routeCardToZoneLocked opens the CR 614 replacement window for a
// move of r.CardID into r.Dst and, once the pipeline settles on a
// destination, performs the move through executeZoneRouteLocked.
//
// Returns paused=true when the pipeline queued a player prompt. In
// that case NOTHING has moved: the card is still sitting in its old
// zone, no event has been emitted, and the move completes from
// applyResolvedReplacementEventLocked when the player answers. Every
// caller has to be able to tolerate that, which is why the bool is
// returned rather than swallowed — ExileTopFaceDownForEffect in
// particular has to know not to read the same top card again.
//
// A caller with something to do AFTER the move hands it over as the
// route's continuation (a keyed batch run) rather than writing it on the
// next line, and then ignores the
// bool: the continuation runs from the landing either way, inline when
// nothing paused and from the resume when something did. That is how
// a multi-card discard sequences itself (#853).
//
// Caller must hold g.mu.
func (g *Game) routeCardToZoneLocked(r zoneRoute) (paused bool, err error) {
	// #865: every exit of this function but the PAUSE is terminal for
	// the route — it landed, it was cancelled, it was never a move, or
	// it was refused — so the caller's continuation runs from all of
	// them, from here, rather than from each branch remembering to. A
	// pause is not terminal: the resume reaches the tail later, through
	// executeZoneRouteLocked. The landing path has already run the tail
	// through this same pointer by the time this defer fires, and
	// runRouteTailLocked clears the continuation as it runs, so it
	// cannot run twice.
	defer func() {
		if paused {
			return
		}
		if tailErr := g.runRouteTailLocked(&r); tailErr != nil && err == nil {
			err = tailErr
		}
	}()
	src := g.findCardZoneLocked(r.CardID)
	if src == nil {
		return false, ErrCardNotFound
	}
	if src.Kind == ZoneStack {
		// #1255, CR 608.2h: a spell leaving the stack without
		// resolving can still be copied by an effect that names it
		// without targeting it (a storm trigger whose spell was
		// countered in response). Taken here, before the move, while
		// the card and its item are still the spell's. A resolving
		// spell's item is already out of StackMeta, so this records
		// nothing for it — resolution is not a writer (ADR 0043
		// decision 16). #1318: EVERY stack exit, not only the ones
		// that used to say DropStackMeta; an airbent spell is as
		// copyable as a countered one.
		g.rememberLeavingSpellLocked(r.CardID)
	}
	if r.Cause.Kind == "" {
		// #1320: the effect case. Captured HERE, onto the route, so a
		// move that pauses on a CR 903.9 prompt carries its cause to
		// the resume rather than reading the slot again later.
		r.Cause = g.resolutionCauseLocked()
	}
	if src.Kind == ZoneBattlefield && g.routeExileBarredLocked(r, r.CardID) {
		// #6099, CR 101.2: a triggered ability can't make its controller
		// exile a creature token The Master, Multiplied protects. Nothing
		// moves and no window opens; the caller's continuation still runs,
		// as for any move that is not one.
		return false, nil
	}
	if r.ExiledWith.ID != uuid.Nil && r.ExiledWithAbility == (AbilityRef{}) {
		// #2651: the linked ability, captured here for the same reason.
		r.ExiledWithAbility = g.linkedExileAbilityLocked(r.ExiledWith)
	}
	if src.Kind == ZoneStack && g.stackCopyLocked(r.CardID) {
		// #1340, CR 707.10a / 704.5e: a COPY of a spell leaving the
		// stack goes nowhere, whichever verb moved it. It skips the
		// replacement window as well as the landing: no replacement
		// has a card to act on (a copy is not a commander, not a
		// flashback card, not anything Rest in Peace can exile), and
		// a copy must never pause on a prompt about a zone it will
		// not reach. The last-known record above is already taken.
		// executeZoneRouteLocked owns the drop, so the resume path and
		// this one cannot drift, and the caller's continuation runs
		// from its terminal outcome as it does for every other exit.
		return false, g.executeZoneRouteLocked(&ReplacementEvent{
			Kind:         RepEventMove,
			Actor:        r.Actor,
			CardID:       r.CardID,
			OldZone:      ZoneStack,
			NewZone:      r.Dst,
			NewZoneOwner: r.DstOwner,
			zoneRoute:    &r,
		})
	}
	if src.Kind == ZoneStack && r.Countered && r.Dst == ZoneBattlefield {
		// #5931: a counter that puts the card onto the battlefield
		// instead of into its owner's graveyard (Desertion) is an ENTRY,
		// owed the CR 614 entry window, the controller stamp and the
		// ETB. counter_onto_battlefield.go.
		return false, g.counterOntoBattlefieldLocked(&r)
	}
	dstZone, _, err := g.routeDestinationLocked(r.CardID, r.Dst, r.DstOwner)
	if err != nil {
		return false, err
	}
	if dstZone == src {
		// Already there. Historically each mover short-circuited this
		// itself (exile-an-exiled-card, bounce-a-card-in-hand); the
		// pipeline must not fire for a move that isn't one. The
		// caller's continuation still runs: "nothing to do" is an
		// answer, and a batch sequenced through the tail needs it.
		return false, nil
	}

	ev := &ReplacementEvent{
		Kind:            RepEventMove,
		Actor:           r.Actor,
		CardID:          r.CardID,
		OldZone:         src.Kind,
		NewZone:         r.Dst,
		NewZoneOwner:    dstZone.Owner,
		zoneRoute:       &r,
		asCommanderMove: r.AsCommander,
		mustSettleNow:   r.MustSettleNow,
		commanderAnswer: r.commanderAnswer,
		ExiledWith:      r.ExiledWith,
	}
	if r.Discard {
		// #650: a discard is its own event kind, because what a discard
		// replacement watches for is the DISCARD and not the zone move
		// underneath it. Everything else on the event is the same, and
		// every exit site downstream reads the two kinds together
		// (isExitMove).
		ev.Kind = RepEventDiscard
		ev.DiscardPlayer = r.Actor
		ev.DiscardCause = r.DiscardCause
		if ev.DiscardCause == "" {
			ev.DiscardCause = DiscardCauseEffect
		}
		// ADR 0153 §1: who caused it, for "a spell or ability an
		// opponent controls causes you to discard". r.Cause is already
		// resolved above, so the effect case names the resolving STACK
		// ITEM's controller (CR 113.8), never the source card's. A cost,
		// the cleanup step and a manual move leave it uuid.Nil: nobody's
		// spell or ability made the player discard.
		ev.Source = r.Source
		if r.Cause.Kind == MoveCauseEffect {
			ev.DiscardCauseController = r.Cause.Controller
		}
	}
	out, err := g.applyReplacementsLocked(ev)
	if errors.Is(err, errReplacementPending) {
		// A prompt is queued and the resume owns the move now. The
		// event's tracking map entry deliberately survives: the
		// resume re-enters the apply-loop with the same ev.ID.
		return true, nil
	}
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		g.clearReplacementEventLocked(ev.ID)
		return false, err
	}
	defer g.clearReplacementEventLocked(ev.ID)
	if out == nil || out.Canceled {
		// CR 614.10 with a null replacement: the move simply does not
		// happen. The caller's continuation still runs — see
		// runRouteTailLocked — from the deferred call above, unless a
		// replacement declared a life change before the cancel: that
		// still happens (ADR 0178, CR 614.6), and the continuation
		// waits for it. Likewise an extra turn (ADR 0188) and a token
		// creation (#4522). Read off `ev`,
		// not `out`: applyReplacementsLocked returns nil for a cancelled
		// event, so the instructions a replacement declared before the
		// cancel are only reachable through the event itself.
		if len(ev.lifeAfterMove) > 0 || len(ev.extraTurnsAfterMove) > 0 || len(ev.tokensAfterMove) > 0 {
			return false, g.runMoveTailLocked(ev)
		}
		return false, nil
	}
	return false, g.executeZoneRouteLocked(out)
}

// executeZoneRouteLocked performs the physical move for a settled
// RepEventMove carrying a zoneRoute. Shared by the inline path above
// and by the resume path (ResolveOptionalReplacement →
// applyResolvedReplacementEventLocked), so a paused move and an
// unpaused one cannot drift apart.
//
// The event's NewZone / NewZoneOwner are authoritative — a
// replacement may have rewritten them (CR 903.9 to the command zone,
// Stone of Erech's graveyard → exile, Whip of Erebos exiling what
// would leave the battlefield). The route's per-destination flags are
// re-read against the SETTLED destination, not the requested one.
//
// Caller must hold g.mu.
func (g *Game) executeZoneRouteLocked(ev *ReplacementEvent) (err error) {
	if ev == nil || ev.zoneRoute == nil {
		return ErrInvalidParam
	}
	// #8655, ADR 0249 rule 6: an Oathbreaker whose owner declined rule
	// 906.10 before a cost was paid is not asked again by CR 903.9a once
	// it lands. Deferred, so it reads the card where the move put it.
	if ev.commanderAnswer == commanderZoneDecline {
		defer g.clearOathbreakerDeclinedDueLocked(ev.CardID)
	}
	if ev.Kind == RepEventDiscard && ev.NewZone == ZoneBattlefield {
		// ADR 0153 §2: a discard a replacement settled on the
		// battlefield (Obstinate Baloth) is an ENTRY, which owes its
		// own CR 614 window, ETB and controller stamp. Handed off before
		// the route tail below is registered: the entry can pause, and
		// the rest of the discard batch belongs to its continuation.
		// Both the inline path and the CR 616 resume reach this line.
		return g.discardOntoBattlefieldLocked(ev)
	}
	// #865: this function is only ever reached for a route that is
	// going to settle here, so EVERY exit of it is terminal — the move
	// landed, it was not a move at all, or it was refused — and the
	// caller's continuation runs from all of them. A refused move is as
	// terminal as a completed one, and a batch waiting on the tail must
	// not be left waiting; finishBattlefieldLeaveLocked makes the same
	// call for the other exit.
	//
	// #866: a sequenced batch carries its pre-move copies on the route
	// so the leg that runs on the far side of a CR 903.9 prompt is
	// still part of the same simultaneous exit — the same thing
	// finishBattlefieldLeaveLocked does for the destroy route. It is
	// registered FIRST so LIFO runs it LAST: the continuation, like
	// that one's, runs with the batch still open. Empty for every
	// unbatched move, where publishing is a no-op.
	defer g.publishSimultaneousExitLocked(ev.zoneRoute.simultaneousExit)()
	defer func() {
		// ADR 0178: a replacement's declared life change runs first, and
		// the route's continuation waits for it (runMoveTailLocked).
		if tailErr := g.runMoveTailLocked(ev); tailErr != nil && err == nil {
			err = tailErr
		}
	}()
	r := *ev.zoneRoute
	src := g.findCardZoneLocked(ev.CardID)
	if src == nil {
		return ErrCardNotFound
	}
	if src.Kind == ZoneStack && g.stackCopyLocked(ev.CardID) {
		// #1340: a copy of a spell ceases to exist instead of landing
		// (CR 707.10a) — spell_copy.go. Checked before the destination
		// resolves, because a copy has no destination to resolve: its
		// owner's hand or graveyard is never reached, and a seat that
		// has left the table must not turn this into an error.
		g.spellCopyLeavesStackLocked(ev.CardID, r)
		return nil
	}
	// dstOwnerID is kept alongside `actor` because the two diverge: a
	// route's own Actor (below) is who is stamped on the emitted event
	// (the mover), while dstOwnerID is whoever's ZONE the card actually
	// landed in — the one ShuffleDestinationLibrary below needs, since
	// "shuffle it into ITS OWNER'S library" names the card's owner, not
	// necessarily the player the move is attributed to.
	dstZone, dstOwnerID, err := g.routeDestinationLocked(ev.CardID, ev.NewZone, ev.NewZoneOwner)
	if err != nil {
		return err
	}
	if src.Kind == ZoneBattlefield && ev.NewZone == ZoneExile && g.routeExileBarredLocked(r, ev.CardID) {
		// #6099, CR 614.6: a replacement turned a triggered ability's
		// move of a protected creature token into an exile (Rest in Peace
		// on "put it into its owner's graveyard"). The modified event is
		// the trigger's and can't happen (CR 101.2): the impossible
		// instruction is ignored, and the token stays.
		return nil
	}
	if dstZone == src {
		// The redirected destination is the zone the card is already
		// in — a mill or a library-search redirecting a card BACK into
		// the same library it was about to leave (Blightsteel milled
		// from the top). There is no move to make, MoveCard included,
		// but ShuffleDestinationLibrary still means something here: the
		// card is not going anywhere, and it still has to end up at a
		// random position rather than exactly where it started. #1735.
		if ev.ShuffleDestinationLibrary && dstZone.Kind == ZoneLibrary {
			_ = g.ShuffleLibraryForEffect(dstOwnerID)
		}
		return nil
	}
	actor := dstOwnerID
	if r.Actor != uuid.Nil {
		actor = r.Actor
	}
	redirected := dstZone.Kind != r.Dst

	fromBattlefield := src.Kind == ZoneBattlefield
	var lki exitLKI
	// #4395: why, and by whose resolution, for a battlefield exit
	// (leave_cause.go). Zero for a move from anywhere else.
	var leave leaveMark
	if fromBattlefield {
		// LKI, and the CR 400.7 forget — battlefield_exit.go.
		lki = g.battlefieldExitLocked(ev.CardID)
		leave = leaveMark{cause: leaveCauseOfRoute(r), source: g.leaveSourceLocked(r.Cause)}
	}
	// The pre-move card, for CR 708.9 below: MoveCard clears the
	// face-down state on the way through (CR 400.7), so "was this a
	// face-down permanent" can only be asked before it runs.
	before, hadBefore := g.cardInZoneLocked(src, ev.CardID)
	moved, err := MoveCard(src, dstZone, ev.CardID)
	if err != nil {
		return err
	}
	// CR 708.9: a face-down PERMANENT that moves to another zone is
	// revealed by its owner. FIRST, before the destination's own
	// knowledge rule below, and that order is the rule: the reveal is
	// what every player SAW, and the destination then decides what
	// they still KNOW. A morph tucked into a library is revealed to
	// the table and then lost in it (CR 401.2); one exiled face down
	// is revealed and then unreadable again. Reveal last would leave
	// every seat able to read a library card by position.
	if hadBefore {
		g.revealFaceDownExitLocked(before, src.Kind)
	}

	// Destination bookkeeping. All of it is keyed on where the card
	// actually LANDED, so a redirect to the command zone cannot carry
	// a face-down flag or a to-the-bottom instruction with it.
	//
	// MoveCard has already cleared the face-down state for every
	// destination (ADR 0069 decision 5), so the only thing left to do
	// here is set it again when the destination IS a face-down state.
	// The two former `FaceDown = false` arms are gone with it.
	faceDown := r.FaceDown != FaceDownNone && !redirected && dstZone.Kind == ZoneExile
	switch {
	case faceDown:
		// Who may look is the kind's answer (CR 406.3 for a plain
		// exile: nobody, the player who exiled it included; CR
		// 702.143d for a foretold card: its owner). Replacing the
		// knowledge set rather than leaving it alone matters — a
		// scryed library card has a knower, and carrying that in
		// would let exactly one seat read a card nobody may.
		if r.HiddenBy.ID != uuid.Nil {
			for i := range dstZone.Cards {
				if dstZone.Cards[i].InstanceID == ev.CardID {
					dstZone.Cards[i].HiddenBy = r.HiddenBy
					break
				}
			}
		}
		g.applyFaceDownLandingLocked(dstZone, ev.CardID, r.FaceDown, nil)
	case dstZone.Kind == ZoneLibrary:
		// A library is a hidden zone (CR 401.2). Whoever could read
		// this card a moment ago cannot now.
		for i := range dstZone.Cards {
			if dstZone.Cards[i].InstanceID == ev.CardID {
				dstZone.Cards[i].ClearKnown()
				break
			}
		}
	}
	if !faceDown {
		g.markCardKnownInZoneLocked(dstZone, ev.CardID)
	}
	if (r.ToBottom || r.Depth > 1) && !redirected && dstZone.Kind == ZoneLibrary {
		c, err := dstZone.Remove(ev.CardID)
		if err != nil {
			return err
		}
		if r.ToBottom {
			dstZone.PushBottom(c)
		} else {
			dstZone.InsertFromTop(c, r.Depth)
		}
	}
	// A replacement's "put it on the bottom of that library instead"
	// (ReplacementEvent.PutOnLibraryBottom, Wheel of Sun and Moon): once the
	// card has really settled in a library, whatever depth the route
	// itself carried.
	if ev.PutOnLibraryBottom && dstZone.Kind == ZoneLibrary {
		if c, err := dstZone.Remove(ev.CardID); err == nil {
			dstZone.PushBottom(c)
		}
	}
	// ADR 0013 §5ah: "shuffle it into its owner's library instead" is
	// a genuine shuffle, not a placement — Blightsteel Colossus and
	// the Eldrazi titans' graveyard clause both leak the card's
	// position if it merely lands. Runs after any ToBottom/Depth
	// reposition above (moot against a full shuffle, but this is the
	// one place both can never race each other) and only once the
	// card has actually settled in a library — dstZone.Kind is the
	// SETTLED destination, already past any further redirect this
	// window applied. dstOwnerID is a real player ID here or
	// routeDestinationLocked would have returned ErrPlayerNotFound.
	if ev.ShuffleDestinationLibrary && dstZone.Kind == ZoneLibrary {
		_ = g.ShuffleLibraryForEffect(dstOwnerID)
	}
	// #2530: "exiled with" the permanent whose replacement sent it
	// here, stamped once the card has actually landed in exile.
	stampExiledWithLocked(dstZone, ev.CardID, ev.ExiledWith, ev.exiledWithAbility(), g.Turn.Seq)
	stampExileCounterLocked(dstZone, ev.CardID, ev.ExileCounter, ev.ExileCounterCount)
	g.stampExiledByAbilityLocked(dstZone, ev.CardID, ev.moveCause())
	if src.Kind == ZoneStack {
		// #1318: the source zone decides, not a flag on the route. A
		// card that has left the stack is no longer a spell (CR 400.7),
		// so its record goes with it — counter, bounce, airbend, the
		// sandbox move, and any exit a future caller adds. A resolving
		// spell's record is already gone (resolveTopOfStackLocked
		// deletes it first), so there is nothing to do for one.
		if _, ok := g.StackMeta[ev.CardID]; ok {
			delete(g.StackMeta, ev.CardID)
			g.recomputeSplitSecondLocked()
		}
	}

	// Complete the entry paired with this exit before announcing either.
	// Its triggers see the new board, but its own leaves/dies abilities did
	// not exist before this simultaneous event and cannot see the exit.
	landing, entryLanded, entryErr := g.landSimultaneousEntryLocked(ev.zoneRoute)
	if entryErr != nil {
		return entryErr
	}
	previousMixed := g.mixedEntry
	if entryLanded {
		g.mixedEntry = landing.entered
	}
	defer func() { g.mixedEntry = previousMixed }()

	// Events. A counterspell keeps its historic single-event shape;
	// so does a discard; everything else emits a zone move, promoted
	// to EventMill when the card really did land in a graveyard off a
	// mill. One event per route, never two — Syr Konrad and Bloodchief
	// Ascension both watch the whole family and would double-count a
	// move that emitted its own kind AND a zone move.
	switch {
	case r.Countered:
		// #10207: where the countered card really went, so the log can
		// say so when it was not the graveyard (a signature spell or an
		// Oathbreaker sent home by rule 906.10, a flashback spell
		// exiled, Hinder's library). Watchers keep reading the card's
		// zone, as they did before the event carried one.
		out := Event{
			Kind:        EventCounterSpell,
			Target:      ev.CardID,
			CardID:      ev.CardID,
			CounteredTo: dstZone.Kind,
		}
		r.Cause.stampCause(&out)
		g.stampCounterSourceLocked(&out, r.Cause.Item)
		g.EmitEvent(out)
	case r.Discard:
		// CR 701.9a: the discard is the move OUT of the hand, so it
		// happened whatever the window did with the destination — a
		// commander put into the command zone instead was still
		// discarded, Library of Leng putting it on top of the library
		// was still a discard, and Megrim, Containment Construct and
		// the rest of the family still see it. NewZone is where the
		// card really went, so a listener that cares can tell.
		//
		// #650: it also carries the CAUSE now, so the log can say why
		// and a payoff that cares ("a spell or ability an opponent
		// controls causes you to discard") has it beside the Source.
		out := Event{
			Kind:         EventDiscardCard,
			Actor:        actor,
			Source:       r.Source,
			CardID:       ev.CardID,
			OldZone:      src.Kind,
			NewZone:      dstZone.Kind,
			DiscardCause: ev.DiscardCause,
		}
		r.Cause.stampCause(&out)
		g.EmitEvent(out)
	default:
		kind := EventZoneMove
		if r.Mill && dstZone.Kind == ZoneGraveyard {
			kind = EventMill
		}
		out := Event{
			Kind:     kind,
			Actor:    actor,
			Source:   r.Source,
			CardID:   ev.CardID,
			OldZone:  src.Kind,
			NewZone:  dstZone.Kind,
			Resolved: r.Resolved && src.Kind == ZoneStack && dstZone.Kind == ZoneGraveyard,
		}
		r.Cause.stampCause(&out)
		leave.stamp(&out)
		g.EmitEvent(out)
		if kind == EventMill {
			g.markMilledLocked(dstZone, ev.CardID)
		}
	}
	if fromBattlefield {
		ltb := Event{
			Kind:    EventLTB,
			Actor:   actor,
			CardID:  ev.CardID,
			NewZone: dstZone.Kind,
		}
		r.Cause.stampCause(&ltb)
		lki.stamp(&ltb)
		g.EmitEvent(ltb)
		// A permanent leaving the battlefield can invalidate a queued
		// "sacrifice a creature of your choice" prompt (Grave Pact).
		// Same reason executeBattlefieldLeaveLocked re-checks here:
		// the state-check loop does not run while a choice is queued.
		g.pruneSacrificeChoicesLocked()
	}
	if entryLanded {
		g.mixedEntry = previousMixed
		g.runAsEntersOthersLocked([]entryLanding{landing})
		g.announceEntryLocked(landing)
		g.runEntryHooksLocked(landing)
		g.pruneChoicesAfterArrivalLocked()
	}
	// CR 712.21, ADR 0145: a melded permanent landed as two cards. The
	// carrier is ev.CardID and has had everything above; the other card
	// gets its own landing here. CR 903.9c first: a melded commander
	// sent to the command zone instead takes only its commander card
	// there, and the other goes where the move was going.
	if isMultiCardPtr(&moved) {
		landed := dstZone
		if redirected && dstZone.Kind == ZoneCommand {
			g.sendMeldPassengersOnAtLocked(moved, dstZone, r.Dst, actor, r.ToBottom, r.Depth, leave)
		} else {
			g.landMeldPassengersLocked(moved, src.Kind, landed, actor,
				r.ToBottom && !redirected, depthIf(!redirected, r.Depth),
				!(ev.ShuffleDestinationLibrary && landed.Kind == ZoneLibrary), leave)
		}
	}
	// #1045: and any choose-cards prompt that still OFFERS this card
	// as a candidate is offering a card that is no longer in the zone
	// its answer is re-checked against — a discard prompt whose hand
	// was wheeled away, a graveyard pick that has been exiled. Also
	// unconditional, and for the same reason: the hand and the
	// graveyard strand a prompt exactly as the battlefield does. First
	// of the two, so the drop's own continuation (a run leg settling
	// with nothing) runs before anything the stale-move prune starts.
	g.pruneCardSetChoicesLocked()
	// #605: a card that has just landed invalidates any OTHER queued
	// prompt still asking about a move of the same card out of the
	// zone it has now left. Unconditional — an exit from the stack or
	// a graveyard can strand a sibling prompt just as a battlefield
	// one can.
	g.pruneStaleZoneChangeChoicesLocked()
	// #853: and now the rest of whatever asked for this move, with the
	// card already where it is going and its event already emitted, so
	// a continuation that starts the next move or reads the log sees
	// this one finished. Last, because it may queue the next prompt —
	// which is why it is the deferred terminal outcome above rather
	// than a line here.
	return nil
}

// routeDestinationLocked resolves a destination zone kind + owner to
// a concrete *Zone and the actor to stamp on the move's events.
//
// A per-player destination with no named owner resolves to the CARD's
// owner, which is what every CR 903.9 destination means ("its owner's
// graveyard", "its owner's hand"). An unseated owner falls back the
// way the pre-existing movers already did: exile for a graveyard or
// command-zone destination — so the engine never carries a reference
// into a dead player's zone — and ErrPlayerNotFound for hand and
// library, where there is no sensible public substitute.
//
// Caller must hold g.mu.
func (g *Game) routeDestinationLocked(cardID uuid.UUID, dst ZoneKind, dstOwner uuid.UUID) (*Zone, uuid.UUID, error) {
	switch dst {
	case ZoneExile:
		return g.Exile, uuid.Nil, nil
	case ZoneBattlefield, ZoneStack:
		// Not an exit. The entry path owns these.
		return nil, uuid.Nil, ErrZoneNotFound
	}
	owner := dstOwner
	if owner == uuid.Nil {
		card, ok := g.LookupCardForEffect(cardID)
		if !ok {
			return nil, uuid.Nil, ErrCardNotFound
		}
		owner = card.Owner
	}
	p := g.playerByIDLocked(owner)
	if p == nil {
		if dst == ZoneGraveyard || dst == ZoneCommand {
			return g.Exile, uuid.Nil, nil
		}
		return nil, uuid.Nil, ErrPlayerNotFound
	}
	switch dst {
	case ZoneGraveyard:
		return p.Graveyard, p.ID, nil
	case ZoneHand:
		return p.Hand, p.ID, nil
	case ZoneLibrary:
		return p.Library, p.ID, nil
	case ZoneCommand:
		// ADR 0207, CR 717.6a: an Astrotorium-backed card put into
		// the command zone goes to its owner's junkyard.
		return g.commandPileForIDLocked(p, cardID), p.ID, nil
	}
	return nil, uuid.Nil, ErrZoneNotFound
}
