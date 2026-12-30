package game

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/google/uuid"
)

// delayed.go — S22: CR 603.7 delayed triggered abilities.
//
// "At the beginning of the next end step, return that card to the
// battlefield" is not a triggered ability on a permanent. It is a
// one-shot instruction created by a resolving spell or ability that
// sits outside every zone until its condition is met, fires exactly
// once, and then ceases to exist. `TriggeredAbility` cannot express
// it: that shape is declared statically on a catalog Spec and
// harvested by walking the battlefield, so it needs a source card in
// play — and the whole point of a delayed trigger is that the thing
// that created it is usually gone (an instant in the graveyard, a
// creature that left).
//
// So delayed triggers live on the Game as their own queue:
//
//	spell / ability resolves → ScheduleDelayedTriggerForEffect
//	  → g.DelayedTriggers  (dormant, survives Clone / RestoreFrom)
//	  → step entry matches DelayedTrigger.At
//	    → fireDelayedTriggersLocked builds a StackItem
//	    → PendingTriggers → StackMeta → resolve
//
// Two properties that shape the design:
//
//   - **It uses the stack.** A delayed trigger is a triggered ability
//     (CR 603.7b), so it goes on the stack via the same
//     PendingTriggers queue the harvester feeds and every player gets
//     a response window before it resolves. Applying the effect
//     straight from the step hook would deny that, exactly as
//     applying an ordinary trigger from `Build` would.
//
//   - **"Next" is free.** The queue is drained on step ENTRY only, so
//     an ability created *during* an end step cannot fire in that same
//     end step — the entry hook for it has already run. It waits for
//     the next one, which is precisely CR 603.7b without any
//     "created this step" bookkeeping. That timing is observable: a
//     blink cast in an opponent's end step returns the permanent a
//     whole turn later, not moments afterwards.
//
// Serialisation / undo: the queue is deep-copied by cloneLocked and
// swapped wholesale by RestoreFrom, and it is projected onto the wire
// as GameView.DelayedTriggers so a client (and the replay log built
// from those snapshots) can see what is still owed.
//
// A delayed trigger is DATA (ADR 0041 phase 3, tier 2, #1497): what it
// does is a Body KEY into the registry in effect_bodies.go plus plain
// EffectParams, and an event condition is a Condition key plus
// CondParams. So the queue snapshots verbatim and a table with a
// trigger waiting is still a restore point — where a closure here
// froze the restore point for as long as the trigger was owed, which
// for an earthbent land was as long as the land lived.

