package game

import "github.com/google/uuid"

// untap.go is the engine's ONE untap path, and the CR 502 untap
// step's turn-based action.
//
// # Why it exists (#74)
//
// "Whenever a permanent becomes untapped" (Mesmeric Orb) was
// unwritable, and the reason was structural rather than a missing
// event kind. EventUntapCard has existed since S14 and two of the
// engine's three untap sites emitted it. The third —
// untapAllForLocked, which is the untap step, which is where the
// overwhelming majority of untapping in a game of Magic happens —
// cleared Card.Tapped in a bare loop and announced nothing. So the
// one step named after the action was the one step invisible to
// anything watching for it.
//
// This is #539's shape exactly: a window opened by individual
// callers instead of by the primitive they share, so the next caller
// reintroduces the gap for free. The fix is the same. Every write of
// `Tapped = false` that is an UNTAP now goes through
// untapPermanentLocked, and the callers above are reduced to
// descriptions of a SET of permanents.
//
// Two writes of `Tapped = false` are deliberately NOT untaps and
// keep their own code:
//
//   - MoveCard's battlefield-exit cleanup (zone.go). CR 701.26b is
//     an action performed on a permanent, and a card that has left
//     the battlefield is not a permanent. Announcing it would fire
//     Mesmeric Orb on every creature that dies tapped, which is not
//     what the card says.
//   - The dev spawner's per-instance reset (dev.go), which
//     initialises a template before the card exists anywhere.
//
// # The two shapes, and why neither is a new event kind
//
// Cards ask two different questions about untapping and the brief
// for this work called them out as distinct. They are, and they are
// answered by two mechanisms that both already existed:
//
//	"Whenever a permanent becomes untapped"  (Mesmeric Orb)
//
// is a per-permanent TRIGGER, and it must fire for untaps outside
// the untap step too — Voltaic Key, Fabled Passage, a Seedborn Muse
// untap on someone else's turn. That is EventUntapCard, unchanged,
// now actually emitted from the step. No new kind: a
// step-scoped "the untap step happened" event would be the wrong
// grain for this card, because the card is about the permanent and
// fires once per permanent.
//
//	"Untap all permanents you control during each other player's
//	 untap step"                              (Seedborn Muse)
//
// is NOT a trigger at all. Nothing goes on the stack, nobody gets
// priority, and there is nothing to respond to (CR 502.4). It is a
// modification of the untap step's TURN-BASED ACTION: CR 502.3 says
// the active player determines which permanents they control untap,
// and Seedborn Muse widens that set. Modelling it as a trigger is
// what Quest for Renewal had to settle for before this file, and its
// caveat spelled out the cost — an untap that can be responded to,
// a beat late, in the wrong step.
//
// So the step half is a DERIVED question asked at the moment the
// answer is needed, which is the shape Spec.NoMaxHandSize already
// established for the other player-scoped continuous effect in the
// catalog (see game.EffectiveMaxHandSizeLocked). Nothing is written
// down, nothing is registered on entry and nothing has to be
// unregistered on exit; two Seedborn Muses and one of them dying
// come out right with no bookkeeping, for the same reason two
// Thought Vessels do.
//
// What this deliberately does not add:
//
//   - A third step-entry event kind. EventBeginUpkeep /
//     EventBeginEndStep / EventBeginDrawStep exist because cards
//     name those steps in "at the beginning of" TRIGGERS; the untap
//     step grants no priority and no card triggers on it. Emitting
//     EventBeginUntapStep would create a trigger nothing can legally
//     use and would tempt the next author into writing Seedborn Muse
//     as a trigger anyway. EventStepBegan already announces the step
//     for the game log, and its own doc comment says outright that
//     adding a rules listener to it would be a mistake.
//
// Static restrictions and next-untap markers narrow that same set.
// Stun counters instead replace every individual untap in the shared
// primitive, including untaps outside an untap step.
//
// Untap HOLDS (#1313, ADR 0058's 2026-09-23 amendment) narrow it too.
// A hold is an UntapSkip carrying a CR 611.2 Duration: "it doesn't
// untap during its controller's untap step for as long as you control
// Ty Lee" / "for as long as this creature remains tapped". It sits on
// the same per-permanent slice as the one-shot marker, so it is
// cloned, snapshotted, projected and dropped on a zone change by the
// code that already does that for the marker. The difference is that
// a hold is READ at every untap step (durationExpiredLocked decides
// whether it still applies) rather than used up by the next one.

// UntapStepPermission declares one card's contribution to the set of
// permanents that untap during a player's untap step (CR 502.3) —
// Seedborn Muse, Unwinding Clock, Drumbellower, Bender's Waterskin,
// the second half of Quest for Renewal.
//
// The shape mirrors StaticAbility / ReplacementEffect /
// TriggeredAbility: a cheap predicate pair the engine evaluates, and
// no state of its own. Both predicates run under g.mu held in write
// mode and MUST NOT call public locking mutators.
//
// Declared on effects.Spec.UntapStep and bridged into this package
// by the CatalogUntapStepPermissions hook.
type UntapStepPermission struct {
	// AppliesTo reports whether this source contributes anything
	// during the untap step of `activePlayer`. Every card in the
	// family is printed "during each OTHER player's untap step",
	// which is `activePlayer != source.Controller` — the active
	// player's own permanents already untap by CR 502.3 and a
	// permission that fired on your own untap step would be a no-op
	// at best.
	//
	// Quest for Renewal's "as long as there are four or more quest
	// counters" is an intervening condition on the same clause and
	// belongs here too: the permission is continuous, so it is
	// checked at the instant the step asks, with no trigger
	// announce / resolve gap for the counters to change across.
	//
	// Nil means "never contributes" and the permission is skipped —
	// declaring one without both predicates is a programming error.
	AppliesTo func(g *Game, source *Card, activePlayer uuid.UUID) bool

	// Untaps reports whether `target` is one of the permanents this
	// source adds to the set. Seedborn Muse is
	// `target.Controller == source.Controller`; Unwinding Clock adds
	// `target.IsArtifact()` on top; Bender's Waterskin is
	// `target.InstanceID == source.InstanceID`.
	//
	// Consulted only for permanents that are actually TAPPED and not
	// already in the set, so the predicate never has to check either.
	// Type tests should read the effective characteristics
	// (Card.IsArtifact and friends do), because "artifacts you
	// control" means the ones that are artifacts right now.
	Untaps func(g *Game, source *Card, target *Card) bool

	// Label names the clause for logs and debugging. Not player-
	// facing — nothing about this goes on the stack, so there is no
	// stack overlay to title.
	Label string

	// ActiveWhen is ADR 0071's designation gate: the permission exists
	// only while the gate is satisfied by its source — a Room's Prop
	// Room door (ADR 0103). Zero is "no gate".
	ActiveWhen Designation
}

