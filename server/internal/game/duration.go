package game

import (
	"fmt"
	"reflect"

	"github.com/google/uuid"
)

// duration.go is the CR 611.2 duration model (ADR 0063, #755).
//
// A continuous effect created by a resolved spell or ability lasts for
// a stated duration, and before S38 the engine knew exactly one of
// them: "until end of turn". `ScopedStatic.ExpiresAfterTurn` was an
// int stamped with the round number and swept at the first cleanup
// step, which is right for Giant Growth and cannot express Agent of
// Treachery ("gain control of target permanent", no duration at all),
// Sower of Temptation ("for as long as this creature remains on the
// battlefield") or Mass Diminish ("until your next turn").
//
// S42 / #945 added the fifth kind and a second client: a granted
// cast permission (ADR 0066) carries a `Duration` too, swept through
// the same `durationExpiredLocked`, so the engine has ONE duration
// vocabulary rather than the permission's own three fields.
//
// `Duration` is the replacement, and it is DATA — no closures, no
// pointers into game state. That matters three times over:
//
//   - `Clone` copies a `ScopedEffect` by value, so a duration that
//     captured a `*Card` would alias across an undo snapshot.
//   - The snapshot census already refuses a restore point for a game
//     holding a scoped static, because the ability is two closures
//     (snapshot.go). The duration is the half of that record a future
//     persistence pass (#515) can write to disk verbatim.
//   - One `switch` in `durationExpiredLocked` decides when every
//     continuous effect in the game ends. A predicate closure would
//     scatter that rule across the catalog and let the copies drift.
//
// ONE EXPIRY FUNCTION, THREE MOMENTS. `durationExpiredLocked` is the
// only code that answers "is this effect over". It is reached from
// `sweepScopedStaticsLocked`, which runs at the cleanup step
// (CR 514.2), when a turn begins (the "until your next turn"
// boundary), and at the top of every layer recompute (where a
// "for as long as" condition can have gone false). Adding a duration
// kind is a new case in that switch and nothing else.

// DurationKind names the five shapes CR 611.2 gives a continuous
// effect — or, since #945, a granted cast permission — created by a
// resolved spell or ability.
type DurationKind int