// DelayedTrigger is one pending "at the beginning of the next
// <step>, do X" instruction. Created by ScheduleDelayedTriggerForEffect
// from a resolving effect; removed from the queue when it fires.
type DelayedTrigger struct {
	// ID identifies this trigger in the queue and on the wire.
	// Minted by ScheduleDelayedTriggerForEffect when left Nil.
	ID uuid.UUID

	// Controller is the player who controls the delayed ability —
	// the controller of the spell or ability that created it (CR
	// 603.7d). They get the resulting stack item, and it is their
	// APNAP slot the trigger drains in.
	Controller uuid.UUID

	// SourceCardID is the card whose text created the trigger. Kept
	// for attribution in the stack overlay and the event log; the
	// trigger fires whether or not that card still exists, which is
	// the normal case (the instant that made it is in a graveyard).
	SourceCardID uuid.UUID

	// SourceObject is the OBJECT that source was when the trigger was
	// scheduled (#1418). CR 603.7d makes a delayed trigger's source
	// the source of the ability that created it, so when the creating
	// item is resolving and names SourceCardID, this is that item's
	// own StackItem.SourceObject; otherwise it is the object the card
	// was at scheduling time (a resolving spell on the stack).
	// Stamped by ScheduleDelayedTriggerForEffect when left zero, and
	// copied onto the fired item, so a "this" in the delayed effect
	// never names a new object the card became while it waited.
	SourceObject ObjectRef

	// SourceTurnOvers is the source card's Card.TurnOvers when this
	// delayed trigger was created (ADR 0152 §3): CR 701.28e's reference
	// point for a delayed trigger is its creation, not the moment it is
	// put on the stack. Stamped by ScheduleDelayedTriggerForEffect and
	// copied onto the fired item.
	SourceTurnOvers int

	// Label is the stack-overlay copy, in the same shape ordinary
	// triggers use: "Waterbender's Restoration — return the exiled
	// creatures".
	Label string

	// At is the step whose BEGINNING fires this trigger. StepEnd for
	// the overwhelmingly common "at the beginning of the next end
	// step"; StepUpkeep for rebound-shaped effects.
	At Step

	// ControllerTurnOnly restricts the trigger to a step of the
	// CONTROLLER's own turn: "at the beginning of YOUR next main
	// phase" (Mana Drain) rather than "the next turn's upkeep"
	// (Arcane Denial, which any player's upkeep satisfies). When set,
	// a matching step on another player's turn leaves the trigger
	// queued instead of firing it.
	ControllerTurnOnly bool

	// OnExtraTurn binds the trigger to ONE extra turn (ADR 0059
	// Decision 8): the ExtraTurn.Ref TakeExtraTurnsForEffect returned.
	// Zero is unbound — any turn's matching step fires it. Bound, a
	// matching step fires it only while Turn.ExtraRef is that ref, which
	// is "at the beginning of THAT turn's end step" (Final Fortune, Last
	// Chance). A bound trigger whose turn is dropped (its player left,
	// CR 800.4k) or ends without reaching the step is swept at the next
	// turn change, which is the Final Fortune ruling: "If you end up
	// skipping the extra turn that is gained, you do not lose the game."
	OnExtraTurn int

	// OnPhaseID binds the trigger to ONE phase instance of the turn it
	// was scheduled in (ADR 0188 Decision 5): the id AddPhasesForEffect
	// returned for an added combat, "at the beginning of THAT combat"
	// (Moraug, Fury of Akoum; World at War). Zero is unbound. Phase ids
	// restart every turn, so OnSeq names the turn the id belongs to and
	// the trigger fires only while both match. ScheduleDelayedTriggerForEffect
	// stamps OnSeq itself (a phase can only be in the current turn's plan)
	// and refuses an id that is neither the phase in progress nor in the
	// plan. A bound trigger whose phase never begins (the turn was ended,
	// CR 724.1, or an effect removed it) is swept as the next turn begins.
	OnPhaseID int
	OnSeq     int

	// TurnOf restricts the trigger to a step of ONE NAMED PLAYER's
	// turn: "at the beginning of THAT PLAYER's next end step" (The
	// Eternal Wanderer's +1 returns an opponent's card on the
	// opponent's turn, #1538). It is the named-player sibling of
	// ControllerTurnOnly and is checked beside it: both must hold
	// when both are set. Unlike making that player the trigger's
	// Controller, it leaves CR 603.7d alone: the delayed ability is
	// still controlled by whoever's effect created it, so they get the
	// stack item and their APNAP slot. uuid.Nil means no restriction.
	// A step of another player's turn leaves the trigger queued; if the
	// named player has left the game their turn never comes and the
	// trigger is dropped.
	TurnOf uuid.UUID

	// AfterThisTurn is the input half of "at the beginning of the end step
	// on YOUR NEXT turn" (Kav Landseeker): the trigger may not fire in the
	// turn it was scheduled in, even when that turn is the controller's and
	// the step has not begun yet. ScheduleDelayedTriggerForEffect turns it
	// into NotBeforeSeq and clears it.
	AfterThisTurn bool

	// NotBeforeSeq is the first Turn.Seq the trigger may fire in; zero is
	// no bar. Stamped from AfterThisTurn, so it survives a restore (which
	// CreatedSeq does not).
	NotBeforeSeq int

	// CreatedSeq identifies the turn the trigger was scheduled on.
	// Not used for firing (see the "next is free" note above) —
	// it's there for the wire view and for debugging a queue that
	// somehow never drains.
	CreatedSeq int

	// Cards is the trigger's payload: the card instances the effect
	// acts on, captured when the trigger was created. Stamped onto
	// the fired StackItem's Targets as TargetCard refs, so the
	// Effect reads them off the item exactly as a targeted trigger
	// reads its chosen target — and cloneStackItem deep-copies them
	// for free.
	//
	// The CR 608.2b existence re-check applies to those refs, which
	// is the behaviour a return-from-exile wants: a card that is no
	// longer where the trigger left it does nothing rather than
	// erroring.
	Cards []uuid.UUID

	// Body is what the trigger does when its stack item resolves — a
	// function registered with DelayedBody (effect_bodies.go). A typed
	// BodyRef, not a string: the only way to hold one is to register the
	// body, so an unregistered or typo'd key cannot be written here at
	// all (#1568 review). It reads the payload from item.Targets, the
	// controller from item.Controller and anything else from Params.
	// Required: the zero BodyRef is refused by the scheduler.
	Body BodyRef

	// Params is the body's plain data: the factory arguments a closure
	// used to capture (Mana Drain's mana value, Arcane Denial's
	// victim, a madness card's epoch).
	Params EffectParams

	// On is the EVENT condition, the #663 alternative to At: "when
	// you NEXT CAST an instant or sorcery spell this turn, copy that
	// spell" (Doublecast). The kinds are the same cheap pre-filter
	// TriggeredAbility.Watches is, read by the one hook in
	// triggerHarvester.OnEvent.
	//
	// Empty means "step-conditioned", which is every trigger this
	// file held before #663. A trigger may carry both At and On;
	// whichever condition is met first fires it, and it fires once.
	// See the 2026-09-18 amendment to ADR 0026, which reverses §1-2
	// for this case and says why.
	On []EventKind

	// Condition narrows On to the event the card actually names — the
	// key of a function registered with DelayedCondition, the delayed
	// sibling of TriggeredAbility.AppliesTo with a DelayedTrigger in
	// the source's place because there is no source card to hand it.
	// Empty means every event of a watched kind matches.
	//
	// A condition registered with DelayedEachCondition also names the
	// objects the event concerns, and the trigger triggers once for each
	// of them with that object as the item's payload (CR 603.2c; ADR
	// 0187 amendment 2026-10-16): Gaze of Pain's "whenever a creature you
	// control attacks and isn't blocked".
	Condition ConditionRef

	// CondParams is the condition's plain data: the spell filter a
	// "when you next cast" reads, for instance.
	CondParams EffectParams

	// OptionalQuestion is the CR 603.5 "you may" on a fired trigger,
	// asked of the trigger's controller through the harvester's own
	// prompt, because the dispatch is the harvester's. Empty for the
	// mandatory case, which is every card on this seam today. A
	// question, not a TriggerOptionalPrompt: the prompt's Chooser is a
	// closure, and the controller is who a delayed trigger asks.
	OptionalQuestion string

	// Duration is how long this trigger is owed for — the SAME CR
	// 611.2 duration model the scoped statics use (ADR 0063,
	// duration.go), because "this turn" means the same thing to a
	// delayed trigger as it does to a Giant Growth and one switch
	// should decide it. Plain data, no closures, so it clones and
	// snapshots verbatim.
	//
	// Nil means "no duration", which is what a step-conditioned
	// trigger wants: "at the beginning of the NEXT end step"
	// scheduled during an end step has to outlive this turn.
	//
	// A step-conditioned trigger WITH a duration is CR 603.7b's other
	// case: "at the beginning of each combat this turn" (Full
	// Throttle) fires at every matching step inside the duration and is
	// removed by the duration sweep, not by firing (ADR 0059 sub-PR
	// 2b).
	// ScheduleDelayedTriggerForEffect stamps UntilEndOfTurn on an
	// event-conditioned trigger that names none, because most printed
	// ones say "this turn". One that does not is handed
	// IndefiniteDuration() by its caller: "When this Aura leaves the
	// battlefield, that creature's controller sacrifices it" (Animate
	// Dead, ADR 0154 decision 6) waits for as long as the game lasts,
	// survives every cleanup step, and still fires once (CR 603.7b).
	Duration *Duration

	// --- CR 610.3: an "until" return (#1729, until_return.go) -------

	// Until marks this record as NOT a triggered ability at all: it is
	// the second one-shot effect of an exile "until" an event, which
	// CR 610.3 creates "immediately after the specified event". It
	// never goes on the stack, no trigger suppressor stops it, and it
	// does not leave with its controller (CR 800.4a/d name triggered
	// abilities, which this is not). ScheduleUntilReturnForEffect is
	// the only writer. Its record lives in this queue so it clones,
	// snapshots and projects with everything else that is still owed.
	Until bool

	// UntilLeaves is "until <this object> leaves the battlefield": the
	// return is due once that object (instance AND CR 400.7 epoch) is
	// no longer on the battlefield, by whatever route — including
	// leaving the game with its owner, which emits no zone-change event
	// (ADR 0060) but is still the object leaving the battlefield.
	// Zero for an event-keyed "until", which uses On and Condition.
	UntilLeaves ObjectRef

	// Due is an event-keyed "until" whose event has happened and whose
	// return has not run yet. The return runs at the next flush point
	// (resolveUntilReturnsLocked), which is before any player receives
	// priority and before the state-based actions.
	Due bool

	// UntilThen is the follow-up an "until" return to the battlefield
	// carries (#5877): the body of a triggered ability that triggers
	// when the returned card enters under this record's Controller's
	// control THIS WAY — Lagrella, the Magpie's "When an exiled card
	// enters under your control this way, put two +1/+1 counters on
	// it." It is not a triggered ability of the source (which is gone
	// by then, and the returned card is a new object no ability could
	// name before it existed), so the flush schedules it as an
	// event-conditioned delayed trigger immediately before the return
	// (scheduleUntilThenLocked). UntilThenLabel is that trigger's label.
	// Zero on every other record.
	UntilThen      BodyRef
	UntilThenLabel string

	// --- CR 603.7b: a trigger that keeps triggering (#2169) ----------

	// Repeats keeps an event-conditioned trigger queued after it fires:
	// "whenever a creature you control deals combat damage to that
	// player THIS TURN" (Great Train Heist). CR 603.7b ends a delayed
	// trigger the first time it triggers "unless it has a stated
	// duration", and this is the stated duration: the trigger fires on
	// every matching event until Duration runs out (cleanup, for "this
	// turn"), which the same sweep that ends a Full Throttle does. A
	// suppressed match does not fire it and does not end it. It is not
	// tied to its source: the spell that made it is in a graveyard.
	Repeats bool

	// OncePerBatch is CR 603.2c for a repeating trigger: the printed
	// "whenever you ATTACK this turn" (Dalkovan Encampment) is one
	// occurrence per declaration however many creatures were declared,
	// and the engine emits one EventAttack per creature. With this set
	// the trigger fires once for each event batch (the guard
	// TriggeredAbility.OncePerBatch uses, keyed by the trigger's ID).
	// Meaningful only with Repeats; a one-shot trigger fires once anyway.
	//
	// With an each-condition it fires once for each OBJECT in each batch
	// (and each damage instance) instead (#3997): "whenever a creature is
	// dealt damage this turn" (Shriveling Rot) is one occurrence for each
	// creature dealt damage at the same time, however many sources dealt
	// it. See objectsNotYetFiredInBatchLocked.
	OncePerBatch bool

	// ThroughCleanup keeps an event-conditioned trigger past the cleanup
	// step's own duration sweep: it is dropped as the NEXT turn begins
	// instead. "When you lose control of that Equipment this turn" (Stolen
	// Uniform) must still be listening when the "until end of turn" theft
	// it answers ends in that same cleanup step, whose control change is
	// only seen once the layers settle after the sweep (CR 514.2: both
	// end at once, so the loss happens while "this turn" still holds).
	ThroughCleanup bool

	// ManaTapSubtype and ManaAdds are the CR 605.1b twin: a triggered
	// MANA ability a spell sets up for the turn. "Until end of turn,
	// whenever a player taps a Swamp for mana, that player adds an
	// additional {B}" (Bubbling Muck) is ManaTapSubtype "Swamp",
	// ManaAdds "{B}". Such a record has no Body and no stack item:
	// fireManaTriggersLocked reads it beside the permanents' own mana
	// triggers, and it resolves at once (CR 605.4a). Always has a
	// Duration. Plain data, so it snapshots verbatim. ManaTapAnyLand and
	// ManaAddsOneOfTheTypesProduced (turn_mana_any_land.go) are the
	// "any land" and "one mana of any type that land produced" readings.
	ManaTapSubtype string
	ManaAdds       string

	// ManaTapControllerOnly narrows a triggered mana record to the
	// player who set it up: "until end of turn, whenever YOU tap a
	// Mountain for mana, add an additional {R}" (Pyre Rhymer // Molten
	// Tide, #3504). Unset it fires for every player's tap, which is what
	// "a player" (High Tide, Bubbling Muck) prints. The record's
	// Controller is the player compared against, so it follows the
	// production's pool owner (ManaProduced.Controller), not the
	// land's controller; they are the same player for every printed
	// card, and the pool is who the extra mana lands with.
	ManaTapControllerOnly bool

	// CopiesSpell is the spell an epic trigger copies at each of its
	// controller's upkeeps (CR 702.50a, #6141, epic.go): the card and its
	// stack item as they resolved, as snapshot records. Nil on every other
	// trigger. Plain data, never mutated once scheduled.
	CopiesSpell *EpicSpell

	// WhileExiled is CR 603.4's intervening "if that card is exiled" on
	// a step-conditioned trigger (Ertai's Meddling, #6221;
	// delayed_recast.go): the trigger triggers only while this object
	// (instance AND CR 400.7 epoch) is in exile, and once it is not it is
	// a new object the trigger can never name again, so the trigger is
	// dropped. Zero for every other trigger.
	WhileExiled ObjectRef
	// PayToCancel is "… unless they pay {N} before that step" (#6220):
	// the named player may pay the cost any time they have priority
	// while the trigger waits (the pay_to_cancel special action,
	// pay_to_cancel.go), and paying removes it. Nil for every other
	// trigger. Data, carried in the snapshot.
	PayToCancel *PayToCancel
}