// UntapStepRestriction is a static effect that keeps a permanent from
// untapping during that permanent's controller's own untap step.
//
// With CantBecomeUntapped set it is the stronger "can't become untapped"
// (CR 614.17, #4574): the permanent stays tapped through EVERY untap, not
// only its controller's untap step, so an untap effect, a sandbox untap
// and another player's Seedborn Muse step all do nothing to it.
// untapPermanentLocked reads it live from the source on the battlefield,
// so the clause ends the moment the source leaves.
type UntapStepRestriction struct {
	Restricts func(target *Card, g *Game, source *Card) bool
	Label     string
	// CantBecomeUntapped makes the restriction hold for every untap.
	CantBecomeUntapped bool
	// ClearsCounter turns the restriction into "if it would untap during its
	// controller's untap step, remove all <kind> counters from it instead"
	// (Freyalise's Winds, #5636, CR 614.1a): the permanent the restriction
	// holds through that step loses every counter of this kind, and the
	// untap does not happen. Data, not a func, so it adds nothing the
	// closure ratchet counts. Empty is the plain "doesn't untap".
	ClearsCounter string

	// AddsCounter, with AddsCounterN, turns the restriction into "if it would
	// untap during its controller's untap step, put N <kind> counters on it
	// instead" (Edge of Malacol, CR 614.1a): a permanent the restriction
	// holds through that step gets the counters, and the untap does not
	// happen. Data, not a func. Empty is the plain "doesn't untap".
	AddsCounter  string
	AddsCounterN int
}

// UntapSkip is one reason a permanent does not untap during an untap
// step. Nil Player follows the permanent's controller; a non-nil
// Player names that player's untap step.
//
// With While nil it is a ONE-SHOT marker (ADR 0058 Decision 2): "doesn't
// untap during its controller's NEXT untap step", used up by that step
// whether or not the permanent was tapped.
//
// With While set it is a HOLD (#1313): "doesn't untap during its
// controller's untap step for as long as <duration>" (CR 611.2b). It
// applies at every matching untap step while
// durationExpiredLocked(*While, false) is false, is never used up by a
// step, and is dropped by sweepUntapHoldsLocked once it has expired —
// "it doesn't last forever". IMMUTABLE after registration: cloneCard
// shares the pointer with every undo snapshot, exactly as Clone shares
// ScopedEffect.Duration by value.
//
// CantBecomeUntapped (hold only, #4574) widens a hold from "doesn't untap
// during its controller's untap step" to "can't become untapped" (CR
// 614.17): it keeps the permanent tapped through every untap, whoever's
// step or effect asks. Spider-Woman, Secret Agent. It is read at the
// untap primitive, so it needs no controller key.
//
// Extra counts the untap steps the marker still skips AFTER the next
// one (ADR 0058's 2026-10-08 amendment, #2029): "doesn't untap during
// its controller's next two untap steps" is Extra 1. Each matching step
// uses up one; the marker is dropped when it has none left. Zero is the
// original one-shot marker.
type UntapSkip struct {
	Player uuid.UUID
	While  *Duration
	Extra  int
	// CantBecomeUntapped marks a hold as "can't become untapped" (#4574).
	CantBecomeUntapped bool
}

type untapSkipSnapshot struct {
	Player uuid.UUID `json:"player"`
	// While is a hold's duration (#1313). A file written before the
	// field existed has no key and restores one-shot markers only,
	// which is all such a file could hold.
	While *Duration `json:"while,omitempty"`
	// Extra is the marker's remaining steps beyond the next (#2029).
	// A file without the key restores one-shot markers.
	Extra int `json:"extra,omitempty"`
	// CantBecomeUntapped is a hold's "can't become untapped" bit
	// (#4574). A file without the key restores the controller-keyed
	// hold, which is all such a file could hold.
	CantBecomeUntapped bool `json:"cantBecomeUntapped,omitempty"`
}

func snapshotUntapSkips(in []UntapSkip) []untapSkipSnapshot {
	if len(in) == 0 {
		return nil
	}
	out := make([]untapSkipSnapshot, len(in))
	for i := range in {
		out[i].Player = in[i].Player
		out[i].Extra = in[i].Extra
		out[i].CantBecomeUntapped = in[i].CantBecomeUntapped
		if in[i].While != nil {
			d := *in[i].While
			out[i].While = &d
		}
	}
	return out
}

