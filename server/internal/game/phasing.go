package game

import (
	"slices"

	"github.com/google/uuid"
)

// phasing.go — CR 702.26, the permanent that is treated as though it
// does not exist. ADR 0084, #1199.
//
// # The shape, in one sentence
//
// A phased-out permanent is moved out of g.Battlefield.Cards and into
// g.PhasedOut.Cards, and NOTHING ELSE HAPPENS.
//
// That is the whole design, and both halves of the sentence carry
// weight.
//
// # Why it leaves the slice
//
// CR 702.26b: "Except for rules and effects that specifically mention
// phased-out permanents, a phased-out permanent is treated as though
// it does not exist. It can't affect or be affected by anything else
// in the game."
//
// "Anything else in the game" is a statement about every read of the
// battlefield, and this engine has 125 of them open-coded in
// internal/game, internal/legal, internal/protocol and internal/aiseat,
// another 189 in the card catalog, and 144 callers of eight
// near-identical single-card lookups. #1199 proposed one predicate at
// each walk. That is the right rule and the wrong mechanism at this
// scale: a walk that forgets to ask is a silent rules bug — a
// phased-out creature that still blocks, a Wrath that still kills it,
// a Lord that still counts it — and no test can notice the omission.
//
// A permanent that is not in the slice cannot be missed by a walk over
// the slice. Targeting, the layer pass, the trigger harvester, the SBA
// sweep, combat, the autotapper, the legal-move enumerator, the view
// builder and every bot heuristic are correct here with no edit and
// no knowledge of phasing at all. This is leave_game.go's argument for
// CR 800.4a ("leaving the game is not a zone change") and ADR 0036
// §12's argument against a reverse attachment index: a second place to
// ask is a second place to be wrong.
//
// # Why nothing else happens
//
// CR 702.26d: "The phasing event doesn't actually cause a permanent to
// change zones or control […] Zone-change triggers don't trigger when
// a permanent phases in or out. Tokens continue to exist on the
// battlefield while phased out. Counters and stickers remain on a
// permanent while it's phased out."
//
// So the two functions below call NEITHER MoveCard, NOR
// battlefieldExitLocked, NOR pruneChoicesAfterArrivalLocked, and emit
// NO EventZoneMove / EventLTB / EventETB. In particular
// Card.ObjectEpoch is untouched — the promise activation_tally.go has
// been making since S38, which is what keeps an exhaust ability spent
// across a phase cycle where a flicker refreshes it.
//
// MoveCard's battlefield-exit block is the negative image of this
// rule. Every field it clears — Tapped, NextUntapSkips, Counters,
// LostLastCounter, BattleX/Y, the combat targets, Goads,
// DamageMarked, RegenerationShields, AttachedTo, AttachedAt,
// BaseController, NamedTribe, ChosenColor, ChosenPlayer, ChosenName,
// ChosenSecondName, ChosenOption, ChosenNumber, Provenance, ClassLevel, Solved, ProtectorPlayerID,
// EnteredBattlefieldAt, SummonedThisTurn and the face-down state — is
// a field CR 702.26d says to keep. Reading that block is the clearest
// statement of why phasing must not travel through it.
//
// # What is NOT built (ADR 0084 Decision 8)
//
// CR 702.26e and 702.26f are the continuous-effect corners: a
// phased-out permanent is excluded from the SET of objects a resolved
// continuous effect affects, and a "for as long as" duration that
// tracks it ends because it can no longer see it. The slice move gives
// the common case for free — while the permanent is out of the
// battlefield slice the layer pass cannot see it, so it contributes
// nothing and receives nothing. The corner is the RETURN: a "gain
// control until end of turn" or a "+3/+3 until end of turn" whose
// object phases out keeps its ScopedEffect record and applies
// again if the permanent phases back in inside the duration. No
// catalogued card reaches it.

// ZonePhasedOut names the holding slice for phased-out permanents.
//
// IT IS A LABEL, NOT A ZONE IN THE CR 400 SENSE. Phasing is not a zone
// change (CR 702.26d) and a phased-out permanent is still on the
// battlefield as far as the rules are concerned. What the kind buys is
// that cloneZone, snapshotZone / restoreZone and the view's
// viewOfZone work on g.PhasedOut unchanged.
//
// findCardZoneLocked deliberately does not look here, so
// FindCardZoneForEffect answers nil for a phased-out permanent — the
// right answer to "where is this object" when the game is treating it
// as though there is no object. Nothing routes a card here through
// MoveCard, zoneFromRefLocked or executeZoneRouteLocked; the two
// functions in this file are the only writers.
const ZonePhasedOut ZoneKind = "phased_out"

// KeywordPhasing is CR 702.26's token, in the canonicalKeywords table
// (keywords.go) because this file is the consumer that honours it —
// the phase-OUT half of CR 502.1's turn-based action. The deck
// importer stamps it from Scryfall's keywords array like every other
// canonical token, so a printed-phasing permanent needs no catalog
// entry at all.
const KeywordPhasing = "phasing"