// isManaTrigger reports whether this record is a triggered mana
// ability set up for the turn rather than a stack trigger.
func (dt *DelayedTrigger) isManaTrigger() bool { return dt.ManaAdds != "" }

// ScheduleDelayedTriggerForEffect registers a delayed triggered
// ability. Returns the trigger's ID, or uuid.Nil when the request is
// malformed (no Body, or no step or event to fire at) — a malformed
// trigger is dropped rather than queued, so it can never wedge the
// queue.
//
// It PANICS on a Body or Condition key that is not registered: that is
// a programming error in the caller, caught by the first test that
// schedules it, and a key that could never be restored.
//
// Caller must hold g.mu. Deliberately emits no event: the common
// caller is a resolving effect that has already emitted its own
// breadcrumbs, and one caller (Cosmic Intervention) runs inside the
// CR 614 replacement pipeline, where an EmitEvent would re-enter the
// trigger harvester in the middle of replacing an event.
func (g *Game) ScheduleDelayedTriggerForEffect(dt DelayedTrigger) uuid.UUID {
	if dt.Body.key == "" && !dt.isManaTrigger() {
		// A forgotten Body: still compiles, would silently do nothing.
		// Loud in a test binary, logged (never fatal) in production.
		effectKeyFault(fmt.Sprintf("game: delayed trigger %q has no body — dropped", dt.Label))
		return uuid.Nil
	}
	if dt.At == "" && len(dt.On) == 0 && !dt.isManaTrigger() && !(dt.Until && dt.UntilLeaves.ID != uuid.Nil) {
		return uuid.Nil
	}
	if len(dt.Cards) > 0 && bodyHasTargets(dt.Body.key) {
		// The instance's announced targets are its Targets, so a
		// payload of Cards would be overwritten as it goes on the stack.
		effectKeyFault(fmt.Sprintf("game: delayed trigger %q has a targeted body and Cards — dropped", dt.Label))
		return uuid.Nil
	}
	if !dt.Params.Filter.Valid() || !dt.CondParams.Filter.Valid() {
		effectKeyFault(fmt.Sprintf("game: delayed trigger %q names a spell filter outside CR 205.2a's card types — dropped", dt.Label))
		return uuid.Nil
	}
	if dt.OnExtraTurn != 0 && !g.extraTurnPendingLocked(dt.OnExtraTurn) {
		// Bound to a turn that is neither in progress nor queued: it
		// can never fire, so it is never queued.
		return uuid.Nil
	}
	if dt.OnPhaseID != 0 {
		if !g.phaseReachableLocked(dt.OnPhaseID) {
			// The phase is not this turn's to come: it can never begin.
			return uuid.Nil
		}
		dt.OnSeq = g.Turn.Seq
	}
	if dt.ID == uuid.Nil {
		dt.ID = uuid.New()
	}
	dt.CreatedSeq = g.Turn.Seq
	if dt.AfterThisTurn {
		dt.NotBeforeSeq = g.Turn.Seq + 1
		dt.AfterThisTurn = false
	}
	if dt.SourceObject.ID == uuid.Nil {
		dt.SourceObject = g.delayedSourceObjectLocked(dt.SourceCardID)
	}
	// CR 701.28e: "for a delayed trigger, the reference point is when
	// the delayed trigger was created" — now.
	dt.SourceTurnOvers = g.TurnOversForEffect(dt.SourceCardID)
	// #663: "this turn" is the printed duration of most
	// event-conditioned delayed triggers, and CR 514.2 ends it at
	// cleanup whether or not it fired. A caller that means something
	// longer hands over its own Duration — IndefiniteDuration() for
	// one with no end at all (Animate Dead, ADR 0154 decision 6).
	if (len(dt.On) > 0 || dt.isManaTrigger()) && dt.Duration == nil {
		d := g.UntilEndOfTurnDuration()
		dt.Duration = &d
	}
	queued := dt
	if len(dt.Cards) > 0 {
		queued.Cards = append([]uuid.UUID(nil), dt.Cards...)
	}
	// CR 603.7c: the listed cards are the objects they are now.
	if len(dt.Params.Objects) == 0 {
		queued.Params.Objects = g.pinDelayedCardsLocked(&dt)
	}
	g.DelayedTriggers = append(g.DelayedTriggers, &queued)
	return queued.ID
}