func restoreUntapSkips(in []untapSkipSnapshot) []UntapSkip {
	if len(in) == 0 {
		return nil
	}
	out := make([]UntapSkip, len(in))
	for i := range in {
		out[i].Player = in[i].Player
		out[i].Extra = in[i].Extra
		out[i].CantBecomeUntapped = in[i].CantBecomeUntapped
		if in[i].While != nil {
			d := *in[i].While
			out[i].While = &d
		}
	}
	return out
}

// CatalogUntapStepPermissions returns the untap-step permissions
// declared by the given oracle ID (one entry per
// effects.Spec.UntapStep element), or nil when the card declares
// none — which is every card but a handful. Populated at init time
// by the cards/effects package alongside the other catalog hooks.
//
// Nil hook ⇒ no catalog wired ⇒ the untap step untaps exactly what
// CR 502.3 says and nothing else, which is the pre-existing
// behaviour and what the game package's own tests see.
//
// Consulted once per untap step, not once per event: see
// untapStepSetLocked.
var CatalogUntapStepPermissions func(oracleID string) []UntapStepPermission

var CatalogUntapStepRestrictions func(oracleID string) []UntapStepRestriction

// boundUntapPermission is one declared permission paired with the
// battlefield card that declared it. Pointers into
// g.Battlefield.Cards, valid only for the duration of the
// write-locked step that built them.
type boundUntapPermission struct {
	permission UntapStepPermission
	source     *Card
}

type boundUntapRestriction struct {
	restriction UntapStepRestriction
	source      *Card
}

// untapPermanentLocked turns one permanent from sideways to upright
// (CR 701.26b) and announces it as EventUntapCard, unless a stun
// counter replaces the untap with removing that counter.
//
// A permanent that is ALREADY untapped does not become untapped, and
// gets no event: CR 701.26b describes a change of state, and "untap
// target permanent" pointed at an upright one does nothing at all.
// This matters to exactly the card that motivated the file — a
// Mesmeric Orb that milled for every no-op untap would mill for the
// whole board every untap step regardless of what was tapped.
//
// Actor carries the permanent's controller, captured here rather
// than resolved by the consumer, because "that permanent's
// controller" is the only player the event is ever about and the
// permanent may have moved by the time a downstream effect resolves.
// (The TAP direction's Actor is the activating player, which is a
// different question with a different answer; the two are not
// symmetric and are not merged.)
//
// Caller must hold g.mu in write mode.
func (g *Game) untapPermanentLocked(c *Card) {
	g.untapPermanentByLocked(c, uuid.Nil)
}

// untapCauseLocked is the player who untaps `c` when its caller names
// nobody (S11-05, Event.UntappedBy on EventUntapCard): in the untap step's
// turn-based action (CR 502.3) the permanent's controller, who untaps it
// whether it is the active player's or another player's untapping during
// it (Seedborn Muse); otherwise the controller of the spell or ability
// whose effect is resolving, or nobody (a sandbox untap, a rule).
//
// Caller must hold g.mu.
func (g *Game) untapCauseLocked(c *Card) uuid.UUID {
	if cause := g.resolutionCauseLocked(); cause.Kind == MoveCauseEffect && cause.Controller != uuid.Nil {
		return cause.Controller
	}
	if g.Turn.Step == StepUntap {
		return c.Controller
	}
	return uuid.Nil
}

// untapPermanentByLocked is untapPermanentLocked naming the player who
// untaps it: a cost's payer, an effect's controller. uuid.Nil asks
// untapCauseLocked. The player rides EventUntapCard as UntappedBy, which is
// what "whenever you untap a permanent" reads (Ham Sandwich).
//
// Caller must hold g.mu in write mode.
func (g *Game) untapPermanentByLocked(c *Card, by uuid.UUID) {
	if c == nil || !c.Tapped {
		return
	}
	// "Can't become untapped" (CR 614.17, 614.17c, #4574): the untap does not
	// happen, so neither does a stun counter's replacement of it. This is
	// the ONE gate for the untap step, an effect, a sandbox untap and
	// anything else that reaches here.
	if g.CantBecomeUntappedLocked(c) {
		return
	}
	if c.Counters[CounterStun] > 0 {
		_ = g.applyCounterLocked(c.InstanceID, CounterStun, -1)
		return
	}
	// #6095: "if this creature would untap during your untap step,
	// remove a +1/+1 counter from it instead. If you do, untap it."
	// (untap_counter_removal.go). Removing a counter emits, so the card
	// is found again by its ID before it is untapped.
	if id := c.InstanceID; len(untapCounterRemovalsLocked(c)) > 0 {
		if !g.replaceUntapWithCounterRemovalLocked(c) {
			return
		}
		if c = findBattlefieldCard(g, id); c == nil || !c.Tapped {
			return
		}
	}
	if by == uuid.Nil {
		by = g.untapCauseLocked(c)
	}
	c.Tapped = false
	g.markAbilitiesOfUntappedSourceLocked(c)
	g.EmitEvent(Event{
		Kind:       EventUntapCard,
		Actor:      c.Controller,
		CardID:     c.InstanceID,
		UntappedBy: by,
	})
}

// markAbilitiesOfUntappedSourceLocked stamps StackItem.SourceUntapped on
// every ability of the permanent `c` that is on the stack as it untaps
// (#4061): the record "for as long as this remains tapped" reads at
// resolution. Only an ability of THIS object counts - a card that came
// back as a new object has abilities of its own (CR 400.7) - and a
// spell has no "this".
//
// Caller must hold g.mu in write mode.
func (g *Game) markAbilitiesOfUntappedSourceLocked(c *Card) {
	for _, item := range g.StackMeta {
		if item == nil || item.Kind == StackItemSpell || item.SourceCardID != c.InstanceID {
			continue
		}
		if item.SourceObject.stamped() != nil && item.SourceObject.Epoch != c.ObjectEpoch {
			continue
		}
		item.SourceUntapped = true
	}
}