const (
	// UntilEndOfTurn ends during the cleanup step of the turn the
	// effect was created in (CR 514.2) — including an effect created
	// during that turn's END step, which is not the end of the turn.
	// The zero value, so an unstamped duration behaves exactly as
	// the pre-S38 registry did.
	UntilEndOfTurn DurationKind = iota

	// UntilYourNextTurn ends as the named player's next turn begins
	// (CR 500.1: a turn begins with its untap step; CR 502.3 puts
	// the untapping inside that step, so the turn has begun before
	// anything untaps). Mass Diminish, Teferi's Protection.
	UntilYourNextTurn

	// ForAsLongAs ends when its Condition stops being true
	// (CR 611.2b). Sower of Temptation's "for as long as this
	// creature remains on the battlefield".
	ForAsLongAs

	// Indefinite never ends on its own: CR 611.2a, an effect with no
	// stated duration lasts until the game ends. Agent of Treachery.
	// It can still be dropped by the pin (see Duration.Pinned).
	Indefinite

	// WhileInZone is "for as long as this card remains in the zone it
	// is in" — airbend's "WHILE IT'S EXILED, its owner may cast it
	// for {2}", warp's "for as long as it remains exiled", and every
	// permission derived from a permanent on the battlefield.
	//
	// The fifth kind, added by #945 when granted cast permissions
	// (ADR 0066) moved onto this model. It is a real CR 611.2b
	// duration and not a synonym for Indefinite: the effect DOES
	// state when it ends, the statement is just about a zone rather
	// than about a turn.
	//
	// Nothing in the switch below ends it, and that is the whole
	// point. What ends it is CR 400.7 — the permission names
	// {instance, epoch}, so the moment the card leaves the zone it is
	// a new object and the grant no longer names it
	// (anyNamedObjectStillThereLocked sweeps the husk). A duration
	// that has to be re-checked against a zone every query would be a
	// second copy of that rule, and the two would drift.
	//
	// A ScopedEffect must not carry it: a continuous effect is about
	// objects on the battlefield and has no zone-bound husk to be
	// swept by. `durationExpiredLocked` therefore treats it exactly as
	// Indefinite, which is the safe half of that mistake — the layer
	// pass keeps such an effect rather than dropping it silently.
	WhileInZone

	// UntilYourNextEndStep ends as the named player's NEXT end step
	// begins (#2373): "exile the top card, until your next end step you
	// may play it" — Ob Nixilis, Captive Kingpin, Haste Magic, Wiccan.
	//
	// The sixth kind, appended after WhileInZone so every persisted
	// int keeps its meaning. A restore point written before it never
	// carries it; one written after it is refused by an older binary
	// through Known, never restored as a window that does not end.
	//
	// Which end step is "next" is stamped at creation
	// (UntilYourNextEndStepDuration): this turn's when it is the
	// player's own turn and their end step has not begun, otherwise
	// the end step of their next turn. The boundary is the BEGINNING
	// of that step, so a card exiled for it cannot be played in the
	// end step itself (CR 611.2b: the effect ends as the step begins).
	//
	// Made once an end step of the player's own turn has begun, the next
	// one can still be this turn's: an additional end step (CR 500.9,
	// Y'shtola Rhul). endStepsLeftStamp records what that takes.
	UntilYourNextEndStep

	// UntilEndOfCombat is "this combat" and "until end of combat"
	// (ADR 0108 amendment 2026-10-07, #2027): the effect lasts until the
	// combat PHASE it was made in ends. CR 511.3 and 724.2d both say
	// "effects that last 'until end of combat' expire", at the moment
	// the end of combat step ends or an effect ends the phase early.
	//
	// The seventh kind, appended after UntilYourNextEndStep so every
	// persisted int keeps its meaning. A binary from before it refuses
	// a file carrying it through Known; it never restores a window that
	// does not end.
	//
	// Which combat is "this combat" is the phase INSTANCE, not the turn:
	// an additional combat phase (Aurelia, Karlach) is a second combat
	// in the same turn, and a "this combat" effect from the first has
	// ended by the time the second begins. The stamp is the turn's
	// identity (Turn.Seq) plus the phase instance (Turn.PhaseID), read
	// by UntilEndOfCombatDuration and compared with the cursor by
	// durationExpiredLocked. It is a pure read of the cursor, so there
	// is no flag to forget to clear.
	UntilEndOfCombat

	// UntilSourceExilesAnother is "you may play that card until you
	// exile another card with this artifact" (ADR 0066 amendment
	// 2026-10-08, #2539): Unstable Amulet, Furious Rise, Superior Foes
	// of Spider-Man. The window ends on an EVENT, not a turn boundary
	// (CR 611.2a): the holder's next exile made by the same linked
	// ability of the same source OBJECT (CR 607.2a, CR 607.1c).
	//
	// The eighth kind, appended after UntilEndOfCombat so every
	// persisted int keeps its meaning. A binary from before it refuses
	// a file carrying it through Known, so a rollback never restores the
	// window as one that does not end.
	//
	// The duration names its holder (Player) and the source object
	// (Source plus SourceEpoch, the shape of StackItem.SourceObject).
	// ExileTopUntilAnotherForEffect, the one helper that exiles "with
	// this", sets Ended on every earlier window it closes, and
	// durationExpiredLocked reads only that flag. Nothing else ends it:
	// a source that leaves the battlefield leaves the newest card
	// playable for as long as it stays exiled (the Unstable Amulet and
	// Furious Rise rulings), and the card leaving exile ends the
	// permission by object identity (ADR 0066 decision 2).
	UntilSourceExilesAnother

	// UntilCardCast is "until this card is cast from exile" (#3520, ADR
	// 0063's 2026-10-14 amendment): Emrakul, the Exigent Doom's "Target
	// land gains '{T}: Add {C}{C}' until this card is cast from exile".
	// The window ends on an EVENT, the cast of the one exile OBJECT it
	// names (CR 611.2b), and on nothing else: a card that leaves exile
	// without being cast leaves the effect running (ruling 2026-08-21),
	// and a new object of the same card never matches (CR 400.7).
	//
	// The ninth kind, appended after UntilSourceExilesAnother so every
	// persisted int keeps its meaning; a binary from before it refuses a
	// file carrying it through Known.
	//
	// The duration names the object (Source plus SourceEpoch, the shape
	// UntilSourceExilesAnother uses). CastSpell, as a card in exile goes
	// to the stack, calls endCardCastDurationsLocked, which sets Ended on
	// every scoped effect whose duration names that object and sweeps
	// them, so the layer pass drops the grant before anyone can use it
	// again. durationExpiredLocked reads only the flag.
	UntilCardCast

	// UntilEndOfItsControllersNextTurn is "during its controller's next
	// turn", said of one creature (#2567): Gideon, Battle-Forged's "Up to
	// one target creature an opponent controls attacks Gideon during its
	// controller's next turn if able." "Its controller" is read live, so
	// a creature that changes controllers before its chance to attack is
	// bound during its NEW controller's next turn (the card's ruling).
	//
	// The tenth kind, appended after UntilCardCast so every persisted int
	// keeps its meaning; a binary from before it refuses a file carrying
	// it through Known.
	//
	// The duration pins the creature (Pinned, by its entry stamp:
	// PinnedTo), so it ends the moment that object leaves (CR 400.7),
	// and stamps AfterTurn, the Turn.Seq it was made in. The
	// cleanup step (CR 514.2) of a LATER turn whose active player
	// controls the creature then ends it: that turn was its controller's
	// next turn. The turn it was made in never counts, even when the
	// ability resolved during the creature's controller's own turn.
	UntilEndOfItsControllersNextTurn

	// UntilPlaneswalkAway is "until you planeswalk away from <this
	// plane>" (CR 901.11, ADR 0216 §5): the effect lasts until the face-up
	// planar card that made it leaves the face-up set. Source names that
	// card. planeswalkAwayFromLocked sets Ended on every scoped effect
	// whose duration names it, so the window ends on an EVENT (CR 611.2b),
	// and durationExpiredLocked reads only the flag.
	//
	// The eleventh kind, appended after UntilEndOfItsControllersNextTurn
	// so every persisted int keeps its meaning; a binary from before it
	// refuses a file carrying it through Known.
	UntilPlaneswalkAway

	// UntilNextEndStep is "until the next end step" (Niko, Light of Hope):
	// the effect lasts until the next end step of ANY turn begins, which
	// is this turn's when its end step has not begun, and the following
	// turn's otherwise. It ends as that step BEGINS (CR 611.2b), so the
	// delayed trigger that fires at the same moment sees it over.
	//
	// The twelfth kind, appended after UntilPlaneswalkAway so every
	// persisted int keeps its meaning; a binary from before it refuses a
	// file carrying it through Known.
	//
	// The stamp is ExpiresAtTurnsBegun, here the number of end steps that
	// had begun when the effect was made (endStepsBegunLocked). Each end
	// step that begins raises that number, so the effect is over when it
	// has grown: a pure read, like UntilEndOfCombat's, with no flag to set
	// and nothing to forget. A turn that is ended (CR 724.1) skips its end
	// step, which never begins, so the effect carries to the next one that
	// does, as the delayed trigger it is paired with does.
	//
	// That number does not grow for a turn's second end step, so an effect
	// made after the first carries endStepsLeftStamp too.
	UntilNextEndStep

	// UntilYourNextUpkeep is "until your next upkeep" (#5737): Erhnam
	// Djinn's "target non-Wall creature an opponent controls gains
	// forestwalk until your next upkeep", Xenic Poltergeist's animation.
	// It ends as the named player's next UPKEEP STEP begins, which is
	// neither "until your next turn" (that ends as the turn begins, a step
	// earlier, CR 500.1) nor anything a turn count can say: a turn can
	// have more than one upkeep (CR 500.10, Obeka), and one whose upkeep
	// is skipped never begins it, so the effect lasts on to the next
	// upkeep that does.
	//
	// The thirteenth kind, appended after UntilNextEndStep so every
	// persisted int keeps its meaning; a binary from before it refuses a
	// file carrying it through Known.
	//
	// The stamp is ExpiresAfterTurnsBegun, here the player's
	// Player.UpkeepsBegun when the effect was made: the next upkeep they
	// begin raises that count past it, and the effect is over. A pure
	// read, like UntilNextEndStep's, with no flag to set. The step-entry
	// hook for the upkeep counts the step and sweeps the durations BEFORE
	// it announces the step, so the effect is gone by the time the
	// upkeep's "at the beginning of your upkeep" triggers are checked and
	// put on the stack (CR 503.1a), the same order the end step uses
	// for "until your next end step".
	//
	// ExpiresAtTurnsBegun is the CR 800.4m backstop: the player's
	// seat-turn count at which the turn holding that upkeep has begun.
	// A player who has left the game takes no more upkeeps, so the
	// effect lasts until the turn that WOULD have begun, which the
	// rotation still counts for a departed seat (noteTurnBegunLocked),
	// and no longer.
	UntilYourNextUpkeep

	// ThisTurnAndNextTurn is "this turn and next turn" (#5718, Peace
	// Talks): the effect lasts through the turn it was made in and the
	// turn after it, WHOEVER takes that turn, and ends at that next
	// turn's cleanup step (CR 514.2). It is not "until the end of your
	// next turn" (UntilEndOfYourNextTurnDuration), which in a four-seat
	// game is three turns later: the card's ruling (2004-10-04) says it
	// "affects exactly two turns, not a full round of turns", and "could
	// affect the same player twice if they have two turns in a row", so
	// an extra turn taken right after this one (CR 500.7) is the next
	// turn.
	//
	// The fourteenth kind, appended after UntilYourNextUpkeep so every
	// persisted int keeps its meaning; a binary from before it refuses a
	// file carrying it through Known.
	//
	// The stamp is AfterTurn, the Turn.Seq it was made in, which every
	// turn that begins raises by one, extra turns included. The cleanup
	// step of a turn whose Seq is past the stamp ends it, which is the
	// next turn's (the turn it was made in never counts); and the
	// beginning of any turn more than one past the stamp ends it too, the
	// backstop for a next turn that ended early without a cleanup step
	// (CR 800.4m, ADR 0059 Decision 6), the way UntilEndOfTurn has one.
	ThisTurnAndNextTurn

	// UntilEndOfCombatOnYourNextTurn is "until end of combat on your next
	// turn" (#6093, Brazen Cannonade): the effect lasts through the rest of
	// this turn and into the player's next turn, and ends as that turn's
	// first combat phase ends (CR 511.3: effects that last "until end of
	// combat" expire at the end of the combat phase). It is not "until
	// your next turn" (that ends as the turn begins) nor "until the end of
	// your next turn" (that ends at its cleanup step).
	//
	// The fifteenth kind, appended after ThisTurnAndNextTurn so every
	// persisted int keeps its meaning; a binary from before it refuses a
	// file carrying it through Known.
	//
	// The stamp is ExpiresAtTurnsBegun, the player's Player.TurnsBegun
	// that names their next turn (TurnsBegun + 1 as it is made), as for
	// UntilYourNextTurn. In that turn the effect is over once a combat
	// phase has ended: the cursor has left the first combat phase it
	// entered, or the turn has reached a second main phase or its ending
	// phase with no combat behind it (a skipped combat phase never ends,
	// so the end of combat it names never comes and the window closes as
	// the turn moves past where it would have been, the reading CR 506.8e
	// gives a skipped combat). It is read off the turn's phase tally,
	// already carried by the snapshot (BeforeAttackersWindowClosedForEffect
	// reads the same tally). Any later turn of the player's ends it too:
	// the backstop for a next turn that ended early without reaching its
	// combat (CR 800.4m, ADR 0059 Decision 6), and the turn in which a
	// player who left the game would have taken it.
	UntilEndOfCombatOnYourNextTurn

	// UntilACreatureSpellIsCast is "until a player casts a creature
	// spell" (#6229, Soul Sculptor): the effect lasts until ANY player
	// casts a creature spell, and ends on that EVENT (CR 611.2b) — no
	// turn boundary ends it. A copy of a spell is not cast (CR 707.10),
	// and putting a creature onto the battlefield is not casting one.
	//
	// The sixteenth kind, appended after UntilEndOfCombatOnYourNextTurn
	// so every persisted int keeps its meaning; a binary from before it
	// refuses a file carrying it through Known.
	//
	// CastSpell, once a creature spell is on the stack, calls
	// endCreatureSpellCastDurationsLocked, which sets Ended on every
	// scoped effect with this kind and sweeps them, so the effect is gone
	// before the spell's own cast triggers are put on the stack.
	// durationExpiredLocked reads only the flag, as for UntilCardCast.
	UntilACreatureSpellIsCast

	// UntilEndOfYourNextUpkeep is "until the end of your next upkeep"
	// (#6229, Halfdane): the effect lasts through the named player's next
	// UPKEEP STEP and ends as that step ends. Made during that player's
	// upkeep (Halfdane's trigger), it lasts through the rest of this
	// upkeep and the whole of the next one.
	//
	// The seventeenth kind, appended after UntilACreatureSpellIsCast so
	// every persisted int keeps its meaning; a binary from before it
	// refuses a file carrying it through Known.
	//
	// The stamps are UntilYourNextUpkeep's: ExpiresAfterTurnsBegun is the
	// player's Player.UpkeepsBegun when the effect was made, and
	// ExpiresAtTurnsBegun the CR 800.4m backstop. The effect is over once
	// the player has begun an upkeep since and the cursor is no longer in
	// it (or has begun two). A pure read; the step-transition sweep runs
	// it as the upkeep ends. A skipped upkeep never begins and ends
	// nothing.
	UntilEndOfYourNextUpkeep

	// UntilTurnedFaceDown is "until this creature is turned face down"
	// (S82, #5517, Vesuvan Shapeshifter's copy): the effect lasts until
	// the one permanent it is pinned to is turned face down, and ends on
	// that EVENT (CR 611.2b). Nothing else ends it but the pin: the
	// permanent leaving the battlefield (CR 400.7).
	//
	// The eighteenth kind, appended after UntilEndOfYourNextUpkeep so
	// every persisted int keeps its meaning; a binary from before it
	// refuses a file carrying it through Known.
	//
	// The duration must be pinned (Pinned). TurnFaceDownListedForEffect,
	// as it turns a permanent face down, calls
	// endTurnedFaceDownCopiesLocked, which sets Ended on every scoped
	// effect of this kind pinned to it and sweeps them, before the
	// permanent takes its face-down form. durationExpiredLocked reads only
	// the flag, as for UntilCardCast.
	UntilTurnedFaceDown

	// UntilAPlayerPlaneswalks is "until a player planeswalks" (S8-07,
	// CR 901.11: "Continuous effects with durations that last until a
	// player planeswalks end."): the effect lasts until ANY player
	// planeswalks, and ends on that EVENT (CR 611.2b). Unlike
	// UntilPlaneswalkAway it names no plane: a planeswalk that leaves
	// every face-up plane where it is (Norn's Seedcore's) still ends it.
	//
	// The nineteenth kind, appended after UntilTurnedFaceDown so every
	// persisted int keeps its meaning; a binary from before it refuses a
	// file carrying it through Known.
	//
	// turnPlanarCardFaceUpLocked, the one place a player planeswalks to a
	// card, calls endPlayerPlaneswalksDurationsLocked, which sets Ended on
	// every scoped effect and player static of this kind and sweeps them.
	// durationExpiredLocked reads only the flag, as for UntilCardCast.
	UntilAPlayerPlaneswalks

	// UntilEndOfTurnOrRollOfOne is "until end of turn, or until any player
	// rolls a 1, whichever comes first" (#6479 S8-04, Drop Tower): it ends
	// during the cleanup step as UntilEndOfTurn does (CR 514.2), or on the
	// EVENT of any player's die roll whose result is 1 (CR 611.2b), the
	// result after every modifier (CR 706.2). The planar die has no
	// numerical result (CR 706.7) and never ends it.
	//
	// The twentieth kind, appended after UntilAPlayerPlaneswalks so every
	// persisted int keeps its meaning; a binary from before it refuses a
	// file carrying it through Known.
	//
	// The dice door (finishDiceRollAdjustedLocked), as it announces a
	// result of 1, calls endRollOfOneDurationsLocked, which sets Ended on
	// every effect of this kind and sweeps them. durationExpiredLocked
	// reads the flag and the cleanup step.
	UntilEndOfTurnOrRollOfOne

	// durationKindEnd is a sentinel, not a kind: every kind this binary
	// knows is below it. Keep it LAST. DurationKind is persisted as a
	// bare int (a restore point's `duration.Kind`), so a kind a newer
	// build adds is unknown to an older one, and restore refuses it
	// (ErrUnknownEffectKey, ADR 0041 P4) rather than restoring an
	// effect that never ends.
	durationKindEnd
)

// Known reports whether this binary can interpret k.
func (k DurationKind) Known() bool { return k >= 0 && k < durationKindEnd }

// DurationCondition is the re-evaluated half of a ForAsLongAs
// duration. A small closed vocabulary rather than a predicate,
// because a predicate would be a closure in snapshotted state.
type DurationCondition int