// ScheduleOrJoinDelayedTriggerForEffect schedules dt, or — when a delayed
// trigger from the same source, with the same body, step, label and
// cards, is still waiting to fire — adds dt.Params.Amount to that one
// instead and returns its ID.
//
// It is how an amount counted over time reaches ONE delayed trigger: "At
// the beginning of the next end step, put a +0/+1 counter on that creature
// for each 1 damage prevented this way" (Sacred Boon, Scars of the
// Veteran) is one delayed triggered ability, and a shield that prevents
// damage twice before the end step adds to it rather than scheduling a
// second (ADR 0108 PR 8).
//
// Caller must hold g.mu (write).
func (g *Game) ScheduleOrJoinDelayedTriggerForEffect(dt DelayedTrigger) uuid.UUID {
	for _, d := range g.DelayedTriggers {
		if d == nil || d.SourceCardID != dt.SourceCardID || d.Body != dt.Body || d.At != dt.At ||
			d.Label != dt.Label || len(d.On) != 0 || !slices.Equal(d.Cards, dt.Cards) {
			continue
		}
		d.Params.Amount += dt.Params.Amount
		return d.ID
	}
	return g.ScheduleDelayedTriggerForEffect(dt)
}

// delayedSourceObjectLocked is the object a delayed trigger scheduled
// now has as its source (CR 603.7d): the resolving ability's own
// SourceObject when that ability is the one scheduling it from the
// same card, and the object the card is right now otherwise.
//
// Caller must hold g.mu.
func (g *Game) delayedSourceObjectLocked(cardID uuid.UUID) ObjectRef {
	if r := g.resolving; r != nil && r.item != nil && r.item.SourceCardID == cardID &&
		r.item.SourceObject.ID == cardID {
		// #1432: the stamp, or the permanent this resolution has just
		// put onto the battlefield (unearth) — see
		// followedSourceObjectLocked.
		return g.followedSourceObjectLocked(r.item)
	}
	return g.sourceObjectRefLocked(cardID)
}