// SourceUntappedSinceActivationForEffect reports whether the source of
// `item` has untapped since the ability was put on the stack (#4061,
// CR 611.2b): the reading "for as long as this remains tapped" takes
// at resolution, where the source being tapped now is not enough. False
// for a nil item and for a spell.
//
// Caller must hold g.mu.
func (g *Game) SourceUntappedSinceActivationForEffect(item *StackItem) bool {
	return item != nil && item.Kind != StackItemSpell && item.SourceUntapped
}

// SkipNextUntapForEffect adds a deduplicated next-untap marker to a
// battlefield permanent. Caller already holds g.mu.
func (g *Game) SkipNextUntapForEffect(cardID, player uuid.UUID) error {
	return g.SkipNextUntapStepsForEffect(cardID, player, 1)
}

// SkipNextUntapStepsForEffect is SkipNextUntapForEffect for "doesn't
// untap during its controller's next N untap steps" (CR 502.3, #2029).
// Overlapping effects are not additive: a marker already on the
// permanent for the same player's step is raised to N steps if it has
// fewer left, never stacked, because the later effect's steps are the
// same untap steps the earlier one already covers. N below one is a
// no-op. Caller already holds g.mu.
func (g *Game) SkipNextUntapStepsForEffect(cardID, player uuid.UUID, n int) error {
	if n < 1 || g.Battlefield == nil {
		return nil
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.InstanceID != cardID {
			continue
		}
		for i := range c.NextUntapSkips {
			skip := &c.NextUntapSkips[i]
			if skip.While == nil && skip.Player == player {
				if skip.Extra < n-1 {
					// A fresh slice: undo snapshots share the old one.
					next := append([]UntapSkip(nil), c.NextUntapSkips...)
					next[i].Extra = n - 1
					c.NextUntapSkips = next
				}
				return nil
			}
		}
		c.NextUntapSkips = append(c.NextUntapSkips, UntapSkip{Player: player, Extra: n - 1})
		return nil
	}
	return nil
}

// HoldUntappedForEffect records "it doesn't untap during its
// controller's untap step for as long as <d>" on a battlefield
// permanent (#1313, CR 611.2b, CR 502.3). Controller-keyed, like every
// printed card in the family: the hold applies at the untap step of
// whoever controls the permanent when that step begins.
//
// The caller builds `d` with the constructor that answers CR 611.2b's
// "never starts" (ForAsLongAsYouControlDuration,
// ForAsLongAsSourceTappedDuration) and records nothing when it says
// false. A hold identical to one already on the permanent is not
// added twice; holds from two different sources are both kept and end
// independently. A card that is not on the battlefield is a no-op —
// it is not a permanent.
//
// Caller already holds g.mu.
func (g *Game) HoldUntappedForEffect(cardID uuid.UUID, d Duration) error {
	c, ok := g.battlefieldCardLocked(cardID)
	if !ok {
		return nil
	}
	return holdUntapped(c, d, false)
}

// CantUntapForEffect records "<it> can't become untapped for as long as
// <d>" on a battlefield permanent (#4574, CR 614.17): Spider-Woman,
// Secret Agent. Unlike HoldUntappedForEffect the permanent stays tapped
// through EVERY untap, so an untap effect does nothing to it either. The
// caller builds `d` exactly as for a hold and records nothing when the
// duration never starts. A card that is not on the battlefield is a
// no-op. Caller already holds g.mu.
func (g *Game) CantUntapForEffect(cardID uuid.UUID, d Duration) error {
	c, ok := g.battlefieldCardLocked(cardID)
	if !ok {
		return nil
	}
	return holdUntapped(c, d, true)
}

// holdUntapped appends one hold unless an identical one (same duration,
// same strength) is already there.
func holdUntapped(c *Card, d Duration, cant bool) error {
	for _, skip := range c.NextUntapSkips {
		if skip.While != nil && skip.Player == uuid.Nil && skip.CantBecomeUntapped == cant && skip.While.Equal(d) {
			return nil
		}
	}
	held := d
	c.NextUntapSkips = append(c.NextUntapSkips, UntapSkip{While: &held, CantBecomeUntapped: cant})
	return nil
}

// untapSkipKeyedTo reports whether `skip` names `player`'s untap step
// for permanent `c` — directly, or through "its controller's".
func untapSkipKeyedTo(c *Card, skip UntapSkip, player uuid.UUID) bool {
	return skip.Player == player || (skip.Player == uuid.Nil && c.Controller == player)
}

// untapHoldLiveLocked reports whether a hold's duration is still
// running. Only meaningful for an entry with While set.
func (g *Game) untapHoldLiveLocked(skip UntapSkip) bool {
	return skip.While != nil && !g.durationExpiredLocked(*skip.While, false)
}

// untapSkippedForLocked reports whether `c` sits out `player`'s untap
// step because of a one-shot marker or a live hold. Caller holds g.mu.
func (g *Game) untapSkippedForLocked(c *Card, player uuid.UUID) bool {
	for _, skip := range c.NextUntapSkips {
		if skip.CantBecomeUntapped && g.untapHoldLiveLocked(skip) {
			return true
		}
		if !untapSkipKeyedTo(c, skip, player) {
			continue
		}
		if skip.While == nil || g.untapHoldLiveLocked(skip) {
			return true
		}
	}
	return false
}