const (
	// WhileSourceOnBattlefield — "for as long as ~ remains on the
	// battlefield". The source must still be the SAME object:
	// CR 400.7 makes a permanent that left and returned a new one,
	// so both the instance ID and the battlefield-entry stamp have
	// to match. A Sower of Temptation blinked in response gives the
	// creature back.
	WhileSourceOnBattlefield DurationCondition = iota

	// WhileYouControlSource — "for as long as you control ~". The
	// above, and Duration.Player must still be the source's
	// controller.
	WhileYouControlSource

	// WhileYouControlSourceOnceItLands — "until that player loses
	// control of it" (CR 702.62a, suspend's haste), said of an
	// object that is still a SPELL ON THE STACK when the effect is
	// created.
	//
	// The third condition, added by #990, and the only one with a
	// GRACE PERIOD: it holds while the source sits on the stack,
	// because the permanent the effect is about does not exist yet
	// (CR 608.3 — a permanent spell becomes a permanent as it
	// resolves). Without that, the two conditions above are both
	// false for a spell mid-flight and the layer pass would sweep
	// the grant away a priority round before the creature it is for
	// ever arrives.
	//
	// It does NOT carry a battlefield-entry stamp, because there is
	// none to read at registration. CR 400.7 is answered by the
	// sweep instead, and answered strictly: a permanent that leaves
	// the battlefield is neither on the stack nor controlled by
	// anyone, so the condition is false at the next recompute and
	// the effect is dropped for good. A creature that dies and is
	// reanimated the same turn comes back without haste, which is
	// the right answer for the same reason a flickered Sower of
	// Temptation gives its creature back.
	//
	// Use it only for an effect created at ANNOUNCE about the
	// permanent the spell will become. An effect created while its
	// object is already on the battlefield wants
	// WhileYouControlSource, which is strictly tighter.
	WhileYouControlSourceOnceItLands

	// WhileSourceRemainsTapped — "for as long as ~ remains tapped"
	// (Rust Tick, Amber Prison; #1313, ADR 0058's 2026-09-23
	// amendment). WhileSourceOnBattlefield, and the source must still
	// be tapped. The layer listener bumps the layer version on
	// EventTapCard / EventUntapCard, so the recompute sweep sees the
	// source untap. Once the source has untapped the effect is over
	// for good, even if the source is tapped again later: CR 611.2b
	// says the effect "doesn't last forever", and the sweep is what
	// makes the end permanent.
	//
	// Appended, never inserted: the enum's integer values are written
	// into snapshot files.
	WhileSourceRemainsTapped

	// WhilePinnedHasCounter — "for as long as that <object> has a
	// <kind> counter on it" (ADR 0109 §2, #1604): Aquitect's Will's
	// flood counter, Shield Broker's shield counter. It reads the
	// PINNED object, not the source: the pinned permanent must still be
	// on the battlefield as the same object (CR 400.7) with at least one
	// counter of Duration.CounterKind. The layer listener bumps the
	// layer version on EventCounterPlaced, which also fires on removal,
	// so the next sweep sees the last counter go. Once it has gone the
	// effect is over for good (CR 611.2b), even if a counter of that
	// kind is put on the permanent again later.
	WhilePinnedHasCounter

	// WhilePinnedRemainsTapped — "for as long as that creature remains
	// tapped" (ADR 0109 §3, #1894): Zygon Infiltrator's copy lasts while
	// the creature it tapped stays tapped. WhileSourceRemainsTapped
	// about the pinned object instead of the source.
	WhilePinnedRemainsTapped

	// WhilePinnedPowerAtMostSource — "and that creature's power remains
	// less than or equal to this creature's power" (ADR 0109 §3, Old Man
	// of the Sea). Both powers are read live, from the layer pass, and
	// the source must still be the object the duration names. The
	// recompute re-checks it after every pass, because a power change is
	// a layer OUTPUT that nothing else re-sweeps (powerConditionsFailLocked).
	WhilePinnedPowerAtMostSource

	// WhileSourceAttachedToPinned — "equipped creature is …" for an
	// effect an attachment creates as it becomes attached (#2709,
	// Dinosaur Headdress's copy): the source must still be the object
	// the duration names, on the battlefield, attached to the pinned
	// permanent, which must still be the object pinned (CR 400.7). The
	// layer listener bumps the version on EventAttach / EventUnattach,
	// so the next sweep sees the Equipment move. Once it has moved the
	// effect is over for good, even if it is attached to the same
	// creature again later: that attach makes its own.
	WhileSourceAttachedToPinned

	// WhileSourceOnceItLands — an effect with NO stated duration
	// (CR 611.2a) about the permanent a spell on the stack will become:
	// "If you cast a creature spell this way, it gains haste and …"
	// (Strago and Relm, #3768, CastPermission.GainsKeywords). It is
	// WhileYouControlSourceOnceItLands without the control test: the
	// same grace period while the source is a spell on the stack, then
	// for as long as it is on the battlefield, whoever controls it, and
	// over for good once it is anywhere else (CR 400.7) — a countered
	// spell or a permanent that left. Appended, never inserted: the
	// enum's integer values are written into snapshot files.
	WhileSourceOnceItLands

	// WhilePlayerIsMonarch — "for as long as they're the monarch"
	// (Garland, Royal Kidnapper): holds while Duration.Player holds the
	// monarch designation (CR 725). It reads no object, so it needs no
	// source or pin; the layer listener bumps the layer version on
	// EventMonarchChanged, so the next sweep sees the crown move. Once the
	// crown has left that player the effect is over for good (CR 611.2b),
	// even if they take it back later. Appended, never inserted: the
	// enum's integer values are written into snapshot files.
	WhilePlayerIsMonarch

	// WhilePinnedIsEnchanted — "for as long as that creature is
	// enchanted" (Rootwater Matriarch, #5628): the pinned permanent has
	// at least one Aura attached to it, whoever controls the Aura. Once
	// the last Aura has gone the effect is over for good (CR 611.2b),
	// even if the permanent is enchanted again later. Appended, never
	// inserted: the enum's integer values are written into snapshot
	// files.
	WhilePinnedIsEnchanted
	// WhilePinnedIsHaunted — "for as long as it remains haunted" (Kaya,
	// Ghost Haunter's emblem, S82 S9-20): a card in exile haunts the pinned
	// permanent as the object it is (IsHauntedForEffect, CR 702.55b). Once it
	// is no longer haunted the effect is over for good (CR 611.2b).
	// Appended, never inserted.
	WhilePinnedIsHaunted

	// WhilePinnedRemainsFaceDown — "for as long as it remains face down"
	// (Roalesk, Prime Specimen, S9-21): the pinned permanent is on the
	// battlefield as the same object and face down. Turning it face up
	// keeps the object (CR 708.8) but ends the effect for good (CR
	// 611.2b), even if it is turned face down again. Appended, never
	// inserted: the enum's integer values are written into snapshot files.
	WhilePinnedRemainsFaceDown

	// durationConditionEnd is a sentinel, not a condition. Keep it
	// LAST, for the reason durationKindEnd gives: an unknown condition
	// would otherwise fall through to a bare "source on battlefield".
	durationConditionEnd
)

// Known reports whether this binary can interpret c.
func (c DurationCondition) Known() bool { return c >= 0 && c < durationConditionEnd }

// readsPin reports whether c is about the pinned object, so a duration
// using it must name one.
func (c DurationCondition) readsPin() bool {
	return c == WhilePinnedHasCounter || c == WhilePinnedRemainsTapped || c == WhilePinnedPowerAtMostSource ||
		c == WhileSourceAttachedToPinned || c == WhilePinnedIsEnchanted || c == WhilePinnedIsHaunted || c == WhilePinnedRemainsFaceDown
}

// Known reports whether this binary can interpret the duration: its
// kind, its condition and every condition joined to it, and the fields
// those conditions read. The condition is checked whatever the kind,
// because its zero value is a known condition and a non-zero one came
// from somewhere.
//
// It is the restore check for every stored duration (ADR 0109 Shared
// machinery 2), so it fails CLOSED: a duration this binary would read
// differently from the binary that wrote it is unknown, not restored
// with a field ignored. See Problem.
func (d Duration) Known() bool { return d.Problem() == "" }

// Problem says why this binary cannot interpret d, or "" when it can.
//
//   - An unknown kind or condition is a newer binary's vocabulary.
//   - Also (ADR 0109 §3) is read only by ForAsLongAs; on any other kind
//     this binary would ignore it, which is the effect outliving a
//     condition the writer meant it to have.
//   - CounterKind is read only by WhilePinnedHasCounter, and that
//     condition is meaningless without one.
//   - A condition about the pinned object needs a pin.
func (d Duration) Problem() string {
	if !d.Kind.Known() {
		return fmt.Sprintf("duration kind %d", d.Kind)
	}
	if !d.Condition.Known() {
		return fmt.Sprintf("duration condition %d", d.Condition)
	}
	for _, c := range d.Also {
		if !c.Known() {
			return fmt.Sprintf("duration condition %d joined by Also", c)
		}
	}
	if d.Kind != UntilEndOfItsControllersNextTurn && d.Kind != ThisTurnAndNextTurn &&
		d.Kind != UntilYourNextEndStep && d.Kind != UntilNextEndStep && d.AfterTurn != 0 {
		return fmt.Sprintf("a next-turn stamp on a %s duration", d.Kind)
	}
	if d.Kind == ThisTurnAndNextTurn && d.AfterTurn < 0 {
		return "a this-turn-and-next-turn duration names no turn"
	}
	if d.Kind == UntilEndOfItsControllersNextTurn && (d.Pinned == uuid.Nil || d.AfterTurn < 0) {
		return "an until-its-controller's-next-turn duration names no creature"
	}
	if d.Kind != UntilEndOfCombat && (d.CombatTurn != 0 || d.CombatPhase != 0) {
		return fmt.Sprintf("a combat stamp on a %s duration", d.Kind)
	}
	if d.Kind == UntilPlaneswalkAway && d.SourceEpoch != 0 {
		return "an until-you-planeswalk-away duration carries an object epoch"
	}
	if d.Kind == UntilAPlayerPlaneswalks && d.SourceEpoch != 0 {
		return "an until-a-player-planeswalks duration carries an object epoch"
	}
	if d.Kind == UntilACreatureSpellIsCast && d.SourceEpoch != 0 {
		return "an until-a-creature-spell-is-cast duration carries an object epoch"
	}
	if d.Kind == UntilTurnedFaceDown && (d.Pinned == uuid.Nil || d.SourceEpoch != 0) {
		return "an until-it-is-turned-face-down duration names no permanent"
	}
	if d.Kind != UntilSourceExilesAnother && d.Kind != UntilCardCast && d.Kind != UntilPlaneswalkAway &&
		d.Kind != UntilACreatureSpellIsCast && d.Kind != UntilTurnedFaceDown && d.Kind != UntilAPlayerPlaneswalks &&
		d.Kind != UntilEndOfTurnOrRollOfOne && (d.SourceEpoch != 0 || d.Ended) {
		return fmt.Sprintf("a source-exile stamp on a %s duration", d.Kind)
	}
	if d.Kind == UntilPlaneswalkAway && d.Source == uuid.Nil {
		return "an until-you-planeswalk-away duration names no plane"
	}
	if d.Kind == UntilSourceExilesAnother && d.Source == uuid.Nil {
		return "an until-you-exile-another duration names no source"
	}
	if d.Kind == UntilCardCast && (d.Source == uuid.Nil || d.SourceEpoch == 0) {
		return "an until-this-card-is-cast duration names no card object"
	}
	if d.Kind != ForAsLongAs {
		if len(d.Also) > 0 {
			return fmt.Sprintf("Also on a %s duration", d.Kind)
		}
		if d.CounterKind != "" {
			return fmt.Sprintf("CounterKind %q on a %s duration", d.CounterKind, d.Kind)
		}
		return ""
	}
	counter, pin, monarch := false, false, false
	for _, c := range d.conditions() {
		monarch = monarch || c == WhilePlayerIsMonarch
		counter = counter || c == WhilePinnedHasCounter
		pin = pin || c.readsPin()
	}
	switch {
	case monarch && d.Player == uuid.Nil:
		return "a monarch-held duration names no player"
	case counter && d.CounterKind == "":
		return "a counter-held duration names no counter kind"
	case !counter && d.CounterKind != "":
		return fmt.Sprintf("CounterKind %q with no counter-held condition", d.CounterKind)
	case pin && d.Pinned == uuid.Nil:
		return "a duration about the pinned object names no pin"
	}
	return ""
}

// conditions is Condition followed by every condition in Also: the
// conjunction a ForAsLongAs duration holds while (CR 611.2b).
func (d Duration) conditions() []DurationCondition {
	return append([]DurationCondition{d.Condition}, d.Also...)
}

// And returns a copy of d that also lasts only while each of `conds`
// holds (ADR 0109 §3): "for as long as you control this creature AND
// this creature remains tapped". Only meaningful on a ForAsLongAs
// duration; Problem refuses it on any other kind. The receiver's Also
// is never written through, because a Duration is shared by value with
// every undo snapshot.
func (d Duration) And(conds ...DurationCondition) Duration {
	if len(conds) == 0 {
		return d
	}
	d.Also = append(append([]DurationCondition(nil), d.Also...), conds...)
	return d
}