// fireDelayedTriggersLocked drains every queued trigger whose `At`
// matches `step` onto PendingTriggers, in scheduling order, and
// removes them from the queue.
//
// Called from runStepEntryHooksLocked on entry to each step, which
// is what gives "the NEXT end step" its meaning for free — a trigger
// scheduled during the current end step is queued after this hook has
// already run for that step, so it waits for the following one.
//
// The queue is rewritten BEFORE any item is enqueued: enqueuing emits
// EventTrigger, which runs the listener chain (including the trigger
// harvester), and a listener that looked at a queue still holding
// already-fired entries would see them twice.
//
// Caller must hold g.mu.
func (g *Game) fireDelayedTriggersLocked(step Step) {
	if len(g.DelayedTriggers) == 0 || step == "" {
		return
	}
	var keep, fire []*DelayedTrigger
	dropped := false
	for _, dt := range g.DelayedTriggers {
		if dt == nil {
			continue
		}
		if dt.TurnOf != uuid.Nil && !g.playerStillInLocked(dt.TurnOf) {
			// Their turn will never come (CR 800.4a), and what the
			// trigger would act on left with them.
			dropped = true
			continue
		}
		if dt.WhileExiled.ID != uuid.Nil && !g.objectInExileLocked(dt.WhileExiled) {
			// #6221, CR 603.4 / 400.7: "if that card is exiled" can
			// never be true again.
			dropped = true
			continue
		}
		if dt.forAsLongAsEndedLocked(g) {
			// S82 #5458, CR 611.2b: its "for as long as" is over, so
			// it is owed nothing more, whatever step this is.
			dropped = true
			continue
		}
		// CR 805.4 (ADR 0248 §7): under shared team turns the team's
		// turn is each of its players' turn, so "your next upkeep" of the
		// active seat's teammate is this one (turnIsPlayersLocked).
		if dt.At == step && g.Turn.Seq >= dt.NotBeforeSeq && (!dt.ControllerTurnOnly || g.turnIsPlayersLocked(dt.Controller)) &&
			(dt.TurnOf == uuid.Nil || g.turnIsPlayersLocked(dt.TurnOf)) &&
			(dt.OnExtraTurn == 0 || dt.OnExtraTurn == g.Turn.ExtraRef) &&
			(dt.OnPhaseID == 0 || (dt.OnSeq == g.Turn.Seq && dt.OnPhaseID == g.Turn.PhaseID)) {
			fire = append(fire, dt)
			if dt.repeatsAtStep() {
				// CR 603.7b: a delayed trigger with a stated duration
				// ("at the beginning of each combat THIS TURN", Full
				// Throttle) triggers every time its step begins in
				// that duration. The duration sweep removes it.
				keep = append(keep, dt)
			}
			continue
		}
		keep = append(keep, dt)
	}
	if len(fire) == 0 && !dropped {
		return
	}
	g.DelayedTriggers = keep
	for _, dt := range fire {
		g.queueHarvestedTriggerLocked(dt.stackItem())
	}
}

// forAsLongAsEndedLocked reports whether the trigger's stated duration
// is a CR 611.2 "for as long as" (Duration.Kind ForAsLongAs) that is
// over: "for as long as this creature remains tapped, ... at the
// beginning of each of your draw steps, put a -1/-1 counter on that
// creature" (Giant Oyster, S82 #5458). Only that kind is read here, so
// the "this turn" and "until your next turn" triggers keep their own
// boundaries (the cleanup and turn-begin sweeps).
//
// Caller must hold g.mu.
func (dt *DelayedTrigger) forAsLongAsEndedLocked(g *Game) bool {
	return dt.Duration != nil && dt.Duration.Kind == ForAsLongAs && g.durationExpiredLocked(*dt.Duration, false)
}

// sweepEndedForAsLongAsDelayedTriggersLocked drops every delayed trigger
// whose "for as long as" duration is over (forAsLongAsEndedLocked). It
// runs at the end of every layer recompute, beside sweepUntapHoldsLocked,
// so an end stays an end (CR 611.2b): a source that untaps and is tapped
// again does not revive the trigger. A fresh slice, for the reason
// clearExpiredDelayedTriggersLocked gives.
//
// Caller must hold g.mu in write mode.
func (g *Game) sweepEndedForAsLongAsDelayedTriggersLocked() {
	ended := false
	for _, dt := range g.DelayedTriggers {
		if dt != nil && dt.forAsLongAsEndedLocked(g) {
			ended = true
			break
		}
	}
	if !ended {
		return
	}
	g.clearDelayedTriggersWhereLocked(false, func(d Duration) bool {
		return d.Kind == ForAsLongAs && g.durationExpiredLocked(d, false)
	})
}

// repeatsAtStep reports whether a step-conditioned trigger stays
// queued after it fires: it has a stated duration (CR 603.7b, "…
// each combat this turn"). An event-conditioned trigger fires once
// (#663's rule) unless it says Repeats.
func (dt *DelayedTrigger) repeatsAtStep() bool {
	return len(dt.On) == 0 && dt.Duration != nil
}

// stackItem builds the StackItem this delayed trigger puts on the
// stack when it fires. The payload rides as TargetCard refs so the
// Effect reads it off the item (clone-safe) rather than out of a
// captured variable.
func (dt *DelayedTrigger) stackItem() *StackItem {
	item := &StackItem{
		ID:           uuid.New(),
		Kind:         StackItemTriggered,
		Controller:   dt.Controller,
		Owner:        dt.Controller,
		SourceCardID: dt.SourceCardID,
		SourceObject: dt.SourceObject,
		Label:        dt.Label,
		Effect:       bodyEffect(dt.Body.key, dt.Params),
		Body:         dt.Body.key,
		Params:       cloneEffectParams(dt.Params),
		// ADR 0152 §3: the count from the trigger's creation.
		SourceTurnOvers: dt.SourceTurnOvers,
	}
	for _, cardID := range dt.Cards {
		if cardID == uuid.Nil {
			continue
		}
		item.Targets = append(item.Targets, TargetRef{Kind: TargetCard, ID: cardID})
	}
	// #10158, CR 603.7c: these are the trigger's objects, not targets.
	item.TargetsAreObjects = len(item.Targets) > 0 && !bodyHasTargets(item.Body)
	return item
}