// untapStepSkipsLocked reports whether `c` sits out the untap step
// `activePlayer`'s set is being chosen for, because of a one-shot marker,
// a live hold or a player-wide skip naming that step.
//
// CR 805.4, 805.8 (ADR 0248 §7): under shared team turns the untap step
// is the team's, so it is each of its players' "next untap step". A
// restriction naming either active player's untap step holds in it, for
// a permanent either of them controls: "doesn't untap during <the
// primary player>'s next untap step" keeps a creature tapped after the
// teammate gains control of it, and Blinding Beam's "Creatures don't
// untap during target player's next untap step" on either player keeps
// both players' creatures tapped. Each marker and record is still used
// up once, by the player it names (consumeUntapSkipsLocked,
// consumePlayerUntapSkipsLocked), so a team counts one step, not two.
// A free-for-all table asks `activePlayer` alone, as before.
//
// Caller holds g.mu.
func (g *Game) untapStepSkipsLocked(c *Card, activePlayer uuid.UUID) bool {
	players := []uuid.UUID{activePlayer}
	if g.sharedTeamLocked() && g.IsActiveTeamPlayerLocked(activePlayer) {
		players = g.activeTeamPlayersLocked()
	}
	for _, p := range players {
		if g.untapSkippedForLocked(c, p) || g.playerUntapSkippedLocked(c, p) {
			return true
		}
	}
	return false
}

// UntapHeldLocked reports whether a live hold keeps `c` from untapping
// during its current controller's untap step. It is the wire's
// reading (CardView.no_untap.static) and the same test the step uses.
// Caller holds g.mu (read is enough).
func (g *Game) UntapHeldLocked(c *Card) bool {
	if c == nil {
		return false
	}
	for _, skip := range c.NextUntapSkips {
		if skip.While != nil && (skip.CantBecomeUntapped || untapSkipKeyedTo(c, skip, c.Controller)) && g.untapHoldLiveLocked(skip) {
			return true
		}
	}
	return false
}

// CantBecomeUntappedHoldLocked reports whether a live "can't become
// untapped" hold (CantUntapForEffect) keeps `c` tapped. The cheap half of
// CantBecomeUntappedLocked. Caller holds g.mu (read is enough).
func (g *Game) CantBecomeUntappedHoldLocked(c *Card) bool {
	if c == nil {
		return false
	}
	for _, skip := range c.NextUntapSkips {
		if skip.CantBecomeUntapped && g.untapHoldLiveLocked(skip) {
			return true
		}
	}
	return false
}

// CantBecomeUntappedLocked reports whether `c` can't become untapped right
// now (CR 614.17, #4574): a live hold from a resolved ability
// (CantUntapForEffect), or a static source on the battlefield
// (UntapStepRestriction.CantBecomeUntapped; Frozen in Ice). Read live at
// every untap, so an effect that ended has no say. Caller holds g.mu; it
// deliberately does not recompute layers.
func (g *Game) CantBecomeUntappedLocked(c *Card) bool {
	if c == nil {
		return false
	}
	if g.CantBecomeUntappedHoldLocked(c) {
		return true
	}
	return untapStepRestrictedBy(c, g, g.activeUntapStepRestrictionsLocked(), true)
}

// sweepUntapHoldsLocked drops every hold whose duration has run out.
// It runs at the end of every layer recompute, after layer 2 is
// materialised (recomputeLayersLocked), so a hold that ended stays
// ended: CR 611.2b's "it doesn't last forever", and the Dungeon Geists
// ruling that regaining control does not revive it. The reader re-checks the
// duration anyway; this sweep makes the end permanent, it is not what
// makes the answer right at any single moment.
//
// Builds a fresh slice rather than compacting in place, for the reason
// sweepScopedStaticsLocked gives about undo snapshots.
//
// A phased-out permanent is swept too: a hold on it can end while it is
// phased out, and then no longer affects it once it phases in (CR 702.26f).
//
// Caller must hold g.mu in write mode.
func (g *Game) sweepUntapHoldsLocked() {
	if g.Battlefield != nil {
		g.sweepUntapHoldsOfLocked(g.Battlefield.Cards)
	}
	if g.PhasedOut != nil {
		g.sweepUntapHoldsOfLocked(g.PhasedOut.Cards)
	}
}

func (g *Game) sweepUntapHoldsOfLocked(cards []Card) {
	for i := range cards {
		c := &cards[i]
		if len(c.NextUntapSkips) == 0 {
			continue
		}
		expired := 0
		for _, skip := range c.NextUntapSkips {
			if skip.While != nil && !g.untapHoldLiveLocked(skip) {
				expired++
			}
		}
		if expired == 0 {
			continue
		}
		var kept []UntapSkip
		if len(c.NextUntapSkips) > expired {
			kept = make([]UntapSkip, 0, len(c.NextUntapSkips))
		}
		for _, skip := range c.NextUntapSkips {
			if skip.While == nil || g.untapHoldLiveLocked(skip) {
				kept = append(kept, skip)
			}
		}
		c.NextUntapSkips = kept
	}
}

// activeUntapStepRestrictionsLocked binds every live restriction source once
// for a step-sized query. Caller holds g.mu.
func (g *Game) activeUntapStepRestrictionsLocked() []boundUntapRestriction {
	if g.Battlefield == nil || CatalogUntapStepRestrictions == nil {
		return nil
	}
	var out []boundUntapRestriction
	// The battlefield, then the face-up planar cards, whose statics function
	// from the command zone (CR 901.7): Edge of Malacol.
	sources := make([]*Card, 0, len(g.Battlefield.Cards))
	for i := range g.Battlefield.Cards {
		sources = append(sources, &g.Battlefield.Cards[i])
	}
	if g.Planechase != nil && g.PlanarFaceUp != nil {
		for i := range g.PlanarFaceUp.Cards {
			sources = append(sources, &g.PlanarFaceUp.Cards[i])
		}
	}
	// And the face-up schemes (CR 314.4, ADR 0231): Imprison This
	// Insolent Wretch's "Permanents the chosen player controls don't
	// untap during their untap step".
	sources = append(sources, g.faceUpSchemesLocked()...)
	for _, source := range sources {
		key := catalogAbilityKeyOf(source)
		if key == "" {
			continue
		}
		for _, restriction := range CatalogUntapStepRestrictions(key) {
			if restriction.Restricts != nil {
				out = append(out, boundUntapRestriction{restriction, source})
			}
		}
	}
	return out
}