// IsZero reports whether d is the zero Duration — "until end of turn"
// with no stamp, which several callers read as "no duration given".
func (d Duration) IsZero() bool { return d.Equal(Duration{}) }

// Equal reports whether two durations are the same duration. A Duration
// is not comparable with == since Also is a slice.
// An empty Also and a nil one are the same conjunction.
func (d Duration) Equal(o Duration) bool {
	if len(d.Also) == 0 {
		d.Also = nil
	}
	if len(o.Also) == 0 {
		o.Also = nil
	}
	return reflect.DeepEqual(d, o)
}

// Duration is how long one continuous effect lasts. The zero value is
// "until end of turn" with no stamp, which the sweep treats as ending
// at the first cleanup it sees — the pre-S38 behaviour.
//
// IMMUTABLE after registration, like every other field on
// ScopedEffect: `Clone` shares the value with every undo snapshot.
type Duration struct {
	// Kind selects which of the fields below mean anything.
	Kind DurationKind

	// Player is the player the duration is ABOUT: whose next turn
	// ends it (UntilYourNextTurn), or who has to keep controlling
	// the source (ForAsLongAs + WhileYouControlSource).
	Player uuid.UUID

	// ExpiresAtTurnsBegun is the value of Player.TurnsBegun at which
	// an UntilYourNextTurn duration is over — stamped as
	// `TurnsBegun + 1` when the effect is created, so it names that
	// player's next turn whether the effect was made on their turn
	// or on somebody else's.
	//
	// Counting seat-turns rather than reading Turn.Round is the
	// whole point: Turn.Round counts ROUNDS, so all four seats in a
	// Commander game share one number and "your next turn" cannot be
	// expressed with it (ADR 0035 §3's caveat, retired by ADR 0063
	// Decision 3). Player.TurnsBegun also goes up for a seat the
	// rotation STEPS OVER because that player has left, which is
	// CR 800.4m: the effect ends when their turn would have begun.
	ExpiresAtTurnsBegun int

	// ExpiresAfterTurnsBegun is the same counter for the creating
	// player, stamped at registration for an UntilEndOfTurn effect.
	// The cleanup sweep does not need it — "end of turn" is whatever
	// cleanup step comes next — but a turn that ends EARLY (its
	// active player left; ADR 0059 Decision 6) can run the cleanup
	// sweep from an arbitrary step, and this is the backstop that
	// guarantees the grant cannot outlive the turn it was made in.
	ExpiresAfterTurnsBegun int

	// Condition is which ForAsLongAs test to re-run. Ignored for
	// every other kind.
	Condition DurationCondition

	// Source and SourceEnteredAt name the object a ForAsLongAs
	// duration watches, keyed the way every CR 611.2c affected set
	// in the engine is keyed: instance ID plus the battlefield-entry
	// stamp, so CR 400.7 is checked rather than assumed.
	Source          uuid.UUID
	SourceEnteredAt int64

	// Pinned and PinnedEnteredAt optionally name the ONE object the
	// effect exists to affect — the stolen permanent, for a control
	// change. When set, the effect ends as soon as that object stops
	// being on the battlefield as the same object, whatever the kind
	// says.
	//
	// This is garbage collection with a rules justification: an
	// effect that moves one permanent has nothing left to do once
	// that permanent is gone, and CR 400.7 says a returning one is
	// not it. Without the pin an Indefinite entry would sit in the
	// registry — and in the snapshot census, keeping the game off
	// the full-restore path — for the rest of the game.
	Pinned          uuid.UUID
	PinnedEnteredAt int64

	// PinnedUnstamped is AffectedObject.Unstamped for the pin (#1558):
	// the pinned permanent had no entry stamp, so the pin names it
	// exactly — "still unstamped" — rather than falling back to the
	// PinnedEnteredAt 0 wildcard, which went on matching the object's
	// successor after a flicker. Omitted when false, so every duration
	// written before it reads the same; an older binary that ignores
	// it gets the pre-#1558 wildcard back.
	PinnedUnstamped bool `json:"PinnedUnstamped,omitempty"`

	// PinnedOnStack and PinnedEpoch are the pin for a SPELL (ADR 0104,
	// #1745): Pinned names an object on the stack, as the instance it
	// is now plus the Card.ObjectEpoch it has there. The effect ends
	// once that object is no longer on the stack, which is what
	// collects the record of a stolen spell that is countered or
	// resolves as an instant. A stolen PERMANENT spell's record is
	// re-pinned to the permanent as it lands (CR 400.7a), before this
	// check can see it gone. Omitted when false, so every duration
	// written before them reads the same.
	//
	// PinnedEpoch without PinnedOnStack (and with PinnedEnteredAt 0 and
	// PinnedUnstamped false) pins a PERMANENT by its ObjectEpoch rather
	// than its entry stamp — PinnedToEpoch, AffectedObject's
	// PinObjectByEpoch on the duration side.
	PinnedOnStack bool `json:"PinnedOnStack,omitempty"`
	PinnedEpoch   int  `json:"PinnedEpoch,omitempty"`

	// CounterKind is the counter a WhilePinnedHasCounter duration
	// watches ("flood", "shield"; ADR 0109 §2). Empty for every other
	// duration, and omitted then, so every duration written before it
	// reads the same. A binary before it refuses a record carrying it:
	// the unknown-field scan names it, and Known refuses the condition.
	CounterKind string `json:"CounterKind,omitempty"`

	// CombatTurn and CombatPhase name the combat an UntilEndOfCombat
	// duration lasts through: Turn.Seq and Turn.PhaseID as it was made
	// (see the kind). Zero, and omitted, for every other kind; Problem
	// refuses them there, because a binary that ignored them would be
	// reading a duration differently from the one that wrote it.
	CombatTurn  int `json:"CombatTurn,omitempty"`
	CombatPhase int `json:"CombatPhase,omitempty"`

	// SourceEpoch is the Card.ObjectEpoch of the object an
	// UntilSourceExilesAnother duration names, beside its instance in
	// Source: together they are StackItem.SourceObject, so CR 400.7 is
	// checked rather than assumed (an Amulet that left and came back
	// is a new object, and its exiles close none of the old one's
	// windows). Ended is set once that object's linked ability has
	// exiled another card for the same holder (ADR 0066 amendment
	// 2026-10-08). Both are zero, and omitted, for every other kind;
	// Problem refuses them there.
	SourceEpoch int  `json:"SourceEpoch,omitempty"`
	Ended       bool `json:"Ended,omitempty"`

	// AfterTurn is the Turn.Seq an UntilEndOfItsControllersNextTurn
	// duration was made in (#2567): only a later turn's cleanup can end
	// it. A ThisTurnAndNextTurn duration (#5718) carries the same stamp:
	// the cleanup of the turn after it ends it. An UntilYourNextEndStep
	// or UntilNextEndStep duration carries it when it was made after an
	// end step of that turn had begun (endStepsLeftStamp). Zero, and
	// omitted, for every other kind; Problem refuses it there.
	AfterTurn int `json:"AfterTurn,omitempty"`

	// Also is the rest of a conjunction (ADR 0109 §3, CR 611.2b): a
	// ForAsLongAs duration lasts while Condition AND every condition
	// listed here hold, and ends the moment any one of them stops.
	// Seasinger's "for as long as you control this creature and this
	// creature remains tapped" is WhileYouControlSource with
	// WhileSourceRemainsTapped here. A list rather than a combined
	// condition per pair, because each card prints a different pair.
	// Omitted when empty. IMMUTABLE once registered, like the rest of
	// the value: build it with And, which never writes through.
	Also []DurationCondition `json:"Also,omitempty"`
}

// PinnedToEpoch is PinnedTo for a permanent named by its ObjectEpoch
// (ADR 0104): the pin a stolen permanent spell's record takes as the
// permanent lands, before the entry stamp exists. `d` is returned
// unchanged when `object` is not on the battlefield or has no epoch.
//
// Caller must hold g.mu.
func (g *Game) PinnedToEpoch(d Duration, object uuid.UUID) Duration {
	c, ok := g.battlefieldCardLocked(object)
	if !ok || c.ObjectEpoch <= 0 {
		return d
	}
	d.Pinned = object
	d.PinnedEnteredAt = 0
	d.PinnedUnstamped = false
	d.PinnedOnStack = false
	d.PinnedEpoch = c.ObjectEpoch
	return d
}

// PinnedToStack is PinnedTo for a spell on the stack (ADR 0104): the
// duration also ends when that object leaves the stack. `d` is
// returned unchanged when `object` is not a card on the stack.
//
// Caller must hold g.mu.
func (g *Game) PinnedToStack(d Duration, object uuid.UUID) Duration {
	c, ok := g.stackCardLocked(object)
	if !ok {
		return d
	}
	d.Pinned = object
	d.PinnedEnteredAt = 0
	d.PinnedUnstamped = false
	d.PinnedOnStack = true
	d.PinnedEpoch = c.ObjectEpoch
	return d
}

// UntilEndOfTurnDuration is "until end of turn" (CR 514.2), stamped
// against the current turn. Caller must hold g.mu.
func (g *Game) UntilEndOfTurnDuration() Duration {
	active := g.activePlayerIDLocked()
	return Duration{
		Kind:                   UntilEndOfTurn,
		Player:                 active,
		ExpiresAfterTurnsBegun: g.turnsBegunForLocked(active),
	}
}

// UntilEndOfTurnOrRollOfOneDuration is "until end of turn, or until any
// player rolls a 1, whichever comes first" (Drop Tower, S8-04), stamped as
// UntilEndOfTurnDuration. Caller must hold g.mu.
func (g *Game) UntilEndOfTurnOrRollOfOneDuration() Duration {
	d := g.UntilEndOfTurnDuration()
	d.Kind = UntilEndOfTurnOrRollOfOne
	return d
}

// UntilYourNextTurnDuration is "until <player>'s next turn"
// (CR 611.2b), stamped against that player's seat-turn count. Caller
// must hold g.mu.
func (g *Game) UntilYourNextTurnDuration(player uuid.UUID) Duration {
	return Duration{
		Kind:                UntilYourNextTurn,
		Player:              player,
		ExpiresAtTurnsBegun: g.turnsBegunForLocked(player) + 1,
	}
}

// UntilEndOfYourNextTurnDuration is "until the end of your next turn"
// (CR 611.2b) — Reckless Impulse, Wrenn's Resolve, Prosper's Mystic
// Arcanum. Caller must hold g.mu.
//
// NOT a fifth kind, and the reason is the point of the counter: "the
// end of your next turn" is the same boundary "until end of turn"
// names, one seat-turn later. So it is an UntilEndOfTurn stamped
// against a turn that has not happened yet — `TurnsBegun + 1` for the
// named player — and `durationExpiredLocked` reads the same case for
// both. A kind of its own would be a second copy of one rule.
//
// It is a strictly LONGER window than UntilYourNextTurn, and the two
// are easy to confuse: "until your next turn" ends as that turn
// BEGINS (CR 500.1), "until the end of your next turn" ends at that
// turn's cleanup step (CR 514.2). Reckless Impulse prints the second.
func (g *Game) UntilEndOfYourNextTurnDuration(player uuid.UUID) Duration {
	return Duration{
		Kind:                   UntilEndOfTurn,
		Player:                 player,
		ExpiresAfterTurnsBegun: g.turnsBegunForLocked(player) + 1,
	}
}