// cloneDelayedTrigger deep-copies one queued trigger. Cards and the
// params' filter are reallocated; everything else is a value. Returns
// nil for nil input.
func cloneDelayedTrigger(dt *DelayedTrigger) *DelayedTrigger {
	if dt == nil {
		return nil
	}
	out := &DelayedTrigger{
		ID:                 dt.ID,
		Controller:         dt.Controller,
		SourceCardID:       dt.SourceCardID,
		SourceObject:       dt.SourceObject,
		SourceTurnOvers:    dt.SourceTurnOvers,
		Label:              dt.Label,
		At:                 dt.At,
		ControllerTurnOnly: dt.ControllerTurnOnly,
		OnExtraTurn:        dt.OnExtraTurn,
		OnPhaseID:          dt.OnPhaseID,
		OnSeq:              dt.OnSeq,
		TurnOf:             dt.TurnOf,
		NotBeforeSeq:       dt.NotBeforeSeq,
		CreatedSeq:         dt.CreatedSeq,
		Body:               dt.Body,
		Params:             cloneEffectParams(dt.Params),
		Condition:          dt.Condition,
		CondParams:         cloneEffectParams(dt.CondParams),
		OptionalQuestion:   dt.OptionalQuestion,
		Until:              dt.Until,
		UntilLeaves:        dt.UntilLeaves,
		Due:                dt.Due,
		UntilThen:          dt.UntilThen,
		UntilThenLabel:     dt.UntilThenLabel,
		Repeats:            dt.Repeats,
		OncePerBatch:       dt.OncePerBatch,
		ManaTapSubtype:     dt.ManaTapSubtype,
		ManaAdds:           dt.ManaAdds,

		ManaTapControllerOnly: dt.ManaTapControllerOnly,
		CopiesSpell:           cloneEpicSpell(dt.CopiesSpell),
		WhileExiled:           dt.WhileExiled,
		PayToCancel:           clonePayToCancel(dt.PayToCancel),
	}
	if dt.Duration != nil {
		d := *dt.Duration
		out.Duration = &d
	}
	if len(dt.On) > 0 {
		out.On = append([]EventKind(nil), dt.On...)
	}
	if len(dt.Cards) > 0 {
		out.Cards = append([]uuid.UUID(nil), dt.Cards...)
	}
	return out
}

// activePlayerIDLocked is the ID of the seat whose turn it is, or
// uuid.Nil before the game has an active seat. Caller must hold g.mu.
// playerStillInLocked reports whether id is a seated player who has not
// left the game. Caller must hold g.mu.
func (g *Game) playerStillInLocked(id uuid.UUID) bool {
	for _, p := range g.Seats {
		if p != nil && p.ID == id {
			return !p.Eliminated
		}
	}
	return false
}

// turnIsPlayersLocked reports whether this turn is `player`'s: they are
// the active seat's player or, under shared team turns, one of its
// teammates (CR 805.4, IsActiveTeamPlayerLocked). Caller must hold g.mu.
func (g *Game) turnIsPlayersLocked(player uuid.UUID) bool {
	return g.activePlayerIDLocked() == player || g.IsActiveTeamPlayerLocked(player)
}

func (g *Game) activePlayerIDLocked() uuid.UUID {
	if g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) || g.Seats[g.Turn.ActiveSeat] == nil {
		return uuid.Nil
	}
	return g.Seats[g.Turn.ActiveSeat].ID
}

// --- #663: the event condition ---------------------------------------
//
// "When you next cast an instant or sorcery spell this turn, copy that
// spell" is a delayed triggered ability whose condition is an EVENT
// rather than a step. ADR 0026 §1-2 decided against that and the
// 2026-09-18 amendment reverses it for this one case; the amendment
// carries the reasoning, and what follows is the whole implementation:
// one hook, one match, one dispatch.
//
// Everything else about a delayed trigger is unchanged. It is the same
// queue, the same clone, the same snapshot, the same "fires once and
// ceases to exist". What is new is where "once" is decided — the first
// matching event instead of the first matching step entry.

// fireEventDelayedTriggersLocked is the hook, called once per event
// from triggerHarvester.OnEvent after the zone walks. Every trigger
// whose event condition this event meets fires and is removed; a turn
// holding two Doublecasts fires both on the same cast, which is two
// copies and is what the cards print.
//
// The queue is rewritten BEFORE the first dispatch, for the reason
// fireDelayedTriggersLocked gives: dispatching emits EventTrigger,
// which re-enters the listener chain, and a listener reading a queue
// that still held already-fired entries would see them twice.
//
// #1735: a match that a trigger suppressor stops did not trigger (CR
// 603.2), so the "next time" the trigger is waiting for has not come
// yet. It stays queued. Hushbringer and an earthbent land that dies is
// the case on develop: the land does not come back, and the trigger
// waits for an event that can no longer happen, until the duration it
// is pinned to drops it.
//
// Caller must hold g.mu in write mode.
func (g *Game) fireEventDelayedTriggersLocked(pass *harvestPass) {
	if len(g.DelayedTriggers) == 0 {
		return
	}
	ev := pass.ev
	var keep []*DelayedTrigger
	var fire []delayedFiring
	for _, dt := range g.DelayedTriggers {
		if dt == nil {
			continue
		}
		if dt.Until {
			// CR 610.3 (#1729): an "until" return is not a triggered
			// ability, so the harvester never fires one. Its own
			// listener marks it due (until_return.go).
			keep = append(keep, dt)
			continue
		}
		objects, matched := dt.matchEventLocked(ev, g)
		if matched && !g.delayedTriggerSuppressedLocked(pass, dt) {
			if !dt.Repeats && len(objects) > 1 {
				// CR 603.7b: a trigger with no stated duration triggers
				// once. Every each-condition a one-shot trigger names
				// concerns one object (Delif's Cone, Delif's Cube), so
				// this is never a choice in practice; the first object
				// in the condition's order is the one.
				objects = objects[:1]
			}
			// CR 603.2c: a "whenever you attack" fires once for the
			// whole declaration, and a "whenever a creature is dealt
			// damage" once for each creature the damage reached.
			// Test-and-set, so it sits last: a match the trigger did not
			// take must not use the batch up.
			if dt.OncePerBatch {
				if objects == nil {
					if !g.oncePerBatchAllowsLocked(ev.Batch, dt.ID, "delayed-once-per-batch") {
						keep = append(keep, dt)
						continue
					}
				} else if objects = g.objectsNotYetFiredInBatchLocked(dt, ev, objects); len(objects) == 0 {
					keep = append(keep, dt)
					continue
				}
			}
			fire = append(fire, delayedFiring{dt: dt, objects: objects})
			if dt.Repeats {
				// CR 603.7b: a stated duration ("this turn") keeps it
				// queued; the duration sweep removes it.
				keep = append(keep, dt)
			}
			continue
		}
		keep = append(keep, dt)
	}
	if len(fire) == 0 {
		return
	}
	g.DelayedTriggers = keep
	for _, f := range fire {
		if f.objects == nil {
			g.dispatchEventDelayedTriggerLocked(pass, f.dt, uuid.Nil)
			continue
		}
		// An each-condition (ADR 0187 amendment 2026-10-16): one
		// instance for each object the event concerns (CR 603.2c), in
		// the condition's order, each carrying its object as "it".
		for _, obj := range f.objects {
			g.dispatchEventDelayedTriggerLocked(pass, f.dt, obj)
		}
	}
}