// untapStepRestrictedBy asks whether any bound restriction holds `c`;
// cantOnly narrows the question to the "can't become untapped" ones.
func untapStepRestrictedBy(c *Card, g *Game, restrictions []boundUntapRestriction, cantOnly bool) bool {
	if c == nil {
		return false
	}
	for _, bound := range restrictions {
		if cantOnly && !bound.restriction.CantBecomeUntapped {
			continue
		}
		if bound.restriction.Restricts(c, g, bound.source) {
			return true
		}
	}
	return false
}

// UntapStepRestrictedLocked is the pure static half of the untap-step set.
// Caller holds g.mu; it deliberately does not recompute layers.
func (g *Game) UntapStepRestrictedLocked(c *Card) bool {
	return untapStepRestrictedBy(c, g, g.activeUntapStepRestrictionsLocked(), false)
}

// UntapStepRestrictedCheckerLocked is UntapStepRestrictedLocked for a
// caller asking about MANY permanents at one instant: it gathers the
// board's untap-step restrictions once and answers each card against
// that one set.
//
// It exists because gathering is a walk of the battlefield, so asking
// UntapStepRestrictedLocked for every permanent is quadratic in the
// size of the board — and the view asks for every permanent on every
// frame (#1261). The checker is only good for as long as the lock the
// caller holds: a permanent entering or leaving afterwards is not in
// the set it gathered.
//
// Caller holds g.mu; it deliberately does not recompute layers.
func (g *Game) UntapStepRestrictedCheckerLocked() func(c *Card) bool {
	restrictions := g.activeUntapStepRestrictionsLocked()
	return func(c *Card) bool {
		return untapStepRestrictedBy(c, g, restrictions, false)
	}
}

// CantBecomeUntappedCheckerLocked is CantBecomeUntappedLocked for a
// caller asking about MANY permanents at one instant, as
// UntapStepRestrictedCheckerLocked is for the step (#1261). Caller holds
// g.mu; it deliberately does not recompute layers.
func (g *Game) CantBecomeUntappedCheckerLocked() func(c *Card) bool {
	restrictions := g.activeUntapStepRestrictionsLocked()
	return func(c *Card) bool {
		return g.CantBecomeUntappedHoldLocked(c) || untapStepRestrictedBy(c, g, restrictions, true)
	}
}

func (g *Game) consumeUntapSkipsLocked(activePlayer uuid.UUID) {
	if g.Battlefield == nil {
		return
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		out := c.NextUntapSkips[:0]
		for _, skip := range c.NextUntapSkips {
			if skip.While != nil {
				// A hold is not used up by a step (#1313); an
				// expired one is dropped here as well as by the
				// recompute sweep.
				if g.untapHoldLiveLocked(skip) {
					out = append(out, skip)
				}
				continue
			}
			if untapSkipKeyedTo(c, skip, activePlayer) {
				if skip.Extra > 0 {
					skip.Extra--
					out = append(out, skip)
				}
				continue
			}
			out = append(out, skip)
		}
		if len(out) == 0 {
			c.NextUntapSkips = nil
		} else {
			c.NextUntapSkips = out
		}
	}
}

// untapPermanentByIDLocked is untapPermanentLocked addressed by
// instance ID. Used by callers that chose their set of permanents up
// front and cannot hold pointers across the emits in between.
// Caller must hold g.mu in write mode.
func (g *Game) untapPermanentByIDLocked(cardID uuid.UUID) {
	if g.Battlefield == nil {
		return
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].InstanceID == cardID {
			g.untapPermanentLocked(&g.Battlefield.Cards[i])
			return
		}
	}
}