// UntilYourNextEndStepDuration is "until your next end step"
// (CR 611.2b, #2373), stamped against `player`'s seat-turn count.
// Caller must hold g.mu.
//
// From the player's own turn before its end step (any step except end
// and cleanup) the next end step is this turn's, so the stamp is their
// CURRENT turn. From their end step or cleanup — that end step has
// already begun — or from anyone else's turn, it is their next turn's,
// so the stamp is `TurnsBegun + 1`. `ExpiresAtTurnsBegun` is the turn
// whose end step ends the effect; durationExpiredLocked reads it.
func (g *Game) UntilYourNextEndStepDuration(player uuid.UUID) Duration {
	target := g.turnsBegunForLocked(player)
	if !g.endStepOfTurnStillAheadLocked(player) {
		target++
	}
	d := Duration{
		Kind:                UntilYourNextEndStep,
		Player:              player,
		ExpiresAtTurnsBegun: target,
	}
	if g.IsActiveTeamPlayerLocked(player) {
		g.endStepsLeftStamp(&d)
	}
	return d
}

// endStepsLeftStamp marks a "next end step" duration made after an end
// step of the current turn has begun, so that an additional end step of
// the same turn ends it: it is the next one (CR 500.9, 611.2a). The
// stamp is the turn, and how many end steps had begun in it. Before the
// turn's first end step there is nothing to add, because that step ends
// the effect. Caller must hold g.mu.
func (g *Game) endStepsLeftStamp(d *Duration) {
	if n := g.TurnTally.StepsBegun[StepEnd]; n > 0 {
		d.AfterTurn, d.ExpiresAfterTurnsBegun = g.Turn.Seq, n
	}
}

// anotherEndStepBegunLocked reports whether an end step has begun in the
// turn d was stamped in since it was stamped (endStepsLeftStamp). Only
// true during that turn; the sweep as the step begins removes the
// record. Caller must hold g.mu.
func (g *Game) anotherEndStepBegunLocked(d Duration) bool {
	return d.AfterTurn != 0 && d.AfterTurn == g.Turn.Seq &&
		g.TurnTally.StepsBegun[StepEnd] > d.ExpiresAfterTurnsBegun
}

// UntilYourNextUpkeepDuration is "until <player>'s next upkeep"
// (#5737), stamped with the upkeeps that player has begun and, for the
// CR 800.4m backstop, the seat-turn count of the turn that upkeep falls
// in. Caller must hold g.mu.
//
// That turn is the player's next one, except during the untap step of
// their own turn, whose upkeep is still to come. Nothing resolves in an
// untap step (CR 502.4), so no card reaches that case today; the guard
// keeps the stamp right if one ever does.
func (g *Game) UntilYourNextUpkeepDuration(player uuid.UUID) Duration {
	upkeeps, turns := 0, g.turnsBegunForLocked(player)
	if p := g.playerByIDLocked(player); p != nil {
		upkeeps = p.UpkeepsBegun
	}
	if !(g.IsActiveTeamPlayerLocked(player) && g.Turn.Step == StepUntap) {
		turns++
	}
	return Duration{
		Kind:                   UntilYourNextUpkeep,
		Player:                 player,
		ExpiresAtTurnsBegun:    turns,
		ExpiresAfterTurnsBegun: upkeeps,
	}
}

// UntilEndOfYourNextUpkeepDuration is "until the end of <player>'s next
// upkeep" (#6229, Halfdane), with UntilYourNextUpkeepDuration's stamps.
// Caller must hold g.mu.
func (g *Game) UntilEndOfYourNextUpkeepDuration(player uuid.UUID) Duration {
	d := g.UntilYourNextUpkeepDuration(player)
	d.Kind = UntilEndOfYourNextUpkeep
	return d
}

// UntilACreatureSpellIsCastDuration is "until a player casts a creature
// spell" (#6229, Soul Sculptor). Needs no game state.
func UntilACreatureSpellIsCastDuration() Duration { return Duration{Kind: UntilACreatureSpellIsCast} }

// endCreatureSpellCastDurationsLocked ends every UntilACreatureSpellIsCast
// duration (#6229): a creature spell has just been cast. A fresh slice,
// as endCardCastDurationsLocked writes, then a sweep.
//
// Caller must hold g.mu (write).
func (g *Game) endCreatureSpellCastDurationsLocked() {
	g.endDurationsMatchingLocked(func(d Duration) bool { return d.Kind == UntilACreatureSpellIsCast && !d.Ended })
}

// endRollOfOneDurationsLocked ends every UntilEndOfTurnOrRollOfOne
// duration (S8-04): a player has just rolled a 1.
//
// Caller must hold g.mu (write).
func (g *Game) endRollOfOneDurationsLocked() {
	g.endDurationsMatchingLocked(func(d Duration) bool { return d.Kind == UntilEndOfTurnOrRollOfOne && !d.Ended })
}

// ThisTurnAndNextTurnDuration is "this turn and next turn" (#5718),
// stamped with the turn in progress: see the ThisTurnAndNextTurn kind.
// Caller must hold g.mu.
func (g *Game) ThisTurnAndNextTurnDuration() Duration {
	return Duration{Kind: ThisTurnAndNextTurn, AfterTurn: g.Turn.Seq}
}

// UntilEndOfCombatOnYourNextTurnDuration is "until end of combat on
// <player>'s next turn" (#6093), stamped with that player's next
// seat-turn: see the UntilEndOfCombatOnYourNextTurn kind. Caller must
// hold g.mu.
func (g *Game) UntilEndOfCombatOnYourNextTurnDuration(player uuid.UUID) Duration {
	return Duration{
		Kind:                UntilEndOfCombatOnYourNextTurn,
		Player:              player,
		ExpiresAtTurnsBegun: g.turnsBegunForLocked(player) + 1,
	}
}

// endOfCombatOnNextTurnPassedLocked is the UntilEndOfCombatOnYourNextTurn
// test: a later turn of the player's has begun, or this is the stamped
// turn and its first combat phase is over. Caller must hold g.mu.
func (g *Game) endOfCombatOnNextTurnPassedLocked(d Duration) bool {
	p := g.playerByIDLocked(d.Player)
	if p == nil {
		// No such player: there is no turn for it to wait on.
		return true
	}
	switch {
	case p.TurnsBegun > d.ExpiresAtTurnsBegun:
		return true
	case p.TurnsBegun < d.ExpiresAtTurnsBegun:
		return false
	case !g.IsActiveTeamPlayerLocked(d.Player):
		// The stamped turn has begun and another player's turn is in
		// progress (an extra turn taken after it): it is over.
		return true
	}
	return g.aCombatPhaseEndedThisTurnLocked()
}

// aCombatPhaseEndedThisTurnLocked reports whether the turn in progress
// is past the end of its first combat phase (CR 511.3): a combat phase
// has begun and the cursor has left it, a second one has begun, or the
// turn has reached a second main phase or its ending phase (a combat
// that was skipped is behind it). Read off the turn's phase tally and
// the cursor, like BeforeAttackersWindowClosedForEffect. Caller must
// hold g.mu.
func (g *Game) aCombatPhaseEndedThisTurnLocked() bool {
	// The turn's first beginning phase comes before any of its combats,
	// and it is where the turn-start sweeps run, before the tally is
	// emptied for the new turn: the tally may still be the last turn's.
	if PhaseOf(g.Turn.Step) == PhaseBeginning && g.Turn.PhaseOrdinal <= 1 {
		return false
	}
	begun := g.TurnTally.PhasesBegun
	inCombat := PhaseOf(g.Turn.Step) == PhaseCombat
	switch {
	case begun[PhaseKindCombat] >= 2,
		begun[PhaseKindCombat] >= 1 && !inCombat,
		begun[PhaseKindMain] >= 2,
		begun[PhaseKindEnding] > 0:
		return true
	}
	switch PhaseOf(g.Turn.Step) {
	case PhasePostcombatMain, PhaseEnding:
		return true
	}
	return false
}

// UntilNextEndStepDuration is "until the next end step" (any player's),
// stamped with the end steps that have begun so far. Caller must hold
// g.mu.
func (g *Game) UntilNextEndStepDuration() Duration {
	d := Duration{Kind: UntilNextEndStep, ExpiresAtTurnsBegun: g.endStepsBegunLocked()}
	g.endStepsLeftStamp(&d)
	return d
}

// endStepsBegunLocked is how many end steps have begun in this game,
// counted as the sum over the seats of the turn each one's latest end
// step began in (Player.EndStepTurn). An end step raises one seat's
// number by at least one, so the sum only ever grows, and seats are
// permanent once a game has started. Caller must hold g.mu.
func (g *Game) endStepsBegunLocked() int {
	n := 0
	for _, p := range g.Seats {
		if p != nil {
			n += p.EndStepTurn
		}
	}
	return n
}

// UntilEndOfItsControllersNextTurnDuration is "during its controller's
// next turn" for the creature `creature` (#2567), pinned to it as the
// object it is now and stamped with the current turn. The second return
// is false when the creature is not on the battlefield: there is no
// object for the effect to last on, so the caller registers nothing.
//
// Caller must hold g.mu.
func (g *Game) UntilEndOfItsControllersNextTurnDuration(creature uuid.UUID) (Duration, bool) {
	d := g.PinnedTo(Duration{Kind: UntilEndOfItsControllersNextTurn, AfterTurn: g.Turn.Seq}, creature)
	if d.Pinned == uuid.Nil {
		return Duration{}, false
	}
	return d, true
}

// UntilEndOfCombatDuration is "this combat" / "until end of combat"
// (CR 511.3, 724.2d), stamped against the combat phase in progress.
// The second return is false outside a combat phase: an effect that
// lasts "this combat" when there is no combat has no combat to last
// through, so by CR 611.2b's reading it never begins and the caller
// registers nothing. Caller must hold g.mu.
func (g *Game) UntilEndOfCombatDuration() (Duration, bool) {
	if PhaseOf(g.Turn.Step) != PhaseCombat {
		return Duration{}, false
	}
	return Duration{
		Kind:        UntilEndOfCombat,
		CombatTurn:  g.Turn.Seq,
		CombatPhase: g.Turn.PhaseID,
	}, true
}

// inCombatPhaseLocked reports whether the cursor is inside the combat
// phase instance named by (turn, phase). Caller must hold g.mu.
func (g *Game) inCombatPhaseLocked(turn, phase int) bool {
	return PhaseOf(g.Turn.Step) == PhaseCombat && g.Turn.Seq == turn && g.Turn.PhaseID == phase
}

// endStepOfTurnStillAheadLocked reports whether it is `player`'s own
// turn and their end step has not begun. Caller must hold g.mu.
func (g *Game) endStepOfTurnStillAheadLocked(player uuid.UUID) bool {
	if !g.IsActiveTeamPlayerLocked(player) {
		return false
	}
	return !g.stepAtOrAfterEndLocked()
}

// stepAtOrAfterEndLocked is true during the end and cleanup steps.
// Caller must hold g.mu.
func (g *Game) stepAtOrAfterEndLocked() bool {
	return g.Turn.Step == StepEnd || g.Turn.Step == StepCleanup
}

// WhileInZoneDuration is "for as long as this card remains in the
// zone" (CR 611.2b) — see the WhileInZone kind. Needs no game state,
// because the zone half is enforced by the CR 400.7 object identity
// the permission already names, so it is a plain function.
func WhileInZoneDuration() Duration { return Duration{Kind: WhileInZone} }