// objectsNotYetFiredInBatchLocked is OncePerBatch for an each-condition
// (#3997): the trigger fires once for each OBJECT in each event batch,
// rather than once for the whole batch. It keeps the objects the trigger
// has not fired for yet in ev's batch and records them as fired.
//
// "Until end of turn, whenever a creature is dealt damage, destroy it"
// (Shriveling Rot) is one occurrence for each creature dealt damage at
// the same time (CR 603.2c, 120.4b, 510.2), and the engine emits one
// EventDealDamage per source. A creature two blockers hit triggers it
// once, not twice. A damage event's own instance is part of the key
// (ADR 0108 amendment 2026-10-13, batch_total.go): two damage
// instructions of one resolution (a Fiery Confluence that chose the same
// mode twice) are two events, so they are two occurrences. Every other
// event has the zero instance and keys on the object alone.
//
// The record is the oncePerBatchFired map the permanents' OncePerBatch
// guard uses, with the object as the key's second dimension, as
// TriggeredAbility.BatchKey adds one.
//
// Caller must hold g.mu in write mode.
func (g *Game) objectsNotYetFiredInBatchLocked(dt *DelayedTrigger, ev Event, objects []uuid.UUID) []uuid.UUID {
	instance := strconv.FormatUint(uint64(ev.DamageInstance), 10)
	var out []uuid.UUID
	for _, obj := range objects {
		if g.oncePerBatchAllowsLocked(ev.Batch, dt.ID, "delayed-once-per-batch|"+obj.String()+"|"+instance) {
			out = append(out, obj)
		}
	}
	return out
}

// delayedFiring is one delayed trigger an event fired, and the objects
// an each-condition fired it for (nil for an ordinary condition).
type delayedFiring struct {
	dt      *DelayedTrigger
	objects []uuid.UUID
}

// matchEventLocked is matchesEventLocked that also answers an
// each-condition's objects (DelayedEachCondition): matched is true when
// the event is the trigger's, and objects lists what it triggered for,
// nil for an ordinary condition.
//
// Caller must hold g.mu.
func (dt *DelayedTrigger) matchEventLocked(ev Event, g *Game) (objects []uuid.UUID, matched bool) {
	if dt.Condition.key != "" {
		if each, ok := lookupEachCondition(dt.Condition.key); ok {
			if dt.isManaTrigger() || len(dt.On) == 0 || !triggerWatches(dt.On, ev.Kind) {
				return nil, false
			}
			objects = each(ev, dt, g, dt.CondParams)
			return objects, len(objects) > 0
		}
	}
	return nil, dt.matchesEventLocked(ev, g)
}

// matchesEventLocked is the event condition: a watched kind, then the
// card's own predicate. A trigger with no On never matches, which is
// what keeps every step-conditioned trigger in the queue untouched.
//
// Caller must hold g.mu.
func (dt *DelayedTrigger) matchesEventLocked(ev Event, g *Game) bool {
	if dt.isManaTrigger() || len(dt.On) == 0 || !triggerWatches(dt.On, ev.Kind) {
		return false
	}
	if dt.Condition.key == "" {
		return true
	}
	fn, ok := lookupCondition(dt.Condition.key)
	return ok && fn(ev, dt, g, dt.CondParams)
}

// dispatchEventDelayedTriggerLocked hands a fired trigger to the
// HARVESTER's dispatch — the same dispatchTriggerLocked that
// harvestFromZone calls and that QueueReflexiveTriggerForEffect has
// called since ADR 0026's 2026-09-17 amendment.
//
// That reuse is the design, not a convenience: it is what makes the CR
// 603.5 "you may", the CR 603.3d target drop, the CR 608.2b re-check
// and the APNAP drain behave identically for a "when you next cast"
// and for an ETB, with one implementation of each rather than two.
//
// The triggering event's object rides as StackItem.Payload — "copy
// THAT spell" names the spell the event named, and the Effect reads it
// off the item rather than closing over it, which is what keeps the
// closure clone-safe (ADR 0026 §4).
//
// Caller must hold g.mu in write mode.
func (g *Game) dispatchEventDelayedTriggerLocked(pass *harvestPass, dt *DelayedTrigger, object uuid.UUID) {
	ev := pass.ev
	source, lki := g.triggerSourceLocked(dt.SourceCardID, dt.Controller)
	label, body, params := dt.Label, dt.Body.key, cloneEffectParams(dt.Params)
	cards := append([]uuid.UUID(nil), dt.Cards...)
	sourceObject := dt.SourceObject
	sourceTurnOvers := dt.SourceTurnOvers
	var optional *TriggerOptionalPrompt
	if dt.OptionalQuestion != "" {
		optional = &TriggerOptionalPrompt{Question: dt.OptionalQuestion}
	}
	// The instance's "it": the object an each-condition fired it for, or
	// the event's own object.
	var payload []TargetRef
	switch {
	case object != uuid.Nil:
		// #3997: with the object's CR 400.7 epoch, so "destroy it" and
		// "its toughness" read the object the event was about and not a
		// new one its card has become since (CR 603.7c, 608.2h). A card
		// that is not on the battlefield and has not left it this turn
		// records epoch zero, and its readers go by the ID.
		ref := TargetRef{Kind: TargetCard, ID: object}
		if o, ok := g.PermanentRefForEffect(object); ok {
			ref.Epoch = o.Epoch
		}
		payload = []TargetRef{ref}
	case ev.CardID != uuid.Nil:
		payload = []TargetRef{{Kind: TargetCard, ID: ev.CardID}}
	}
	ability := TriggeredAbility{
		// Watches / AppliesTo stay empty for the same reason a
		// reflexive trigger leaves them empty: the dispatch is handed
		// the match rather than asked to find one.
		Key:            label,
		OptionalPrompt: optional,
		// ADR 0187 amendment 2026-10-16: a body registered with a target
		// clause (TargetedDelayedBody) announces it as the instance goes
		// on the stack (CR 603.3d), exactly as a reflexive trigger's
		// does, and is removed when nothing can be chosen.
		Targets: stampReflexivePayload(reflexiveTargetSpecFor(body, source.InstanceID, params), payload),
		Build: func(ev Event, source *Card, _ Characteristic, _ *Game) *StackItem {
			item := NewTriggeredItem(source, label)
			item.Effect = bodyEffect(body, params)
			// The item is data too: a restore re-derives Effect from
			// Body (ADR 0041 P2).
			item.Body, item.Params = body, params
			item.SourceObject = sourceObject
			item.SourceTurnOvers = sourceTurnOvers
			for _, cardID := range cards {
				if cardID != uuid.Nil {
					item.Targets = append(item.Targets, TargetRef{Kind: TargetCard, ID: cardID})
				}
			}
			// #10158, CR 603.7c: Cards are objects, not targets.
			item.TargetsAreObjects = len(item.Targets) > 0 && !bodyHasTargets(body)
			item.Payload = append(item.Payload, payload...)
			// The event itself, so "that much life" / "that many cards" reads
			// ctx.Trigger().Event.Amount like any harvested trigger does
			// (Vizkopa Guildmage). Without Watches the harvester's own stamp
			// skips this item. Object stays nil: a delayed trigger names its
			// object through the payload.
			item.Trigger = &TriggerContext{Event: ev}
			return item
		},
	}
	// No trigger doubler is asked: "an effect that states a triggered
	// ability of an object triggers additional times refers only to
	// triggered abilities that object has, not to any delayed or reflexive
	// triggered abilities" (CR 603.2d).
	g.dispatchTriggerInstanceLocked(ev, source, lki, ability, doublerRef{})
}