// activeUntapStepPermissionsLocked gathers the untap-step
// permissions that are live right now for `activePlayer`'s untap
// step. One walk of the battlefield plus one walk of every seat's
// emblem zone (CR 114.3, #1315) per untap step; the per-card oracle
// lookup is the same map hit the trigger harvester does, and the
// AppliesTo evaluation is one predicate per DECLARED permission, of
// which a whole board typically has zero.
//
// Caller must hold g.mu in write mode.
func (g *Game) activeUntapStepPermissionsLocked(activePlayer uuid.UUID) []boundUntapPermission {
	if CatalogUntapStepPermissions == nil {
		return nil
	}
	var out []boundUntapPermission
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			src := &g.Battlefield.Cards[i]
			// CatalogAbilityKey: "untap all permanents you control
			// during each other player's untap step" is a static
			// ability, and a Seedborn Muse that has lost all its
			// abilities grants nothing.
			oracle := catalogAbilityKeyOf(src)
			if oracle == "" {
				continue
			}
			for _, p := range CatalogUntapStepPermissions(oracle) {
				if p.AppliesTo == nil || p.Untaps == nil || !p.ActiveWhen.Active(*src) {
					continue
				}
				if !p.AppliesTo(g, src, activePlayer) {
					continue
				}
				out = append(out, boundUntapPermission{permission: p, source: src})
			}
		}
	}
	// CR 114.3: an emblem's abilities function in the command zone,
	// exactly like a battlefield permanent's — Teferi, Who Slows the
	// Sunset's emblem grants "untap all permanents you control during
	// each opponent's untap step" with no permanent on the
	// battlefield at all. Mirrors emblemContinuousEffectsLocked and
	// harvestFromEmblemsLocked, which do the same second walk for
	// statics and triggers.
	for _, p := range g.Seats {
		if p == nil || p.Emblems == nil {
			continue
		}
		for i := range p.Emblems.Cards {
			src := &p.Emblems.Cards[i]
			// CatalogKey, not CatalogAbilityKey: nothing in the game
			// can name an emblem to remove its abilities (emblem.go),
			// so there is no removal state to read.
			oracle := catalogKeyOf(src)
			if oracle == "" {
				continue
			}
			for _, perm := range CatalogUntapStepPermissions(oracle) {
				if perm.AppliesTo == nil || perm.Untaps == nil {
					continue
				}
				if !perm.AppliesTo(g, src, activePlayer) {
					continue
				}
				out = append(out, boundUntapPermission{permission: perm, source: src})
			}
		}
	}
	// CR 901.7: a face-up plane's static abilities function from the command
	// zone, so Horizon Boughs' "All permanents untap during each player's untap
	// step" adds its permanents like any source's.
	if g.Planechase != nil && g.PlanarFaceUp != nil {
		for i := range g.PlanarFaceUp.Cards {
			src := &g.PlanarFaceUp.Cards[i]
			oracle := catalogAbilityKeyOf(src)
			if oracle == "" {
				continue
			}
			for _, perm := range CatalogUntapStepPermissions(oracle) {
				if perm.AppliesTo == nil || perm.Untaps == nil {
					continue
				}
				if !perm.AppliesTo(g, src, activePlayer) {
					continue
				}
				out = append(out, boundUntapPermission{permission: perm, source: src})
			}
		}
	}
	return out
}

// untapStepSetLocked answers CR 502.3's question — which permanents
// untap during `activePlayer`'s untap step — as a list of instance
// IDs.
//
// The set is chosen UP FRONT and returned by ID rather than untapped
// in place, for two reasons that happen to agree. CR 502.3 untaps
// them simultaneously, so the set cannot depend on what has already
// untapped within the same step. And each untap emits, which runs
// listeners, which is not a walk you want to be holding pointers
// into g.Battlefield.Cards across — the same reason #529's mill
// chooses its cards before it moves any of them, and the reason the
// catalog's own b16UntapAllYouControlMatching snapshots first.
//
// Already-untapped permanents are filtered here as well as in the
// primitive: it keeps the permission predicates off the vast
// majority of the board on a turn where little is tapped, which is
// most turns.
//
// Caller must hold g.mu in write mode.
func (g *Game) untapStepSetLocked(activePlayer uuid.UUID) []uuid.UUID {
	if g.Battlefield == nil {
		return nil
	}
	permissions := g.activeUntapStepPermissionsLocked(activePlayer)
	restrictions := g.activeUntapStepRestrictionsLocked()
	var ids []uuid.UUID
	type counterClear struct {
		id   uuid.UUID
		kind string
	}
	var clears []counterClear
	type counterAdd struct {
		id   uuid.UUID
		kind string
		n    int
	}
	var adds []counterAdd
	defer func() {
		for _, ad := range adds {
			if cur := findBattlefieldCard(g, ad.id); cur != nil {
				_ = g.applyCounterLocked(ad.id, ad.kind, ad.n)
			}
		}
		// The counters come off after the set is chosen: removing one emits,
		// and the walk holds pointers into the battlefield.
		for _, cl := range clears {
			if cur := findBattlefieldCard(g, cl.id); cur != nil && cur.Counters[cl.kind] > 0 {
				_ = g.applyCounterLocked(cl.id, cl.kind, -cur.Counters[cl.kind])
			}
		}
	}()
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if !c.Tapped {
			continue
		}
		// CR 502.3: the active player's own permanents, always.
		if c.Controller == activePlayer {
			if untapStepRestrictedBy(c, g, restrictions, false) {
				for _, bound := range restrictions {
					if k := bound.restriction.ClearsCounter; k != "" && bound.restriction.Restricts(c, g, bound.source) {
						clears = append(clears, counterClear{c.InstanceID, k})
					}
					if k := bound.restriction.AddsCounter; k != "" && bound.restriction.Restricts(c, g, bound.source) {
						adds = append(adds, counterAdd{c.InstanceID, k, max(bound.restriction.AddsCounterN, 1)})
					}
				}
				continue
			}
			if g.untapStepSkipsLocked(c, activePlayer) {
				continue
			}
			ids = append(ids, c.InstanceID)
			continue
		}
		// A player-wide skip (#3995) holds whatever the reason for
		// untapping, as a player-keyed marker does: Blinding Beam's
		// "Creatures don't untap during target player's next untap
		// step" keeps a Seedborn Muse's creatures tapped too.
		if g.untapStepSkipsLocked(c, activePlayer) || untapStepRestrictedBy(c, g, restrictions, true) {
			continue
		}
		for _, bp := range permissions {
			if bp.permission.Untaps(g, bp.source, c) {
				ids = append(ids, c.InstanceID)
				break
			}
		}
	}
	return ids
}