// phaseOutOptions carries the two riders a "phases out until …" card
// prints. The zero value is ordinary phasing: out now, in during the
// controller's next untap step (CR 502.1).
type phaseOutOptions struct {
	// LockedBy names an object whose presence on the battlefield is
	// the phase-out's duration — Oubliette's "phases out until this
	// enchantment leaves the battlefield", Out of Time's "phase out
	// until this enchantment leaves the battlefield".
	//
	// A permanent phased out this way does NOT phase in at its
	// controller's untap step. It phases in the moment the named
	// object stops being on the battlefield, which is
	// sweepPhaseInLocksLocked below. That is what the cards do: Out of
	// Time's whole point is that every creature comes back at once
	// when the last time counter is removed, mid-turn, not on
	// somebody's next untap step.
	//
	// A uuid rather than an ADR 0063 Duration because presence is the
	// condition and there is nothing else in the vocabulary to say.
	// A full Duration on every Card would have been ten fields for
	// one printed phrase.
	LockedBy uuid.UUID

	// TapOnPhaseIn is Oubliette's "Tap that creature as it phases in
	// this way". A rider on ONE phase-in, consumed as it fires.
	//
	// A bool on the card rather than a delayed trigger because the
	// phase-in it rides on is a turn-based action or a duration
	// ending — neither uses the stack (CR 702.26a), so there is
	// nothing for a trigger to sit on.
	TapOnPhaseIn bool

	// UntilPlaneswalk is Unyaro's "phase out until a player planeswalks"
	// (S8-07): off the untap step's clock, in as the next player
	// planeswalks (Card.PhaseInOnPlaneswalk).
	UntilPlaneswalk bool

	// UntilVisitRollBy and UntilVisitRollAtMost are Ferris Wheel's "phases
	// out until you roll a 3 or less while rolling to visit your
	// Attractions" (S9-03, dice_visit_phase.go): off the untap step's
	// clock, in when that player's roll to visit is at most the number.
	// Cause is the object whose effect it is: the phase-out event names it
	// (Event.CauseSource) and carries the permanent's object epoch
	// (Event.Amount), so "hasn't been phased out with this Attraction" reads
	// the game's log (CR 400.7: a new object of either never was).
	UntilVisitRollBy     uuid.UUID
	UntilVisitRollAtMost int
	Cause                *ObjectRef
}