// clearExpiredDelayedTriggersLocked drops every delayed trigger whose
// duration has run out, fired or not (CR 514.2). Called from
// sweepTurnEndLocked beside the scoped-static and turn-scoped
// replacement sweeps — the same "this turn is over" pass — and, with
// endOfTurn false, from the turn-began hook beside the scoped statics'
// "until your next turn" sweep (ADR 0139, #2796). Either way it
// asks the same question they do: durationExpiredLocked is the ONE
// place in the engine that decides when a duration is over, and a
// second answer here would be a second rule.
//
// A trigger with no Duration is untouched: that is every
// step-conditioned trigger, and "at the beginning of the next end
// step" has to outlive the turn it was scheduled in.
//
// Allocates a fresh slice rather than compacting in place, because the
// backing array is shared with every undo snapshot Clone has taken —
// the same trap sweepScopedStaticsLocked documents. The sweep is
// idempotent; the cleanup hook runs it again after a discard pause
// drains.
//
// Caller must hold g.mu.
func (g *Game) clearExpiredDelayedTriggersLocked(endOfTurn bool) {
	g.clearDelayedTriggersWhereLocked(endOfTurn, func(d Duration) bool { return g.durationExpiredLocked(d, endOfTurn) })
}

// clearEndOfCombatDelayedTriggersLocked drops every delayed trigger whose
// stated duration was the combat that just ended (#4154, Melee; CR
// 603.7b, 511.3). The step seam calls it as the cursor leaves a combat
// phase; a turn that ends mid-combat sweeps it with the rest.
//
// Caller must hold g.mu.
func (g *Game) clearEndOfCombatDelayedTriggersLocked() {
	g.clearDelayedTriggersWhereLocked(false, func(d Duration) bool {
		return d.Kind == UntilEndOfCombat && g.durationExpiredLocked(d, false)
	})
}

// clearDelayedTriggersWhereLocked is the two sweeps' one body: it drops
// every delayed trigger with a Duration that expired says is over.
//
// Caller must hold g.mu.
func (g *Game) clearDelayedTriggersWhereLocked(atCleanup bool, expired func(Duration) bool) {
	if len(g.DelayedTriggers) == 0 {
		return
	}
	kept := make([]*DelayedTrigger, 0, len(g.DelayedTriggers))
	for _, dt := range g.DelayedTriggers {
		if dt != nil && dt.Duration != nil && expired(*dt.Duration) && !(atCleanup && dt.ThroughCleanup) {
			continue
		}
		kept = append(kept, dt)
	}
	if len(kept) == len(g.DelayedTriggers) {
		return
	}
	if len(kept) == 0 {
		kept = nil
	}
	g.DelayedTriggers = kept
}

// sweepUnreachableBoundTriggersLocked drops every delayed trigger bound
// to an extra turn (OnExtraTurn) that is neither the turn now beginning
// nor still queued. Such a trigger's turn has ended without reaching its
// step, or was dropped because its player left (CR 800.4k), and it can
// never fire. It also drops one bound to a phase (OnPhaseID) of an
// earlier turn: phase ids restart every turn, so a combat that never
// began (the turn was ended, CR 724.1) can never be reached and its
// id must not be mistaken for the new turn's. Called by the rotation
// seam once the new turn is stamped.
//
// A fresh slice, for the reason clearExpiredDelayedTriggersLocked gives.
//
// Caller must hold g.mu.
func (g *Game) sweepUnreachableBoundTriggersLocked() {
	// ADR 0188 Decision 3a: a skipped step bound to a turn that can no
	// longer happen goes with it (CR 614.10a).
	g.sweepSkippedStepsLocked()
	// ADR 0188 Decision 13 (#5277): a rules effect bound to a combat
	// phase of a turn that is over never began, and goes too.
	g.sweepUnreachablePhaseEffectsLocked()
	if len(g.DelayedTriggers) == 0 {
		return
	}
	kept := make([]*DelayedTrigger, 0, len(g.DelayedTriggers))
	for _, dt := range g.DelayedTriggers {
		if dt != nil && dt.OnExtraTurn != 0 && !g.extraTurnPendingLocked(dt.OnExtraTurn) {
			continue
		}
		if dt != nil && dt.OnPhaseID != 0 && dt.OnSeq != g.Turn.Seq {
			continue
		}
		kept = append(kept, dt)
	}
	if len(kept) == len(g.DelayedTriggers) {
		return
	}
	if len(kept) == 0 {
		kept = nil
	}
	g.DelayedTriggers = kept
}

// cloneEffectParams copies the slices and the pointer EffectParams holds.
func cloneEffectParams(p EffectParams) EffectParams {
	p.Filter.Types = copyStrings(p.Filter.Types)
	if len(p.Objects) > 0 {
		p.Objects = append([]ObjectRef(nil), p.Objects...)
	}
	if p.Ability != nil {
		a := *p.Ability
		p.Ability = &a
	}
	return p
}