// ForAsLongAsOnBattlefieldDuration is "for as long as ~ remains on the
// battlefield" (CR 611.2b). Returns the duration and false when the
// source is not on the battlefield at all: CR 611.2b says an effect
// whose condition is already false as it would start never starts, so
// the caller registers nothing.
//
// Caller must hold g.mu.
func (g *Game) ForAsLongAsOnBattlefieldDuration(source uuid.UUID) (Duration, bool) {
	c, ok := g.battlefieldCardLocked(source)
	if !ok {
		return Duration{}, false
	}
	return Duration{
		Kind:            ForAsLongAs,
		Condition:       WhileSourceOnBattlefield,
		Source:          source,
		SourceEnteredAt: c.EnteredBattlefieldAt,
	}, true
}

// ForAsLongAsYouControlDuration is "for as long as you control ~"
// (CR 611.2b). Same "never starts" rule as its sibling, plus the
// control test. Caller must hold g.mu.
func (g *Game) ForAsLongAsYouControlDuration(source, player uuid.UUID) (Duration, bool) {
	c, ok := g.battlefieldCardLocked(source)
	if !ok || c.Controller != player {
		return Duration{}, false
	}
	return Duration{
		Kind:            ForAsLongAs,
		Condition:       WhileYouControlSource,
		Player:          player,
		Source:          source,
		SourceEnteredAt: c.EnteredBattlefieldAt,
	}, true
}

// ForAsLongAsSourceTappedDuration is "for as long as ~ remains tapped"
// (CR 611.2b). Returns false when the source is not on the battlefield
// or is not tapped: the duration never starts, so the caller records
// nothing. Caller must hold g.mu.
func (g *Game) ForAsLongAsSourceTappedDuration(source uuid.UUID) (Duration, bool) {
	c, ok := g.battlefieldCardLocked(source)
	if !ok || !c.Tapped {
		return Duration{}, false
	}
	return Duration{
		Kind:            ForAsLongAs,
		Condition:       WhileSourceRemainsTapped,
		Source:          source,
		SourceEnteredAt: c.EnteredBattlefieldAt,
	}, true
}

// ForAsLongAsYouControlAndSourceTappedDuration is "for as long as you
// control ~ and ~ remains tapped" (ADR 0109 §3, #1894): Seasinger,
// Rubinia Soulsinger, Willow Satyr, Hivis of the Scale, Helm of
// Possession. WhileYouControlSource joined with WhileSourceRemainsTapped;
// the effect ends the moment either stops (CR 611.2b). Returns false,
// so the caller registers nothing, when either half is already false.
//
// Caller must hold g.mu.
func (g *Game) ForAsLongAsYouControlAndSourceTappedDuration(source, player uuid.UUID) (Duration, bool) {
	d, ok := g.ForAsLongAsYouControlDuration(source, player)
	if !ok {
		return Duration{}, false
	}
	if c, _ := g.battlefieldCardLocked(source); !c.Tapped {
		return Duration{}, false
	}
	return d.And(WhileSourceRemainsTapped), true
}

// ForAsLongAsPinnedHasCounterDuration is "for as long as that <object>
// has a <kind> counter on it" (ADR 0109 §2, #1604), pinned to `object`
// as the object it is now (CR 400.7). Returns false when `object` is
// not on the battlefield or has no such counter: the duration never
// starts (CR 611.2b), so the caller registers nothing. A card puts the
// counter first and builds the duration second, in the order it prints.
//
// Caller must hold g.mu.
func (g *Game) ForAsLongAsPinnedHasCounterDuration(object uuid.UUID, kind string) (Duration, bool) {
	c, ok := g.battlefieldCardLocked(object)
	if !ok || kind == "" || c.Counters[kind] <= 0 {
		return Duration{}, false
	}
	return g.PinnedTo(Duration{Kind: ForAsLongAs, Condition: WhilePinnedHasCounter, CounterKind: kind}, object), true
}

// ForAsLongAsPlayerIsMonarchDuration is "for as long as <player> is the
// monarch" (Garland, Royal Kidnapper's steal), pinned to `object` so the
// effect is swept as soon as the stolen permanent is gone. False, so
// nothing is registered, when `player` does not hold the crown now or
// `object` is not on the battlefield.
//
// Caller must hold g.mu.
func (g *Game) ForAsLongAsPlayerIsMonarchDuration(player, object uuid.UUID) (Duration, bool) {
	if player == uuid.Nil || g.Monarch != player {
		return Duration{}, false
	}
	if _, ok := g.battlefieldCardLocked(object); !ok {
		return Duration{}, false
	}
	return g.PinnedTo(Duration{Kind: ForAsLongAs, Condition: WhilePlayerIsMonarch, Player: player}, object), true
}

// ForAsLongAsPinnedTappedDuration is "for as long as that creature
// remains tapped" (ADR 0109 §3): Zygon Infiltrator, about the creature
// it tapped. Pinned to `object`; false, so nothing is registered, when
// `object` is not on the battlefield or is untapped.
//
// Caller must hold g.mu.
func (g *Game) ForAsLongAsPinnedTappedDuration(object uuid.UUID) (Duration, bool) {
	c, ok := g.battlefieldCardLocked(object)
	if !ok || !c.Tapped {
		return Duration{}, false
	}
	return g.PinnedTo(Duration{Kind: ForAsLongAs, Condition: WhilePinnedRemainsTapped}, object), true
}

// ForAsLongAsPinnedEnchantedDuration is "for as long as that creature is
// enchanted" (Rootwater Matriarch, #5628), pinned to `object` as the object
// it is now (CR 400.7). Returns false when `object` is not on the
// battlefield or is not enchanted: the duration never starts (CR 611.2b),
// so the caller registers nothing.
//
// Caller must hold g.mu.
func (g *Game) ForAsLongAsPinnedEnchantedDuration(object uuid.UUID) (Duration, bool) {
	if _, ok := g.battlefieldCardLocked(object); !ok || !g.isEnchantedLocked(object) {
		return Duration{}, false
	}
	return g.PinnedTo(Duration{Kind: ForAsLongAs, Condition: WhilePinnedIsEnchanted}, object), true
}

// ForAsLongAsPinnedHauntedDuration is "for as long as it remains haunted"
// (Kaya, Ghost Haunter, S82 S9-20), pinned to `object` as the object it is
// now. False when `object` is not on the battlefield or is not haunted: the
// duration never starts (CR 611.2b).
//
// Caller must hold g.mu.
func (g *Game) ForAsLongAsPinnedHauntedDuration(object uuid.UUID) (Duration, bool) {
	if !g.IsHauntedForEffect(object) {
		return Duration{}, false
	}
	return g.PinnedTo(Duration{Kind: ForAsLongAs, Condition: WhilePinnedIsHaunted}, object), true
}

// ForAsLongAsPinnedFaceDownDuration is "for as long as it remains face down"
// (Roalesk, Prime Specimen, S9-21), pinned to `object` as the object it is
// now (CR 400.7). Returns false when `object` is not on the battlefield face
// down: the duration never starts (CR 611.2b), so the caller registers
// nothing.
//
// Caller must hold g.mu.
func (g *Game) ForAsLongAsPinnedFaceDownDuration(object uuid.UUID) (Duration, bool) {
	c, ok := g.battlefieldCardLocked(object)
	if !ok || c.FaceDownKind == FaceDownNone {
		return Duration{}, false
	}
	return g.PinnedTo(Duration{Kind: ForAsLongAs, Condition: WhilePinnedRemainsFaceDown}, object), true
}

// WhileAttachedToDuration is "for as long as <source> is attached to
// <host>" (#2709): Dinosaur Headdress's copy of the equipped creature,
// pinned to the host. False, so nothing is registered, when the source
// is not on the battlefield attached to a host that is.
//
// Caller must hold g.mu.
func (g *Game) WhileAttachedToDuration(source, host uuid.UUID) (Duration, bool) {
	src, ok := g.battlefieldCardLocked(source)
	if !ok || !src.IsAttachedTo(host) {
		return Duration{}, false
	}
	if _, ok := g.battlefieldCardLocked(host); !ok {
		return Duration{}, false
	}
	return g.PinnedTo(Duration{
		Kind:            ForAsLongAs,
		Condition:       WhileSourceAttachedToPinned,
		Source:          source,
		SourceEnteredAt: src.EnteredBattlefieldAt,
	}, host), true
}

// ForAsLongAsSourceTappedAndPowerAtMostDuration is Old Man of the Sea's
// "for as long as this creature remains tapped and that creature's
// power remains less than or equal to this creature's power" (ADR 0109
// §3): WhileSourceRemainsTapped joined with WhilePinnedPowerAtMostSource,
// pinned to `object`. False when either half is already false.
//
// Caller must hold g.mu.
func (g *Game) ForAsLongAsSourceTappedAndPowerAtMostDuration(source, object uuid.UUID) (Duration, bool) {
	d, ok := g.ForAsLongAsSourceTappedDuration(source)
	if !ok {
		return Duration{}, false
	}
	if _, ok := g.battlefieldCardLocked(object); !ok {
		return Duration{}, false
	}
	d = g.PinnedTo(d.And(WhilePinnedPowerAtMostSource), object)
	if !g.durationConditionHoldsLocked(d) {
		return Duration{}, false
	}
	return d, true
}

// UntilYouLoseControlOfDuration is "until that player loses control
// of it" (CR 611.2b, and CR 702.62a's haste), for an effect created
// while `source` is still a spell on the stack. See
// WhileYouControlSourceOnceItLands for the grace period that makes
// that legal and for the CR 400.7 reading of a permanent that leaves.
//
// Needs no game state — there is no entry stamp to read yet — so it
// is a plain function rather than a method.
func UntilYouLoseControlOfDuration(source, player uuid.UUID) Duration {
	return Duration{
		Kind:      ForAsLongAs,
		Condition: WhileYouControlSourceOnceItLands,
		Player:    player,
		Source:    source,
	}
}

// ForThePermanentThisSpellBecomesDuration is an effect with no stated
// duration (CR 611.2a) about the permanent `spell`, still on the stack,
// will become (#3768): it holds while the spell is on the stack and then
// for as long as that permanent is on the battlefield as the same
// object, whoever controls it. See WhileSourceOnceItLands. A plain
// function for UntilYouLoseControlOfDuration's reason.
func ForThePermanentThisSpellBecomesDuration(spell uuid.UUID) Duration {
	return Duration{
		Kind:      ForAsLongAs,
		Condition: WhileSourceOnceItLands,
		Source:    spell,
	}
}

// IndefiniteDuration is "no stated duration" — CR 611.2a, the effect
// lasts until the game ends. Needs no game state, so it is a plain
// function.
func IndefiniteDuration() Duration { return Duration{Kind: Indefinite} }

// UntilCardCastDuration is "until this card is cast from exile" for the
// exile object `card` (#3520): it ends when that object is cast and at
// no other time. Needs the object's epoch, so it reads the game.
// A card that is not in exile gives the zero Duration, which the caller
// reads as "nothing to start" — CR 611.2b: an effect whose end condition
// can never come true because its card is not where it must be is not
// started as an unending one.
//
// Caller must hold g.mu.
func (g *Game) UntilCardCastDuration(card uuid.UUID) (Duration, bool) {
	z := g.findCardZoneLocked(card)
	if z == nil || z.Kind != ZoneExile {
		return Duration{}, false
	}
	c, ok := g.cardInZoneLocked(z, card)
	if !ok {
		return Duration{}, false
	}
	return Duration{Kind: UntilCardCast, Source: card, SourceEpoch: c.ObjectEpoch}, true
}