// phaseOutSetLocked expands a list of named permanents into the full
// set that phases out with them, and says which of them phase out
// INDIRECTLY.
//
// CR 702.26g: "When a permanent phases out, any Auras, Equipment, or
// Fortifications attached to that permanent phase out at the same
// time. This alternate way of phasing out is known as phasing out
// 'indirectly'." It is transitive — an Equipment on the creature, and
// an Aura on that Equipment — so the walk is a worklist rather than
// one call to AttachmentsOf. ADR 0036 keeps one direction only and no
// reverse index, which is why each level costs a scan.
//
// CR 702.26h: "If an object would simultaneously phase out directly
// and indirectly, it just phases out indirectly." So the indirect mark
// is set whenever an object is REACHED through an attachment, even if
// it was also named — which is why the marking happens here, once for
// the whole batch, rather than per card at the call site.
//
// Returns the set in a stable order (named permanents in the order
// given, then each level of attachments in battlefield order) and the
// indirect marks. Caller must hold g.mu.
func (g *Game) phaseOutSetLocked(ids []uuid.UUID) (order []uuid.UUID, indirect map[uuid.UUID]bool) {
	if g.Battlefield == nil || len(ids) == 0 {
		return nil, nil
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	indirect = make(map[uuid.UUID]bool)
	var frontier []uuid.UUID
	for _, id := range ids {
		if id == uuid.Nil || seen[id] || findCardOnBattlefield(g, id) < 0 {
			continue
		}
		// #6201: "can't phase out" — it stays, and so do its
		// attachments, which would only have phased out with it.
		if g.cantPhaseOutLocked(id) {
			continue
		}
		seen[id] = true
		order = append(order, id)
		frontier = append(frontier, id)
	}
	// Breadth-first over the attachment tree. `seen` is both the
	// visited set and the result set, so a cycle (which the attach
	// rules forbid but the data model permits) terminates.
	for len(frontier) > 0 {
		var next []uuid.UUID
		for _, host := range frontier {
			for _, att := range g.AttachmentsOf(host) {
				// Set BEFORE the seen check: CR 702.26h applies to a
				// permanent that was named as well as attached.
				indirect[att] = true
				if seen[att] || g.cantPhaseOutLocked(att) {
					continue
				}
				seen[att] = true
				order = append(order, att)
				next = append(next, att)
			}
		}
		frontier = next
	}
	return order, indirect
}

// phaseOutLocked is the ONE way a permanent phases out.
//
// The set is chosen and expanded up front and the whole batch moves
// before anything is emitted, for the two reasons that agree:
// CR 702.26a's "This all happens simultaneously", and the reason
// untapStepSetLocked chooses its set up front — a move emits, an emit
// runs listeners, and a listener is not something to run while holding
// a *Card pointer into g.Battlefield.Cards.
//
// Returns nothing, unlike its twin below: every caller is an
// instruction rather than a question ("those permanents phase out"),
// and a permanent that was named but is no longer on the battlefield
// is silently skipped — CR 608.2b's per-slot existence re-check, which
// is not news to anybody. phaseInLocked has a return because its
// caller (sweepPhaseInLocksLocked) owes the SBA pass a "something
// happened" answer.
//
// Caller must hold g.mu in write mode.
func (g *Game) phaseOutLocked(source uuid.UUID, ids []uuid.UUID, opts phaseOutOptions) {
	if g.Battlefield == nil || g.PhasedOut == nil {
		return
	}
	order, indirect := g.phaseOutSetLocked(ids)
	if len(order) == 0 {
		return
	}
	// CR 608.2h, 702.26b: an ability already on the stack cannot see the
	// permanent any more, so it reads it as it last existed. The same
	// record a battlefield exit writes, for the whole set before any of it
	// moves, so a host still names what was attached to it. phaseInLocked
	// forgets it again.
	for _, id := range order {
		g.rememberDepartingPermanentLocked(id)
	}
	moved := make([]uuid.UUID, 0, len(order))
	for _, id := range order {
		idx := findCardOnBattlefield(g, id)
		if idx < 0 {
			continue
		}
		c := g.Battlefield.Cards[idx]
		// CR 603.10b: "whenever this phases out" looks back, so the
		// harvest reads the permanent as it was on the battlefield.
		if g.phasingOut == nil {
			g.phasingOut = make(map[uuid.UUID]Characteristic, len(order))
		}
		g.phasingOut[id] = c.Effective()
		// CR 702.26b's own last sentence: "A permanent that phases out
		// is removed from combat. (See rule 506.4.)"
		c.AttackingTarget = uuid.Nil
		c.ExertOnAttack = false
		c.EnlistOnAttack = uuid.Nil
		c.clearBlocking()
		g.forgetCombatRecordLocked(id)
		// CR 702.26a: it phases in during the untap step of the player
		// who controlled it WHEN IT PHASED OUT, which is not
		// necessarily Controller by then — CR 702.26f lets a
		// control-changing continuous effect expire while it is out.
		c.PhasedOutBy = c.Controller
		c.PhasedOutIndirect = indirect[id]
		c.PhaseInLockedBy = opts.LockedBy
		c.PhaseInOnPlaneswalk = opts.UntilPlaneswalk
		c.PhaseInOnVisitRollBy, c.PhaseInOnVisitRollAtMost = opts.UntilVisitRollBy, opts.UntilVisitRollAtMost
		// "Tap that CREATURE as it phases in": not the Auras and Equipment
		// that went with it (CR 702.26g).
		c.TapOnPhaseIn = opts.TapOnPhaseIn && !indirect[id]
		// The layer cache is a battlefield-only cache and this object
		// is leaving the battlefield SLICE. Nilled here rather than in
		// the listener for the reason the transform arm of
		// layerVersionBump gives: EmitEvent dispatches synchronously
		// and an earlier listener would otherwise read the stale
		// characteristic off the card it was just told about.
		//
		// NOT clearEffectiveCacheLocked, which also calls
		// restorePrintedSelf: a Clone that phases out is still a copy
		// (CR 707.2 copiable values are unaffected by status).
		c.effective = nil
		g.Battlefield.Cards = append(g.Battlefield.Cards[:idx], g.Battlefield.Cards[idx+1:]...)
		g.PhasedOut.Cards = append(g.PhasedOut.Cards, c)
		moved = append(moved, id)
	}
	// #1376: a planeswalker or battle that phases out is removed from
	// combat too, so the creatures attacking it attack nothing — and
	// keep attacking nothing if it phases back in this combat
	// (CR 506.4c). Its absence from the slice already stopped the
	// damage; this is what stops it resuming. After the move loop, so
	// an attacker phasing out in the same batch has already cleared
	// its own target.
	for _, id := range moved {
		g.removeAttackedFromCombatLocked(id)
	}
	defer func() { g.phasingOut = nil }()
	for _, id := range moved {
		ev := Event{
			Kind:   EventPhaseOut,
			Actor:  g.phasedOutControllerLocked(id),
			Source: source,
			CardID: id,
		}
		if opts.Cause != nil {
			// S9-03: the effect's object, and the permanent's epoch.
			cause := *opts.Cause
			ev.CauseSource = &cause
			if epoch, ok := g.permanentEpochLocked(id); ok {
				ev.Amount = epoch
			}
		}
		g.EmitEvent(ev)
	}
}

// phaseInLocked returns named phased-out permanents to the battlefield
// slice. Same batching contract as phaseOutLocked: move everything,
// then emit.
//
// Caller must hold g.mu in write mode.
func (g *Game) phaseInLocked(ids []uuid.UUID) []uuid.UUID {
	if g.PhasedOut == nil || g.Battlefield == nil || len(ids) == 0 {
		return nil
	}
	if g.permanentsCantPhaseInLocked() {
		return nil
	}
	moved := make([]uuid.UUID, 0, len(ids))
	actors := make(map[uuid.UUID]uuid.UUID, len(ids))
	for _, id := range ids {
		idx := -1
		for i := range g.PhasedOut.Cards {
			if g.PhasedOut.Cards[i].InstanceID == id {
				idx = i
				break
			}
		}
		if idx < 0 {
			continue
		}
		c := g.PhasedOut.Cards[idx]
		// "It can't phase in" (#5664) is said of this permanent, so it
		// stops every phase-in, whoever asks (CR 101.2).
		if g.phaseInBarredLocked(&c) {
			continue
		}
		c.PhasedOutBy = uuid.Nil
		c.PhasedOutIndirect = false
		c.PhaseInLockedBy = uuid.Nil
		c.PhaseInBarredBy, c.PhaseInBarredEpoch, c.PhaseInBarredFor = uuid.Nil, 0, uuid.Nil
		c.PhaseInBarredWhileTapped, c.PhaseInBarredWhileFaceUp = false, false
		c.PhaseInOnPlaneswalk = false
		c.PhaseInOnVisitRollBy, c.PhaseInOnVisitRollAtMost = uuid.Nil, 0
		c.PhaseInBarredThroughPlayer, c.PhaseInBarredThroughTurn = uuid.Nil, 0
		if c.TapOnPhaseIn {
			// Oubliette. Written directly rather than through
			// untapPermanentLocked's twin: this is not the CR 701.21a
			// keyword action performed ON a permanent, it is the state
			// the permanent phases in WITH, so nothing watching for
			// "becomes tapped" should hear it.
			c.Tapped = true
			c.TapOnPhaseIn = false
		}
		c.effective = nil
		g.PhasedOut.Cards = append(g.PhasedOut.Cards[:idx], g.PhasedOut.Cards[idx+1:]...)
		g.Battlefield.Cards = append(g.Battlefield.Cards, c)
		// The same object is back (CR 702.26d), so there is nothing "last
		// known" about it: every read is of the live permanent again.
		g.forgetPhasedOutRecordLocked(ObjectRef{ID: id, Epoch: c.ObjectEpoch})
		actors[id] = c.Controller
		moved = append(moved, id)
	}
	// CR 722.3c (ADR 0090): a permanent that "phases in prepared"
	// makes a fresh copy of its prepare spell. The designation itself
	// rode through the phase-out untouched (CR 702.26d), but the copy
	// did not: while the permanent was out it was treated as though it
	// did not exist, so the CR 704.5e sweep took the copy out of exile.
	for _, id := range moved {
		if c := findBattlefieldCard(g, id); c != nil && c.Prepared {
			g.createPrepareCopyLocked(*c)
		}
	}
	for _, id := range moved {
		g.EmitEvent(Event{
			Kind:   EventPhaseIn,
			Actor:  actors[id],
			CardID: id,
		})
	}
	return moved
}

// permanentsCantPhaseInLocked reports whether a permanent on the
// battlefield carries the PermanentsCantPhaseIn world rule ("Permanents
// can't phase in."), read off the layered view the way every
// restriction gate reads it. A phased-out source is not in the
// battlefield slice and stops nothing (CR 702.26b).
//
// Caller must hold g.mu.
func (g *Game) permanentsCantPhaseInLocked() bool {
	for i := range g.Battlefield.Cards {
		if Restricted(&g.Battlefield.Cards[i], PermanentsCantPhaseIn) {
			return true
		}
	}
	return false
}

// phasedOutControllerLocked reads the controller of a card that has
// just been moved into g.PhasedOut. Caller must hold g.mu.
func (g *Game) phasedOutControllerLocked(id uuid.UUID) uuid.UUID {
	if g.PhasedOut == nil {
		return uuid.Nil
	}
	for i := range g.PhasedOut.Cards {
		if g.PhasedOut.Cards[i].InstanceID == id {
			return g.PhasedOut.Cards[i].Controller
		}
	}
	return uuid.Nil
}

// forgetCombatRecordLocked drops the combat DECLARATIONS the engine
// holds against one object, for CR 506.4's "removed from combat".
//
// Deliberately not forgetPerObjectTurnStateLocked, which would also
// drop LoyaltyActivatedThisTurn: CR 702.26d says an effect that checks
// a phased-in permanent's history must not treat the phasing as having
// changed anything, and CR 606.3's "only one loyalty ability, only
// once each turn" is exactly such a history. A planeswalker that
// phased out after using its ability has still used it.
//
// Caller must hold g.mu.
func (g *Game) forgetCombatRecordLocked(cardID uuid.UUID) {
	delete(g.announcedAttacks, cardID)
	if len(g.announcedAttacks) == 0 {
		g.announcedAttacks = nil
	}
	g.forgetAttackDefenderLocked(cardID)
	// CR 702.22f: and its band.
	g.leaveBandLocked(cardID)
	delete(g.announcedBlocks, cardID)
	if len(g.announcedBlocks) == 0 {
		g.announcedBlocks = nil
	}
	delete(g.blockedAttackers, cardID)
	if len(g.blockedAttackers) == 0 {
		g.blockedAttackers = nil
	}
	delete(g.firstStrikeStepParticipants, cardID)
	if len(g.firstStrikeStepParticipants) == 0 {
		g.firstStrikeStepParticipants = nil
	}
	delete(g.lastStrikeStepParticipants, cardID)
	if len(g.lastStrikeStepParticipants) == 0 {
		g.lastStrikeStepParticipants = nil
	}
}

// performPhasingLocked is CR 502.1, the FIRST of the untap step's
// three turn-based actions:
//
//	"First, all phased-in permanents with phasing that the active
//	 player controls phase out, and all phased-out permanents that the
//	 active player controlled when they phased out phase in. This all
//	 happens simultaneously. This turn-based action doesn't use the
//	 stack."
//
// It runs at the top of performUntapStepLocked, ahead of the CR 302.6
// summoning-sickness clear and well ahead of untapStepSetLocked
// (CR 502.3) — a permanent phasing in has to be in the untap set and
// one phasing out has to be out of it.
//
// BOTH SETS ARE CHOSEN BEFORE EITHER IS APPLIED, which is what
// "simultaneously" costs: without it, an Aura phasing in onto a
// creature that is about to phase out would be dragged straight back
// out again in the same step.
//
// CR 702.26m — "If an effect causes a player to skip their untap step,
// the phasing event simply doesn't occur that turn" — falls out:
// performUntapStepLocked is not called for a skipped step, so neither
// is this.
//
// Caller must hold g.mu in write mode.
func (g *Game) performPhasingLocked(activePlayer uuid.UUID) {
	if activePlayer == uuid.Nil {
		return
	}
	var in []uuid.UUID
	if g.PhasedOut != nil {
		for i := range g.PhasedOut.Cards {
			c := &g.PhasedOut.Cards[i]
			// uuid.Nil: the player it phased out under has left the game
			// and their turn would have begun, so any player's untap step
			// is the one (CR 702.26n, releasePhasedOutOfDepartedLocked).
			if c.PhasedOutBy != activePlayer && c.PhasedOutBy != uuid.Nil {
				continue
			}
			// CR 702.26g: an attachment that phased out indirectly
			// "won't phase in by itself, but instead phases in along
			// with the permanent it's attached to". Collected below
			// with its host rather than here.
			if c.PhasedOutIndirect {
				continue
			}
			// The "phases out until ~ leaves the battlefield" family
			// is not on the untap step's clock at all; its phase-in is
			// sweepPhaseInLocksLocked.
			if c.PhaseInLockedBy != uuid.Nil || c.PhaseInOnPlaneswalk || c.PhaseInOnVisitRollBy != uuid.Nil {
				continue
			}
			// "It can't phase in for as long as you control ~"
			// (#5664). Left out here, before the set grows by its
			// attachments, so an Aura that phased out with it stays
			// out with it (CR 702.26g).
			if g.phaseInBarredLocked(c) {
				continue
			}
			in = append(in, c.InstanceID)
		}
		in = g.withIndirectlyPhasedAttachmentsLocked(in)
	}
	var out []uuid.UUID
	if g.Battlefield != nil {
		for i := range g.Battlefield.Cards {
			c := &g.Battlefield.Cards[i]
			if c.Controller != activePlayer {
				continue
			}
			// Effective(), so a granted phasing (Shimmer's "each land
			// of the chosen type has phasing", an Aura that grants it)
			// works exactly like a printed one and a permanent that
			// has lost all abilities stops phasing.
			if !HasKeyword(c, KeywordPhasing) {
				continue
			}
			out = append(out, c.InstanceID)
		}
	}
	g.phaseInLocked(in)
	g.phaseOutLocked(uuid.Nil, out, phaseOutOptions{})
}

// releasePhasedOutOfDepartedLocked is CR 702.26n: a permanent that
// phased out under a player who has since left the game "phases in during
// the next untap step after that player's next turn would have begun".
// Called as that turn would have begun. It makes the permanent due at
// whichever untap step comes next by clearing PhasedOutBy, which survives
// a skipped untap step and a restore.
//
// What comes back is the other players' own: the departed player's cards
// left with them (CR 702.26k), and their control effects ended.
//
// Caller must hold g.mu in write mode.
func (g *Game) releasePhasedOutOfDepartedLocked(playerID uuid.UUID) {
	if g.PhasedOut == nil {
		return
	}
	for i := range g.PhasedOut.Cards {
		if c := &g.PhasedOut.Cards[i]; c.PhasedOutBy == playerID {
			c.PhasedOutBy = uuid.Nil
		}
	}
}

// withIndirectlyPhasedAttachmentsLocked grows a phase-in set by the
// attachments that phased out with each of its members (CR 702.26g),
// transitively. The mirror of phaseOutSetLocked, over g.PhasedOut.
//
// Only INDIRECT attachments are collected: one that phased out on its
// own (Clever Concealment naming an Aura, say) is on its own clock and
// is already in the set if it belongs there.
//
// Caller must hold g.mu.
func (g *Game) withIndirectlyPhasedAttachmentsLocked(ids []uuid.UUID) []uuid.UUID {
	if g.PhasedOut == nil || len(ids) == 0 {
		return ids
	}
	seen := make(map[uuid.UUID]bool, len(ids))
	out := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	frontier := append([]uuid.UUID(nil), out...)
	for len(frontier) > 0 {
		var next []uuid.UUID
		for _, host := range frontier {
			for i := range g.PhasedOut.Cards {
				c := &g.PhasedOut.Cards[i]
				if !c.PhasedOutIndirect || seen[c.InstanceID] || !c.IsAttachedTo(host) {
					continue
				}
				seen[c.InstanceID] = true
				out = append(out, c.InstanceID)
				next = append(next, c.InstanceID)
			}
		}
		frontier = next
	}
	return out
}

// onBattlefieldOrPhasedOutLocked reports whether the permanent `id` has
// not left the battlefield, phased in or out (CR 702.26d). A permanent
// blinked out of exile comes back with a new instance ID, so it is not
// mistaken for the one that left.
//
// Caller must hold g.mu.
func (g *Game) onBattlefieldOrPhasedOutLocked(id uuid.UUID) bool {
	return findCardOnBattlefield(g, id) >= 0 || g.IsPhasedOutForEffect(id)
}

// sweepPhaseInLocksLocked phases in every permanent whose "until ~
// leaves the battlefield" duration has ended — Oubliette destroyed,
// Out of Time's last time counter removed.
//
// Called from the top of stateBasedActionsLocked, before the layer
// recompute and before attachmentSBALocked, so that an Aura phasing in
// onto a host that died while it was away is swept into its owner's
// graveyard in the same settling (CR 702.26i, CR 704.5m).
//
// It is NOT a state-based action: it is a CR 611.2b "for as long as"
// duration ending, and the SBA pass is simply the one place in the
// engine that runs after every action with the board settled. The
// distinction matters for CR 704.3, which is about applying SBAs to
// phased-out permanents — that stays true by construction, since a
// phased-out permanent is not in the battlefield slice the SBA pass
// walks.
//
// Returns whether anything phased in. Caller must hold g.mu.
func (g *Game) sweepPhaseInLocksLocked() bool {
	if g.PhasedOut == nil || len(g.PhasedOut.Cards) == 0 {
		return false
	}
	var ready []uuid.UUID
	for i := range g.PhasedOut.Cards {
		c := &g.PhasedOut.Cards[i]
		if c.PhaseInLockedBy == uuid.Nil {
			continue
		}
		// Phasing out is not leaving the battlefield (CR 702.26d), so an
		// Oubliette that is itself phased out has not let go.
		if g.onBattlefieldOrPhasedOutLocked(c.PhaseInLockedBy) {
			continue
		}
		ready = append(ready, c.InstanceID)
	}
	if len(ready) == 0 {
		return false
	}
	// The host's own attachments came out with it and come back with
	// it (CR 702.26g), whether or not they carry the lock themselves.
	return len(g.phaseInLocked(g.withIndirectlyPhasedAttachmentsLocked(ready))) > 0
}

// phaseInBarredLocked reports whether a phased-out permanent is under a
// "can't phase in for as long as you control ~" effect that still
// holds: the source is on the battlefield as the object the effect
// named (CR 400.7) and under the named player's control, or the source
// is a face-up planar card as that object ("for as long as ~ remains
// face up"). A source that
// has itself phased out is not on the battlefield slice, so the
// duration can no longer see it and ends (CR 702.26f).
//
// Caller must hold g.mu.
func (g *Game) phaseInBarredLocked(c *Card) bool {
	if c.PhaseInBarredThroughPlayer != uuid.Nil {
		// "Until the end of your next turn": barred until that player has
		// begun their turn N, and through that turn itself. After it, the
		// next player's untap step is on the ordinary clock again.
		n := g.turnsBegunForLocked(c.PhaseInBarredThroughPlayer)
		active := g.IsActiveTeamPlayerLocked(c.PhaseInBarredThroughPlayer)
		if n < c.PhaseInBarredThroughTurn || (n == c.PhaseInBarredThroughTurn && active) {
			return true
		}
	}
	if c.PhaseInBarredBy == uuid.Nil {
		return false
	}
	src, ok := g.battlefieldCardLocked(c.PhaseInBarredBy)
	if !ok {
		// "for as long as <this plane> remains face up" (The Doctor's
		// Childhood Barn): the source is a face-up planar card as the
		// object the effect named. Turned face down it is a new object
		// (CR 901.7a), so the bar ends. A planar card is never on the
		// battlefield, so the two sources cannot be confused.
		up, faceUp := g.faceUpPlanarCardLocked(c.PhaseInBarredBy)
		return faceUp && up.ObjectEpoch == c.PhaseInBarredEpoch
	}
	if src.ObjectEpoch != c.PhaseInBarredEpoch {
		return false
	}
	if c.PhaseInBarredWhileTapped {
		// #6095: "for as long as The Pandorica remains tapped".
		return src.Tapped
	}
	if c.PhaseInBarredWhileFaceUp {
		// S82 GAP12: "for as long as <this> remains face up", said by a
		// permanent.
		return !src.FaceDown
	}
	return src.Controller == c.PhaseInBarredFor
}

// sweepPhaseInBarsLocked ends every "can't phase in for as long as you
// control ~" effect whose condition has stopped holding, by clearing
// the record. Nothing phases in here: the permanent goes back on the
// untap step's clock (CR 502.1) and returns during the next untap step
// of the player it phased out under.
//
// The clearing is what makes the duration end for good (CR 611.2b): a
// Saga that is stolen and then taken back is controlled again, but the
// effect ended when control was lost. Called beside
// sweepPhaseInLocksLocked, from the pass that runs after every action
// with the board settled.
//
// Caller must hold g.mu in write mode.
func (g *Game) sweepPhaseInBarsLocked() {
	if g.PhasedOut == nil {
		return
	}
	for i := range g.PhasedOut.Cards {
		c := &g.PhasedOut.Cards[i]
		if (c.PhaseInBarredBy != uuid.Nil || c.PhaseInBarredThroughPlayer != uuid.Nil) && !g.phaseInBarredLocked(c) {
			c.PhaseInBarredBy, c.PhaseInBarredEpoch, c.PhaseInBarredFor = uuid.Nil, 0, uuid.Nil
			c.PhaseInBarredWhileTapped, c.PhaseInBarredWhileFaceUp = false, false
			c.PhaseInBarredThroughPlayer, c.PhaseInBarredThroughTurn = uuid.Nil, 0
		}
	}
}

// PhasedOutCardsForEffect is the read surface for the holding slice —
// the "rules and effects that specifically mention phased-out
// permanents" half of CR 702.26b. By value, like
// BattlefieldCardsForEffect.
//
// Caller must hold g.mu.
func (g *Game) PhasedOutCardsForEffect() []Card {
	if g.PhasedOut == nil {
		return nil
	}
	out := make([]Card, len(g.PhasedOut.Cards))
	copy(out, g.PhasedOut.Cards)
	return out
}

// IsPhasedOutForEffect reports whether the named object is currently
// phased out. Caller must hold g.mu.
func (g *Game) IsPhasedOutForEffect(cardID uuid.UUID) bool {
	if g.PhasedOut == nil {
		return false
	}
	for i := range g.PhasedOut.Cards {
		if g.PhasedOut.Cards[i].InstanceID == cardID {
			return true
		}
	}
	return false
}

// PhaseOutForEffect phases out the named permanents and everything
// attached to them (CR 702.26g), as a one-shot instruction — Teferi's
// Protection's "all permanents you control phase out", Vodalian
// Illusionist's "target creature phases out".
//
// A named permanent that is not on the battlefield is skipped, which
// is CR 608.2b's per-slot existence re-check for free. Caller must
// hold g.mu.
func (g *Game) PhaseOutForEffect(source uuid.UUID, ids ...uuid.UUID) error {
	g.phaseOutLocked(source, ids, phaseOutOptions{})
	return nil
}

// PhaseOutUntilLeavesForEffect is the "phases out until ~ leaves the
// battlefield" form (Oubliette, Out of Time). `until` is the object
// whose presence is the duration; `tapOnPhaseIn` is Oubliette's "Tap
// that creature as it phases in this way".
//
// Nothing phases out when `until` has already left the battlefield: the
// duration is over before it starts, and both cards' rulings say so.
//
// Caller must hold g.mu.
func (g *Game) PhaseOutUntilLeavesForEffect(source, until uuid.UUID, tapOnPhaseIn bool, ids ...uuid.UUID) error {
	if until == uuid.Nil {
		return ErrInvalidParam
	}
	if !g.onBattlefieldOrPhasedOutLocked(until) {
		return nil
	}
	g.phaseOutLocked(source, ids, phaseOutOptions{LockedBy: until, TapOnPhaseIn: tapOnPhaseIn})
	return nil
}

// CantPhaseInWhileControlledForEffect is "It can't phase in for as long
// as you control ~" (The Phasing of Zhalfir, #5664), said of permanents
// that have just phased out. `source` is the object whose control is
// the duration and `player` the "you" of the sentence.
//
// The duration never starts when `player` does not control `source` on
// the battlefield as this is called (CR 611.2b): nothing is recorded
// and the permanents phase in on the ordinary clock. An id that is not
// phased out is skipped. While the effect holds the permanent stays out
// through every untap step; once it ends the permanent phases in during
// the next untap step of the player it phased out under (CR 502.1), not
// at once.
//
// Caller must hold g.mu.
func (g *Game) CantPhaseInWhileControlledForEffect(source, player uuid.UUID, ids ...uuid.UUID) {
	src, ok := g.battlefieldCardLocked(source)
	if !ok || player == uuid.Nil || src.Controller != player || g.PhasedOut == nil {
		return
	}
	for i := range g.PhasedOut.Cards {
		c := &g.PhasedOut.Cards[i]
		for _, id := range ids {
			if c.InstanceID == id {
				c.PhaseInBarredBy, c.PhaseInBarredEpoch, c.PhaseInBarredFor = source, src.ObjectEpoch, player
			}
		}
	}
}

// CantPhaseInThroughYourNextTurnForEffect is "Until the end of your next
// turn, they can't phase in" (Teferi, Timeless Voyager's -8), said of
// permanents that have just phased out: they stay out through every untap
// step until `player`'s next turn is over (CR 502.1), then are back on the
// ordinary clock and phase in during the next untap step of the player they
// phased out under. An id that is not phased out is skipped.
//
// Caller must hold g.mu.
func (g *Game) CantPhaseInThroughYourNextTurnForEffect(player uuid.UUID, ids ...uuid.UUID) {
	if player == uuid.Nil || g.PhasedOut == nil {
		return
	}
	through := g.turnsBegunForLocked(player) + 1
	for i := range g.PhasedOut.Cards {
		c := &g.PhasedOut.Cards[i]
		for _, id := range ids {
			if c.InstanceID == id {
				c.PhaseInBarredThroughPlayer, c.PhaseInBarredThroughTurn = player, through
			}
		}
	}
}

// CantPhaseInWhileTappedForEffect is "It can't phase in for as long as ~
// remains tapped" (The Pandorica, #6095), said of permanents that have
// just phased out: CantPhaseInWhileControlledForEffect with the source's
// being tapped as the condition in place of its controller. The duration
// never starts when `source` is not a tapped permanent on the battlefield
// as this is called (CR 611.2b). An id that is not phased out is skipped.
// When it ends nothing phases in on the spot: the permanent is back on the
// ordinary clock (CR 502.1), which is why The Pandorica also prints the
// trigger that phases it in (PhaseInForEffect).
//
// Caller must hold g.mu.
func (g *Game) CantPhaseInWhileTappedForEffect(source uuid.UUID, ids ...uuid.UUID) {
	src, ok := g.battlefieldCardLocked(source)
	if !ok || !src.Tapped || g.PhasedOut == nil {
		return
	}
	for i := range g.PhasedOut.Cards {
		c := &g.PhasedOut.Cards[i]
		for _, id := range ids {
			if c.InstanceID == id {
				c.PhaseInBarredBy, c.PhaseInBarredEpoch, c.PhaseInBarredFor = source, src.ObjectEpoch, uuid.Nil
				c.PhaseInBarredWhileTapped, c.PhaseInBarredWhileFaceUp = true, false
			}
		}
	}
}

// CantPhaseInWhilePlaneFaceUpForEffect is "They can't phase in for as
// long as ~ remains face up" (The Doctor's Childhood Barn, S82 #5473),
// said of permanents that have just phased out: the PhaseInBarredBy bar
// with a face-up planar card as its source, holding while that card is
// face up as the same object (planeswalked away from, it is a new
// object, CR 901.7a). The duration never starts when `plane` is not face
// up as this is called (CR 611.2b). An id that is not phased out is
// skipped. When it ends nothing phases in on the spot: the permanent is
// back on the ordinary clock (CR 502.1), which is why the card also
// prints the trigger that phases it in (PhaseInForEffect).
//
// Caller must hold g.mu.
func (g *Game) CantPhaseInWhilePlaneFaceUpForEffect(plane uuid.UUID, ids ...uuid.UUID) {
	if g.PhasedOut == nil {
		return
	}
	up, ok := g.faceUpPlanarCardLocked(plane)
	if !ok {
		// S82 GAP12: the same row lent to a permanent (Polis the
		// Planeshifter) names the permanent: the bar holds while it
		// remains on the battlefield face up as the same object.
		src, onField := g.battlefieldCardLocked(plane)
		if !onField || src.FaceDown {
			return
		}
		for i := range g.PhasedOut.Cards {
			c := &g.PhasedOut.Cards[i]
			if slices.Contains(ids, c.InstanceID) {
				c.PhaseInBarredBy, c.PhaseInBarredEpoch, c.PhaseInBarredFor = plane, src.ObjectEpoch, uuid.Nil
				c.PhaseInBarredWhileTapped, c.PhaseInBarredWhileFaceUp = false, true
			}
		}
		return
	}
	for i := range g.PhasedOut.Cards {
		c := &g.PhasedOut.Cards[i]
		for _, id := range ids {
			if c.InstanceID == id {
				c.PhaseInBarredBy, c.PhaseInBarredEpoch, c.PhaseInBarredFor = plane, up.ObjectEpoch, uuid.Nil
				c.PhaseInBarredWhileTapped, c.PhaseInBarredWhileFaceUp = false, false
			}
		}
	}
}

// faceUpPlanarCardLocked is the face-up planar card with this instance
// ID, or ok false. Caller must hold g.mu.
func (g *Game) faceUpPlanarCardLocked(id uuid.UUID) (*Card, bool) {
	if g.PlanarFaceUp == nil || id == uuid.Nil {
		return nil, false
	}
	for i := range g.PlanarFaceUp.Cards {
		if g.PlanarFaceUp.Cards[i].InstanceID == id {
			return &g.PlanarFaceUp.Cards[i], true
		}
	}
	return nil, false
}

// PhaseInForEffect is "that permanent phases in" as an instruction (The
// Pandorica's trigger, #6095): each named phased-out permanent phases in,
// with whatever phased out indirectly with it (CR 702.26g). A bar whose
// condition has stopped holding is cleared first, so a bar that ended
// since the last settled board stops nothing; one that still holds, and
// the "permanents can't phase in" rule, still do (CR 101.2). An id that is
// not phased out is skipped. Returns the permanents that phased in.
//
// Caller must hold g.mu in write mode.
func (g *Game) PhaseInForEffect(ids ...uuid.UUID) []uuid.UUID {
	if g.PhasedOut == nil || len(ids) == 0 {
		return nil
	}
	g.sweepPhaseInBarsLocked()
	return g.phaseInLocked(g.withIndirectlyPhasedAttachmentsLocked(ids))
}