// performUntapStepLocked is the untap step's turn-based action
// (CR 502.1-502.3): the active seat's permanents untap, plus whatever
// an UntapStepPermission adds. Summoning sickness is reset at the turn-
// began boundary in onTurnBeganLocked, not here: CR 302.6 keys it to
// the turn beginning, even when an effect skips or cancels untapping.
//
// The set is read off FRESH layers. The step-entry hook recomputes
// before it gets here, but this is the read that went wrong when it
// did not — cleanup's "until end of turn" sweep bumps the layer
// version and the cursor recurses straight into this step, so a
// Seedborn Muse whose "loses all abilities until end of turn" had
// just ended still read as silenced and untapped nothing, and the
// turn wrap's own bump (a "during your turn" static changes its
// answer there) went unread the same way. The recompute stays here
// too, next to the reads, so a caller that is not the hook gets it.
//
// THE STEP CAN PAUSE (ADR 0070, #826). CR 502.3's first sentence is a
// DETERMINATION — "the active player determines which permanents they
// control will untap" — and two printed families make it a real
// decision: a cap ("players can't untap more than one land during
// their untap steps") and an opt-out ("you may choose not to untap
// this during your untap step"). When one of them is live and actually
// binds, this function queues ONE prompt to the active player and
// returns true, having untapped NOTHING: CR 502.3 untaps them all
// simultaneously, so the determination finishes first and the whole
// set untaps in one loop from the prompt's continuation
// (finishUntapStepLocked). See untap_choice.go.
//
// The marker sweep stays eager: it is used up by the step that happened
// rather than by the permanents that untapped (ADR 0058 Decision 2), and
// re-running it after a pause would consume twice.
//
// Returns whether the step PAUSED. A paused step has not moved the
// cursor either; the caller must not advance it. See
// exitUntapStepLocked for the one place the step ends.
//
// Caller must hold g.mu in write mode.
func (g *Game) performUntapStepLocked(seat int) (paused bool) {
	if seat < 0 || seat >= len(g.Seats) || g.Seats[seat] == nil {
		return false
	}
	g.RecomputeLayersIfStaleLocked()
	activePlayer := g.Seats[seat].ID
	// CR 502.1, the FIRST of this step's three turn-based actions and
	// the one this function is not named after: phasing (#1199, ADR
	// 0084, phasing.go). Ahead of untapStepSetLocked, because a
	// permanent phasing in has to be in the untap set and one phasing
	// out has to be out of it.
	//
	// HERE RATHER THAN IN THE STEP-ENTRY ARM, for the reason this
	// file's contract gives about consumeUntapSkipsLocked: the step
	// can pause on CR 502.3's determination and its continuation
	// (finishUntapStepLocked) only untaps and exits, so everything
	// ahead of the pause runs exactly once. CR 502.1 is a turn-based
	// action of this step, not of the step entry, and moving it would
	// have to be re-reasoned the day a second pause is added.
	//
	// The layers are recomputed again afterwards: phasing changes what
	// is on the battlefield, so the untap-step permissions and
	// restrictions below (Seedborn Muse, Winter Orb) must be read off
	// a board that no longer has the phased-out permanents in it.
	g.performPhasingLocked(activePlayer)
	// CR 502.2 / 703.4b, the SECOND turn-based action of this step
	// (ADR 0132): the day/night check, straight after phasing and
	// ahead of the untap. Here for the reason phasing is: everything
	// ahead of the untap pause runs exactly once.
	g.dayNightTurnCheckLocked()
	g.RecomputeLayersIfStaleLocked()
	ids := g.untapStepSetLocked(activePlayer)
	// CR 805.4 (ADR 0248 §7): it is the team's untap step, so each
	// teammate's permanents untap too (their phasing first, as above).
	// The CR 502.3 determination below is asked of each active player
	// for the permanents they control (team_untap.go).
	for _, q := range g.activeTeammatesLocked() {
		g.performPhasingLocked(q.ID)
		g.RecomputeLayersIfStaleLocked()
		ids = appendNewIDs(ids, g.untapStepSetLocked(q.ID))
		g.consumeUntapSkipsLocked(q.ID)
		g.consumePlayerUntapSkipsLocked(q.ID)
		g.spendReturnsAtUntapLocked(q.ID)
	}
	// Markers are consumed for the actual step even when their card was
	// already upright and therefore absent from this set. Kept before any
	// emits so listeners cannot observe a half-used step.
	g.consumeUntapSkipsLocked(activePlayer)
	g.consumePlayerUntapSkipsLocked(activePlayer)
	// #6218: "during your next untap step, as you untap your permanents,
	// return this land to its owner's hand" (untap_return.go). Ahead of
	// any pause, so it happens exactly once; a returned permanent is no
	// longer on the battlefield and untaps nothing.
	g.spendReturnsAtUntapLocked(activePlayer)
	// #6218: Storage Matrix's type pick narrows the set before ADR
	// 0070's determination (untap_type_choice.go).
	// Under shared team turns each active player picks for the
	// permanents they control (askUntapTypeChoicesLocked).
	if g.askUntapTypeChoicesLocked(g.untapDeterminersLocked(activePlayer), ids) {
		return true
	}
	return g.determineUntapLocked(activePlayer, ids)
}

// untapAllForLocked untaps every battlefield card controlled by the
// given seat and clears their "entered this turn" markers. This is
// the SANDBOX untap-everything action behind the public UntapAll
// mutation — a player pressing a button, not a step happening — so
// it deliberately does not consult UntapStepPermission: nothing
// about one player's manual untap is "during an untap step".
//
// A negative or out-of-range seat is a no-op. Caller must hold g.mu.
func (g *Game) untapAllForLocked(seat int) {
	if seat < 0 || seat >= len(g.Seats) || g.Seats[seat] == nil {
		return
	}
	playerID := g.Seats[seat].ID
	if g.Battlefield == nil {
		return
	}
	var ids []uuid.UUID
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Controller != playerID {
			continue
		}
		g.Battlefield.Cards[i].SummonedThisTurn = false
		if g.Battlefield.Cards[i].Tapped {
			ids = append(ids, g.Battlefield.Cards[i].InstanceID)
		}
	}
	for _, id := range ids {
		g.untapPermanentByIDLocked(id)
	}
}