// UntilPlaneswalkAwayDuration is "until you planeswalk away from" the
// face-up planar card `plane` (CR 901.11, ADR 0216 §5), or false when
// the card is not face up: an effect whose end can never come is not
// started as an unending one (CR 611.2b).
//
// Caller must hold g.mu.
func (g *Game) UntilPlaneswalkAwayDuration(plane uuid.UUID) (Duration, bool) {
	if g.PlanarFaceUp == nil || !g.PlanarFaceUp.Contains(plane) {
		return Duration{}, false
	}
	return Duration{Kind: UntilPlaneswalkAway, Source: plane}, true
}

// endPlaneswalkAwayDurationsLocked ends every UntilPlaneswalkAway
// duration made by `plane`, which has just left the face-up set (CR
// 901.11), and sweeps them so the layer pass drops them at once.
//
// Caller must hold g.mu (write).
func (g *Game) endPlaneswalkAwayDurationsLocked(plane uuid.UUID) {
	matches := func(d Duration) bool {
		return d.Kind == UntilPlaneswalkAway && !d.Ended && d.Source == plane
	}
	// A player-level static with this duration ("creatures can't attack you
	// until a player planeswalks", Agyrem) ends with it. Written to a fresh
	// slice: the backing array is shared with the undo snapshots.
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		hit := false
		for _, st := range p.Statics {
			if matches(st.Duration) {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		next := make([]PlayerStatic, len(p.Statics))
		for i, st := range p.Statics {
			if matches(st.Duration) {
				st.Duration.Ended = true
			}
			next[i] = st
		}
		p.Statics = next
	}
	found := false
	for _, e := range g.ScopedEffects {
		if matches(e.Duration) {
			found = true
			break
		}
	}
	if !found {
		return
	}
	next := make([]ScopedEffect, len(g.ScopedEffects))
	for i, e := range g.ScopedEffects {
		if matches(e.Duration) {
			e.Duration.Ended = true
		}
		next[i] = e
	}
	g.ScopedEffects = next
	g.sweepScopedStaticsLocked(false)
}

// endCardCastDurationsLocked ends every UntilCardCast duration that
// names `card` as the exile object it is now (#3520). Called by
// CastSpell once a card cast from exile is on the stack, with the card
// as it sat in exile, epoch and all.
//
// Writes a fresh slice, because the backing array is shared with every
// undo snapshot (sweepScopedEffectsLocked says why), then sweeps so the
// ended grants leave the layer pass now and not at its next recompute.
//
// Caller must hold g.mu (write).
func (g *Game) endCardCastDurationsLocked(card Card) {
	matches := func(d Duration) bool {
		return d.Kind == UntilCardCast && !d.Ended && d.Source == card.InstanceID && d.SourceEpoch == card.ObjectEpoch
	}
	// A player-level static with this duration ("creatures can't attack you
	// until a player planeswalks", Agyrem) ends with it. Written to a fresh
	// slice: the backing array is shared with the undo snapshots.
	for _, p := range g.Seats {
		if p == nil {
			continue
		}
		hit := false
		for _, st := range p.Statics {
			if matches(st.Duration) {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		next := make([]PlayerStatic, len(p.Statics))
		for i, st := range p.Statics {
			if matches(st.Duration) {
				st.Duration.Ended = true
			}
			next[i] = st
		}
		p.Statics = next
	}
	found := false
	for _, e := range g.ScopedEffects {
		if matches(e.Duration) {
			found = true
			break
		}
	}
	if !found {
		return
	}
	next := make([]ScopedEffect, len(g.ScopedEffects))
	for i, e := range g.ScopedEffects {
		if matches(e.Duration) {
			e.Duration.Ended = true
		}
		next[i] = e
	}
	g.ScopedEffects = next
	g.sweepScopedStaticsLocked(false)
}

// PinnedTo returns a copy of d that also ends when `object` stops
// being the same object on the battlefield. Callers that move exactly
// one permanent use it; see Duration.Pinned.
//
// Caller must hold g.mu.
func (g *Game) PinnedTo(d Duration, object uuid.UUID) Duration {
	c, ok := g.battlefieldCardLocked(object)
	if !ok {
		return d
	}
	d.Pinned = object
	d.PinnedEnteredAt = c.EnteredBattlefieldAt
	d.PinnedUnstamped = c.EnteredBattlefieldAt == 0
	return d
}

// durationExpiredLocked is the ONE function that decides whether a
// continuous effect is over. `endOfTurn` is true only in the CR 514.2
// cleanup sweep; every other caller passes false.
//
// Caller must hold g.mu.
func (g *Game) durationExpiredLocked(d Duration, endOfTurn bool) bool {
	// The pin comes first and applies to every kind: an effect that
	// exists to move one permanent is over when that permanent is
	// gone, or has come back as a different object (CR 400.7).
	//
	// A PHASED-OUT permanent is neither (#1497 review): phasing is not
	// a zone change (CR 702.26d), the object keeps its instance and
	// its entry stamp, and an indefinite effect on it — an earthbend,
	// Tree of Perdition's toughness, Kyoshi's Island, a theft — applies
	// again when it phases in. While it is out the layer pass cannot
	// see it, so the effect affects nothing in the meantime, which is
	// CR 702.26e's exclusion from the affected set. The pin is
	// garbage collection, not a "for as long as" duration, so it is
	// the one check that looks in g.PhasedOut: a ForAsLongAs condition
	// below still reads the battlefield alone, because CR 702.26f ends
	// a duration that tracks a permanent once it phases out.
	if d.Pinned != uuid.Nil && d.PinnedOnStack {
		// ADR 0104: a spell's pin. Over once that object has left the
		// stack, whatever the kind says.
		if c, ok := g.stackCardLocked(d.Pinned); !ok || c.ObjectEpoch != d.PinnedEpoch {
			return true
		}
	} else if d.Pinned != uuid.Nil && d.PinnedEpoch > 0 && d.PinnedEnteredAt == 0 && !d.PinnedUnstamped {
		// ADR 0104: a permanent pinned by its epoch. Phasing keeps the
		// object (CR 702.26d), so a phased-out one is still it.
		if !g.sameEpochPresentLocked(d.Pinned, d.PinnedEpoch) {
			return true
		}
	} else if d.Pinned != uuid.Nil && !g.sameObjectPresentLocked(d.Pinned, d.PinnedEnteredAt, d.PinnedUnstamped) {
		return true
	}
	switch d.Kind {
	case UntilEndOfTurn:
		// The cleanup step of the turn the effect NAMES ends it
		// (CR 514.2) — and so does the beginning of any turn after
		// that one, which is the backstop for a turn that ended early
		// without a real cleanup step (ADR 0059 Decision 6).
		//
		// The turn it names is the one whose ExpiresAfterTurnsBegun
		// the stamp carries: the creating player's CURRENT turn for
		// UntilEndOfTurnDuration, their NEXT turn for
		// UntilEndOfYourNextTurnDuration (#945). For every effect
		// stamped by the first constructor the seat-turn test is
		// already true when the sweep runs, so this reads exactly as
		// the pre-#945 `endOfTurn ||` did.
		turns := g.turnsBegunForLocked(d.Player)
		if turns > d.ExpiresAfterTurnsBegun || (endOfTurn && turns == d.ExpiresAfterTurnsBegun) {
			return true
		}
		// CR 800.4m: that turn's cleanup never comes for a player who has
		// left, so the effect ends as the turn would have begun.
		return turns == d.ExpiresAfterTurnsBegun && g.departedPlayersTurnPassedLocked(d.Player)
	case UntilYourNextTurn:
		return g.turnsBegunForLocked(d.Player) >= d.ExpiresAtTurnsBegun
	case UntilYourNextEndStep:
		// ExpiresAtTurnsBegun names the player's turn whose end step
		// closes the window, and the window closes as an end step
		// begins — whatever the sweep has or has not seen, because a
		// cast permission is read live.
		//
		// A turn being OVER is not "its end step began" (#2385): a turn that is
		// ended (CR 724.1) skips its end step, which then never
		// begins, so the window carries to the player's next end step
		// that does. Player.EndStepTurn is the seat-turn count of the
		// last end step that began, so any real end step on or after
		// the stamped turn closes it, and a turn that skipped it does
		// not.
		//
		// A player who has left begins no more end steps, so the window
		// closes as the turn it names would have begun (CR 800.4m).
		p := g.playerByIDLocked(d.Player)
		if p == nil {
			return false
		}
		return p.EndStepTurn >= d.ExpiresAtTurnsBegun || g.anotherEndStepBegunLocked(d) ||
			(p.TurnsBegun >= d.ExpiresAtTurnsBegun && g.departedPlayersTurnPassedLocked(d.Player))
	case UntilNextEndStep:
		// Over once an end step has begun since the effect was made
		// (UntilNextEndStep): the count has grown past its stamp.
		return g.endStepsBegunLocked() > d.ExpiresAtTurnsBegun || g.anotherEndStepBegunLocked(d)
	case UntilYourNextUpkeep:
		// Over once the player has begun an upkeep since the effect was
		// made (UntilYourNextUpkeep), or, once they have left the game,
		// as the turn that upkeep was in would have begun (CR 800.4m).
		p := g.playerByIDLocked(d.Player)
		if p == nil {
			// No such player: there is no upkeep for it to wait on.
			return true
		}
		if p.UpkeepsBegun > d.ExpiresAfterTurnsBegun {
			return true
		}
		return p.Eliminated && p.TurnsBegun >= d.ExpiresAtTurnsBegun
	case UntilEndOfCombat:
		// Over the moment the cursor is outside the combat phase it
		// names (CR 511.3, 724.2d): the next step after end of combat,
		// the next phase an effect ended the combat for, or any later
		// turn. Pure, so the sweeps that run at step transitions
		// (advanceCursorLocked) and at cleanup need no special case.
		return !g.inCombatPhaseLocked(d.CombatTurn, d.CombatPhase)
	case ForAsLongAs:
		return !g.durationConditionHoldsLocked(d)
	case UntilSourceExilesAnother:
		// Over once the linked exile marked it (#2539). The source
		// leaving the battlefield does not end it, which is the
		// ruling; the card leaving exile ends the permission through
		// its object check, not here.
		return d.Ended
	case UntilCardCast:
		// Over once CastSpell marked it (#3520). The card leaving
		// exile uncast does NOT end it (ruling 2026-08-21).
		return d.Ended
	case UntilACreatureSpellIsCast:
		// Over once CastSpell marked it (#6229).
		return d.Ended
	case UntilTurnedFaceDown:
		// Over once TurnFaceDownListedForEffect marked it (S82).
		return d.Ended
	case UntilAPlayerPlaneswalks:
		// Over once a player planeswalked (S8-07, CR 901.11).
		return d.Ended
	case UntilEndOfTurnOrRollOfOne:
		// Over once a roll of 1 marked it (S8-04), or as UntilEndOfTurn
		// is over: its stamp is UntilEndOfTurnDuration's.
		turns := g.turnsBegunForLocked(d.Player)
		return d.Ended || (endOfTurn && turns >= d.ExpiresAfterTurnsBegun) || turns > d.ExpiresAfterTurnsBegun
	case UntilEndOfYourNextUpkeep:
		// Over once the player's next upkeep has begun and ended (#6229),
		// or, once they have left, as the turn holding it would have
		// begun (CR 800.4m).
		p := g.playerByIDLocked(d.Player)
		if p == nil {
			return true
		}
		if p.UpkeepsBegun > d.ExpiresAfterTurnsBegun+1 {
			return true
		}
		if p.UpkeepsBegun == d.ExpiresAfterTurnsBegun+1 {
			inIt := g.Turn.Step == StepUpkeep && g.IsActiveTeamPlayerLocked(d.Player)
			return !inIt
		}
		return p.Eliminated && p.TurnsBegun >= d.ExpiresAtTurnsBegun
	case UntilPlaneswalkAway:
		// Over once planeswalkAwayFromLocked marked it (ADR 0216 §5).
		return d.Ended
	case UntilEndOfItsControllersNextTurn:
		// The cleanup step of a turn after the one it was made in,
		// whose active player controls the pinned creature (#2567).
		// The pin above has already ended it if the creature left.
		if !endOfTurn || g.Turn.Seq <= d.AfterTurn {
			return false
		}
		c, ok := g.battlefieldCardLocked(d.Pinned)
		return ok && g.IsActiveTeamPlayerLocked(c.Controller)
	case ThisTurnAndNextTurn:
		// The next turn's cleanup step (CR 514.2), whoever's turn it is
		// (#5718), or any turn after that one as it begins: the backstop
		// for a next turn that ended without a cleanup step.
		return (endOfTurn && g.Turn.Seq > d.AfterTurn) || g.Turn.Seq > d.AfterTurn+1
	case UntilEndOfCombatOnYourNextTurn:
		return g.endOfCombatOnNextTurnPassedLocked(d)
	case Indefinite, WhileInZone:
		// Neither ends on a turn boundary. WhileInZone ends on a ZONE
		// change, which CR 400.7 answers on the permission itself —
		// see the kind's comment.
		return false
	}
	return false
}

// departedPlayersTurnPassedLocked reports whether `player` has left the
// game and the turn in progress is not theirs. Their seat-turn count then
// includes the turn that would have begun (noteTurnBegunLocked), and no
// step of it is still to come. While the turn they left during is still
// being closed (the state-based checks settle first, rotation.go) it is
// theirs, and its effects last. Caller must hold g.mu.
func (g *Game) departedPlayersTurnPassedLocked(player uuid.UUID) bool {
	p := g.playerByIDLocked(player)
	return p != nil && p.Eliminated && g.activePlayerIDLocked() != player
}

// durationConditionHoldsLocked re-runs a ForAsLongAs duration's
// conditions against the board as the previous layer pass left it:
// Condition and every condition in Also, all of which must hold
// (CR 611.2b; ADR 0109 §3). Caller must hold g.mu.
func (g *Game) durationConditionHoldsLocked(d Duration) bool {
	for _, c := range d.conditions() {
		if !g.conditionHoldsLocked(d, c) {
			return false
		}
	}
	return true
}

// conditionHoldsLocked is one condition of d's conjunction. An unknown
// condition never holds: restore refuses one before it can get here,
// and failing closed ends the effect rather than keeping it forever.
//
// Caller must hold g.mu.
func (g *Game) conditionHoldsLocked(d Duration, cond DurationCondition) bool {
	switch cond {
	case WhilePinnedHasCounter:
		c, ok := g.pinnedOnBattlefieldLocked(d)
		return ok && d.CounterKind != "" && c.Counters[d.CounterKind] > 0
	case WhilePinnedRemainsTapped:
		c, ok := g.pinnedOnBattlefieldLocked(d)
		return ok && c.Tapped
	case WhilePinnedPowerAtMostSource:
		c, ok := g.pinnedOnBattlefieldLocked(d)
		if !ok {
			return false
		}
		src, ok := g.battlefieldCardLocked(d.Source)
		if !ok || src.EnteredBattlefieldAt != d.SourceEnteredAt {
			return false
		}
		return c.CurrentPower() <= src.CurrentPower()
	case WhileSourceAttachedToPinned:
		c, ok := g.pinnedOnBattlefieldLocked(d)
		if !ok {
			return false
		}
		src, ok := g.battlefieldCardLocked(d.Source)
		if !ok || src.EnteredBattlefieldAt != d.SourceEnteredAt {
			return false
		}
		return src.IsAttachedTo(c.InstanceID)
	case WhilePlayerIsMonarch:
		return d.Player != uuid.Nil && g.Monarch == d.Player
	case WhilePinnedIsEnchanted:
		c, ok := g.pinnedOnBattlefieldLocked(d)
		return ok && g.isEnchantedLocked(c.InstanceID)
	case WhilePinnedIsHaunted:
		c, ok := g.pinnedOnBattlefieldLocked(d)
		return ok && g.IsHauntedForEffect(c.InstanceID)
	case WhilePinnedRemainsFaceDown:
		c, ok := g.pinnedOnBattlefieldLocked(d)
		return ok && c.FaceDownKind != FaceDownNone
	case WhileSourceOnBattlefield, WhileYouControlSource, WhileYouControlSourceOnceItLands, WhileSourceRemainsTapped, WhileSourceOnceItLands:
		return g.sourceConditionHoldsLocked(d, cond)
	}
	return false
}

// pinnedOnBattlefieldLocked is the pinned object of d, if it is on the
// battlefield as the object the pin names (CR 400.7). Unlike the pin's
// own garbage collection it does not look among the phased-out: a
// condition about a permanent ends when it phases out (CR 702.26f).
//
// Caller must hold g.mu.
func (g *Game) pinnedOnBattlefieldLocked(d Duration) (*Card, bool) {
	if d.Pinned == uuid.Nil || d.PinnedOnStack {
		return nil, false
	}
	c, ok := g.battlefieldCardLocked(d.Pinned)
	if !ok {
		return nil, false
	}
	if d.PinnedEpoch > 0 && d.PinnedEnteredAt == 0 && !d.PinnedUnstamped {
		return c, c.ObjectEpoch == d.PinnedEpoch
	}
	return c, entryMatches(d.PinnedEnteredAt, d.PinnedUnstamped, c.EnteredBattlefieldAt)
}

// powerConditionsFailLocked reports whether a scoped effect whose
// duration compares powers (WhilePinnedPowerAtMostSource) no longer
// holds. Power is a layer OUTPUT: the sweep at the top of a recompute
// reads the previous pass, so a pass that lowers the source's power, or
// raises the pinned creature's, would otherwise leave the effect in
// place until something unrelated bumped the layer version. The
// recompute asks this after its pass and bumps the version when it
// says true, so the next read ends the effect.
//
// Caller must hold g.mu.
func (g *Game) powerConditionsFailLocked() bool {
	for _, e := range g.ScopedEffects {
		if e.Duration.Kind != ForAsLongAs {
			continue
		}
		for _, c := range e.Duration.conditions() {
			if c == WhilePinnedPowerAtMostSource && !g.conditionHoldsLocked(e.Duration, c) {
				return true
			}
		}
	}
	return false
}

// DurationHoldsForEffect reports whether d is still running: the
// question a card asks of a duration it has just built from parts,
// because CR 611.2b says an effect whose duration has already ended as
// it would begin never begins. Caller must hold g.mu.
func (g *Game) DurationHoldsForEffect(d Duration) bool {
	return !g.durationExpiredLocked(d, false)
}

// sourceConditionHoldsLocked is the four conditions about the source.
// Caller must hold g.mu.
func (g *Game) sourceConditionHoldsLocked(d Duration, cond DurationCondition) bool {
	if cond == WhileYouControlSourceOnceItLands || cond == WhileSourceOnceItLands {
		// #990: the object may not be a permanent yet. On the stack
		// the condition holds (the effect has not started applying to
		// anything), on the battlefield it is the ordinary control
		// test, and anywhere else it is over. No entry-stamp
		// comparison, because the grant was made before there was one
		// — see the condition's own comment for why that is the
		// STRICTER reading of CR 400.7 rather than the looser one.
		// #3768: WhileSourceOnceItLands is the same with no control
		// test — an effect with no duration outlives a control change.
		if c, ok := g.battlefieldCardLocked(d.Source); ok {
			return cond == WhileSourceOnceItLands || c.Controller == d.Player
		}
		return g.Stack != nil && g.Stack.Contains(d.Source)
	}
	c, ok := g.battlefieldCardLocked(d.Source)
	if !ok || c.EnteredBattlefieldAt != d.SourceEnteredAt {
		return false
	}
	if cond == WhileYouControlSource && c.Controller != d.Player {
		return false
	}
	if cond == WhileSourceRemainsTapped && !c.Tapped {
		return false
	}
	return true
}

// sameObjectOnBattlefieldLocked reports whether `id` is on the
// battlefield AND is still the object that entered at `enteredAt`
// (CR 400.7), read by entryMatches: `enteredAt` 0 means "don't care",
// and `unstamped` means "still the unstamped object a fixture seeded
// without the zone-move event" (#1558).
//
// Caller must hold g.mu.
func (g *Game) sameObjectOnBattlefieldLocked(id uuid.UUID, enteredAt int64, unstamped bool) bool {
	c, ok := g.battlefieldCardLocked(id)
	if !ok {
		return false
	}
	return entryMatches(enteredAt, unstamped, c.EnteredBattlefieldAt)
}

// sameObjectPresentLocked is sameObjectOnBattlefieldLocked that also
// accepts the same object phased out (CR 702.26d: phasing is not a
// zone change, so a phased-out permanent is still that object). Used
// only by the pin — see durationExpiredLocked for why the ForAsLongAs
// conditions deliberately do not use it.
//
// Caller must hold g.mu.
func (g *Game) sameObjectPresentLocked(id uuid.UUID, enteredAt int64, unstamped bool) bool {
	if g.sameObjectOnBattlefieldLocked(id, enteredAt, unstamped) {
		return true
	}
	if g.PhasedOut == nil {
		return false
	}
	for _, c := range g.PhasedOut.Cards {
		if c.InstanceID == id {
			return entryMatches(enteredAt, unstamped, c.EnteredBattlefieldAt)
		}
	}
	return false
}

// turnsBegunForLocked is a player's seat-turn count, or 0 for an
// unknown player (a fixture's synthetic source, a seat that was never
// seated). Caller must hold g.mu.
func (g *Game) turnsBegunForLocked(player uuid.UUID) int {
	if p := g.playerByIDLocked(player); p != nil {
		return p.TurnsBegun
	}
	return 0
}

// String names the duration kind for census labels and test failures.
// An operator reading a refused restore point needs to be able to tell
// a Giant Growth from an Agent of Treachery.
func (k DurationKind) String() string {
	switch k {
	case UntilEndOfTurn:
		return "until end of turn"
	case UntilYourNextTurn:
		return "until your next turn"
	case ForAsLongAs:
		return "for as long as"
	case Indefinite:
		return "no stated duration"
	case WhileInZone:
		return "while it remains in the zone"
	case UntilYourNextEndStep:
		return "until your next end step"
	case UntilEndOfCombat:
		return "until end of combat"
	case UntilSourceExilesAnother:
		return "until you exile another card with it"
	case UntilCardCast:
		return "until the card is cast from exile"
	case UntilEndOfItsControllersNextTurn:
		return "until the end of its controller's next turn"
	case UntilPlaneswalkAway:
		return "until you planeswalk away"
	case UntilNextEndStep:
		return "until the next end step"
	case UntilYourNextUpkeep:
		return "until your next upkeep"
	case ThisTurnAndNextTurn:
		return "this turn and next turn"
	case UntilEndOfCombatOnYourNextTurn:
		return "until end of combat on your next turn"
	case UntilACreatureSpellIsCast:
		return "until a player casts a creature spell"
	case UntilEndOfYourNextUpkeep:
		return "until the end of your next upkeep"
	case UntilTurnedFaceDown:
		return "until it is turned face down"
	case UntilAPlayerPlaneswalks:
		return "until a player planeswalks"
	case UntilEndOfTurnOrRollOfOne:
		return "until end of turn or until a player rolls a 1"
	}
	return "unknown duration"
}
