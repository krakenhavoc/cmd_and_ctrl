package game

import "github.com/google/uuid"

// blockers.go models the declare-blockers turn-based action (#328).
//
// Background. Blocking in this engine is an ordinary priority-window
// action: runStepEntryHooksLocked has no StepDeclareBlockers case, so
// entering the step just grants priority to the active seat and lets
// it rotate. DeclareBlocker is a mutation a defending seat MAY send
// while that window is open. Nothing in the step machinery
// distinguishes "the defender chose not to block" from "the
// defender's client passed priority for them" — and per CR 509.1 the
// declaration is a turn-based action, not a response, so a
// legal-response predicate never sees it either.
//
// That is exactly how #328 happened: a defending player with
// auto-pass engaged had the window passed on their behalf and took
// eight unblocked damage with an untapped creature on the table.
//
// The fix keeps the rules right — declining to block is legal, and
// an explicit pass is how you decline — while guaranteeing a human
// sees the window. SeatOwesBlockDecision is the signal: "this seat is
// under attack and has a legal block available." The wire projection
// carries it to the client, which refuses to auto-pass while it
// holds. The server stays permissive, so no existing client, test, or
// bot is broken by a new rejection.
//
// #1279 added the piece this header used to say was missing: a
// COMPLETION POINT for each defending player's declaration
// (block_completion.go). "The defender chose not to block" and "the
// defender has not acted yet" are now two different states, and the
// signal below stops holding for a defender whose declaration is
// complete. #1501 finished the job: the step no longer grants anyone
// priority on entry while a defender is still declaring (CR 509.1 —
// the declaration comes first), and a block after a defender's
// declaration is complete is refused.

// BlockerEligible reports whether card b could be declared as a
// blocker by `seat` right now, ignoring which attacker it would be
// pointed at: b is a creature that seat controls, it is untapped
// (CR 509.1a), and it is not already blocking something — or, since
// #1706, it can block more attackers than it already does (High
// Ground, Palace Guard; BlockCapacity).
//
// Summoning sickness deliberately does NOT disqualify a blocker.
// CR 302.6 restricts attacking and {T} / {Q} abilities only — a
// creature that arrived this turn blocks perfectly well. This is not
// a hypothetical: in the #328 replay the defender's one creature was
// summoning sick, and treating that as "can't block" would have
// justified the very skip that lost them the life.
//
// nil is ineligible so callers can skip defensive nil checks.
func BlockerEligible(b *Card, seat uuid.UUID) bool {
	if b == nil {
		return false
	}
	if b.Controller != seat || !b.IsCreature() {
		return false
	}
	if b.Tapped {
		return false
	}
	return b.BlockingTarget == uuid.Nil || blockerHasRoom(b)
}

// SeatOwesBlockDecision reports whether the seat with the given
// player ID is currently facing a declare-blockers decision it has
// not been given the chance to make: the cursor is on
// declare_blockers, at least one creature is attacking that seat, and
// the seat controls at least one creature that could legally be
// declared as a blocker against at least one of those attackers
// (CR 509.1a / 509.1b, evasion included via CanBlockLocked).
//
// Deliberately NOT consumed by a block already declared. A defender
// who has assigned one blocker may still want to assign a second, so
// the answer stays true while any eligible creature remains — "stop
// once, then resume auto-passing" would slam the window shut on the
// first block, which is the same bug wearing a different hat.
//
// It IS consumed by the declaration being COMPLETE (#1279): once the
// defender has passed, sent finish_blocks, or had no legal block when
// the step began, the generator offers them nothing and the answer is
// false. Before #1279 a defender who had already declared was stopped
// again every time priority came back to them in the step.
//
// Returns false outside the declare_blockers step, for an unknown or
// eliminated seat, and for a seat with no legal block — in which case
// auto-passing the window costs the player nothing and is the right
// behaviour.
//
// Block COUNTS are folded in (#750, ADR 0045 addendum Decision 14).
// The signal asks the same option generator the legal-move enumerator
// asks — BlockOptionsLocked — so "this seat has a legal block" means
// the same thing to both, and to the verb that would accept it. A
// defender whose only untapped creature faces a lone menace attacker
// has no legal block and no longer owes a decision: the window can be
// auto-passed because there is nothing in it for them. This used to
// err deliberately toward stopping, because a per-pair check could
// not see a count; now it does not have to guess.
//
// Goes through ReadSnapshot rather than taking the read lock
// directly, because the layer refresh it needs is a WRITE (see
// RecomputeLayersIfStaleLocked) and ReadSnapshot owns the upgrade.
// Callers must not hold g.mu. Use seatOwesBlockDecisionLocked from
// inside an existing lock.
func (g *Game) SeatOwesBlockDecision(seat uuid.UUID) bool {
	var out bool
	g.ReadSnapshot(func() {
		out = g.seatOwesBlockDecisionLocked(seat)
	})
	return out
}

// seatOwesBlockDecisionLocked is SeatOwesBlockDecision without the
// lock. Layers must already be fresh — CanBlockLocked reads the effective
// characteristic, so flying granted by an anthem this turn has to be
// visible. Caller must hold g.mu (read or write).
func (g *Game) seatOwesBlockDecisionLocked(seat uuid.UUID) bool {
	if g.State != StateActive || g.Turn.Step != StepDeclareBlockers {
		return false
	}
	if seat == uuid.Nil {
		return false
	}
	// One legal block is all it takes, so the generator is asked to
	// stop at the first one it finds rather than build the whole
	// option set for an answer this throws away — it runs on every
	// snapshot, for every seat.
	//
	// S27's planeswalker and battle cases live inside the generator:
	// "attacking this seat" is the DEFENDING player of the attack, not
	// a bare id comparison, which is what kept a player under a full
	// planeswalker assault from being told they owed no block
	// decision.
	return len(g.blockOptionsLocked(seat, 1, 1)) > 0
}

// SeatsOwingBlockDecisionLocked returns the seat INDICES that owe a
// declare-blockers decision right now, in seat order. The wire
// projection ships indices rather than player IDs to match TurnView's
// existing ActiveSeat / PriorityHolder shape.
//
// Eliminated seats are skipped — they are not being attacked and have
// nothing to defend.
//
// Caller must hold g.mu (read or write) with fresh layers — this is
// the read surface protocol.ViewOfGame calls from inside its existing
// ReadSnapshot, which guarantees the freshness.
func (g *Game) SeatsOwingBlockDecisionLocked() []int {
	if g.Turn.Step != StepDeclareBlockers {
		return nil
	}
	var out []int
	for i, s := range g.Seats {
		if s == nil || s.Eliminated {
			continue
		}
		if g.seatOwesBlockDecisionLocked(s.ID) {
			out = append(out, i)
		}
	}
	return out
}

// --- the block declaration's lock-in (#830) -----------------------
//
// CR 509.1 makes declaring blockers ONE turn-based action, and
// CR 509.2a puts the triggers it produces on the stack when the
// declaration is complete — before anyone receives priority. This
// engine's DeclareBlocker is a per-pair verb the defender may send
// repeatedly while the declare-blockers window is open (see the file
// comment), and the sandbox's "Re-declare blocker" re-points a
// blocker from one attacker to another.
//
// So the verb only STAGES the pairing. Nothing is announced until
// the declaration is locked in, and since #1279 that is the moment the
// blocking player's declaration COMPLETES (block_completion.go): they
// pass priority, send finish_blocks, or the cursor leaves the step —
// AdvanceStep and PassPriority's wrap complete every pending defender
// first, so the lock-in always happens INSIDE declare_blockers. The
// lock-in still sits at the top of runStateChecksLocked as a belt; a
// pending defender's staged blocks wait for them. It no longer has a
// late block to announce: since #1501 the verb refuses a block from a
// defender whose declaration is complete (blocks_declared).
//
// commitBlockDeclarationLocked is the one place block-declaration
// triggers are harvested from: it emits the events, and the ordinary
// event harvester (triggers.go) does the rest. Before #830 the
// per-click EventBlock was the trigger-bearing event, so a blocker
// pointed at Cyberman Patrol and then re-pointed elsewhere left the
// Patrol's afflict trigger standing on an unblocked attacker.

// blockDeclarationPendingLocked reports whether the staged block
// declaration differs from what has already been announced — i.e.
// whether a lock-in would emit anything. Cheap battlefield scan;
// callers use it to avoid running a state-check pass for nothing.
//
// Caller must hold g.mu.
func (g *Game) blockDeclarationPendingLocked() bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.BlockingTarget == uuid.Nil || !g.blockAnnounceableLocked(c) {
			continue
		}
		for _, atk := range c.BlockedAttackers() {
			if !announcedPair(g.announcedBlocks[c.InstanceID], atk) {
				return true
			}
		}
	}
	return false
}

// announcedPair reports whether `atk` is among the attackers a
// blocker's EventBlock events have already named.
func announcedPair(announced []uuid.UUID, atk uuid.UUID) bool {
	for _, a := range announced {
		if a == atk {
			return true
		}
	}
	return false
}

// commitBlockDeclarationLocked locks the staged block declaration in:
// one EventBlock per (blocker, attacker) pair that has not been
// announced yet, then one EventBecomesBlocked per attacker that is
// newly blocked (CR 506.4 — an attacker is blocked once, however many
// creatures block it).
//
// Idempotent, and cheap when there is nothing to do, so it can sit at
// the top of runStateChecksLocked. Everything it emits lands in one
// event batch (nothing here opens a new one), which is what makes a
// whole declaration one occurrence for OncePerBatch — the same
// property DeclareAttacker relies on for Adeline (#854, ADR 0049).
//
// Both passes walk the battlefield in order, so the events of one
// declaration are deterministic and a replay reproduces them.
//
// Caller must hold g.mu in write mode.
func (g *Game) commitBlockDeclarationLocked() {
	if !g.blockDeclarationPendingLocked() {
		return
	}
	// There is no legality pass here any more (#750, ADR 0045
	// addendum Decision 13). The block COUNTS this used to close out
	// — menace's minimum, and the maxima #750's block rules add — are
	// refused by DeclareBlockers when the declaration is made, so
	// every block that reaches the lock-in is already legal and the
	// lock-in has nothing to undo. That ordering is the fix: reverting
	// here meant the defender was told a lone block on a menace
	// attacker was good and only found out otherwise when the arrow
	// vanished.
	//
	// ADR 0224, CR 702.22h: a blocker of one member of a band blocks
	// the whole band. Widened before the pairs are read, so the
	// band-mates are announced, and become blocked, with the rest.
	g.expandBandBlocksLocked()

	// Pass 1: the per-pair blocks. "Whenever this creature blocks"
	// (CR 509.3a) and "becomes blocked by a creature" read these, and
	// so does the public game log.
	type pairing struct {
		blocker  uuid.UUID
		attacker uuid.UUID
		actor    uuid.UUID
		// nth is the pair's 1-based place among the attackers its
		// blocker blocks (#1706) — EventBlock.Amount.
		nth int
	}
	var fresh []pairing
	announced := map[uuid.UUID][]uuid.UUID{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.BlockingTarget == uuid.Nil {
			continue
		}
		// #1279: only a COMPLETED declaration announces. A defender
		// still deciding keeps their staged blocks to themselves until
		// they finish, pass, or the step ends — the priority boundaries
		// the sandbox lets happen before that (a trick cast in the
		// step) are not the end of their declaration.
		if !g.blockAnnounceableLocked(c) {
			continue
		}
		// #1706: one pair per attacker the blocker blocks. A pair
		// already announced is not announced again; the blocker's
		// record becomes its whole set, so a one-attacker blocker
		// re-pointed after the lock-in announces its new pair exactly as
		// it did before #1706.
		atks := c.BlockedAttackers()
		prev := g.announcedBlocks[c.InstanceID]
		changed := false
		for n, atk := range atks {
			if announcedPair(prev, atk) {
				continue
			}
			changed = true
			fresh = append(fresh, pairing{blocker: c.InstanceID, attacker: atk, actor: c.Controller, nth: n + 1})
		}
		if changed {
			announced[c.InstanceID] = atks
		}
	}
	if g.announcedBlocks == nil {
		g.announcedBlocks = map[uuid.UUID][]uuid.UUID{}
	}
	for b, atks := range announced {
		g.announcedBlocks[b] = atks
	}
	for _, p := range fresh {
		g.noteCombatBlockLocked(p.blocker, p.attacker)
	}
	for _, p := range fresh {
		g.EmitEvent(Event{
			Kind:   EventBlock,
			Actor:  p.actor,
			Source: p.blocker,
			CardID: p.blocker,
			Target: p.attacker,
			Amount: p.nth,
		})
	}
	// Pass 2: the attackers that are now BLOCKED (CR 509.1h) — which
	// is also, exactly, the attackers that "become blocked" and get
	// an EventBecomesBlocked (CR 506.4). One record for both: an
	// attacker becomes blocked once, and stays blocked for the rest
	// of the combat however few creatures are still blocking it. An
	// attacker already in the set does not become blocked a second
	// time when another creature is added to its block.
	if g.blockedAttackers == nil {
		g.blockedAttackers = map[uuid.UUID]bool{}
	}
	var blocked []pairing
	for _, p := range fresh {
		if g.blockedAttackers[p.attacker] {
			continue
		}
		g.blockedAttackers[p.attacker] = true
		blocked = append(blocked, p)
	}
	for _, p := range blocked {
		g.EmitEvent(Event{
			Kind:   EventBecomesBlocked,
			Actor:  p.actor,
			Source: p.attacker,
			CardID: p.attacker,
			Target: p.attacker,
		})
	}
}

// clearBlockStateLocked forgets this combat's block declaration:
// what it announced, and which attackers it left blocked. Called from
// clearCombatLocked, alongside the BlockingTarget wipe they describe
// — next combat's identical pairing is a new declaration, announces
// again, and blocks again. Caller must hold g.mu.
func (g *Game) clearBlockStateLocked() {
	g.announcedBlocks = nil
	g.blockedAttackers = nil
	// #1279: and which defenders have completed it.
	g.blocksDeclared = nil
	g.blocksHeld = nil
	g.blockDeclarationClosed = false
}

// attackerBlockedLocked reports whether the attacker is blocked
// (CR 509.1h). The one reader of the blocked state outside the
// lock-in that writes it: the combat damage steps ask this, never the
// live blocker count, so a blocked attacker whose blockers have all
// died, been bounced or been removed from combat is still blocked and
// still assigns no damage to the player (CR 510.1c, #715).
//
// Caller must hold g.mu (read or write).
func (g *Game) attackerBlockedLocked(attacker uuid.UUID) bool {
	return g.blockedAttackers[attacker]
}

// UnblockedAttackerForEffect reports whether `id` is an UNBLOCKED
// ATTACKER right now — CR 509.1h's term, and the question ninjutsu's
// "Return an unblocked attacker you control to hand" cost asks
// (CR 702.49a, #1227). It and BlockedAttackerForEffect (#2026) are the
// exported readers of the blocked record; before it,
// `Game.blockedAttackers` was visible to the combat
// damage steps and to nothing in `internal/cards/effects`.
//
// Three facts, and all three are load-bearing:
//
//   - the permanent is ATTACKING (Card.AttackingTarget). A creature
//     removed from combat, or one whose combat has ended, is not —
//     both of those clear the field.
//   - the cursor is at the DECLARE BLOCKERS step or later in this
//     combat. "Unblocked" is not a property an attacker has before
//     blockers are declared; CR 509.1h decides it AS PART of that
//     declaration, which is why the Gatherer ruling on Ninja of the
//     Deep Hours says a ninjutsu ability can be activated only once
//     blockers have been declared. Without this clause every attacker
//     would read as unblocked in the declare-attackers step, because
//     the blocked record is empty until the block lock-in writes it.
//   - NOTHING is blocking it. That is two reads, not one: the blocked
//     RECORD (written by commitBlockDeclarationLocked, and the fact
//     that outlives a blocker which has since died, been bounced or
//     been removed from combat — CR 510.1c, #715), and a block that
//     is STAGED and not yet announced. The second matters because
//     DeclareBlocker only stages the pairing and the lock-in runs at
//     the next priority boundary (#830): between the defender's click
//     and that boundary the record is still empty, and an attacker
//     with a blocker already pointed at it must not read as unblocked.
//
// And a fourth, since #1279: in the declare-blockers step the
// attacker's DEFENDING PLAYER must have completed their declaration
// (block_completion.go). Before #1279 nothing marked the declaration
// complete, so an attacker at the top of the step — before the
// defender had clicked anything — read as unblocked, and ninjutsu was
// available a beat early. It now waits for the defender to finish,
// pass, or have no legal block at all. Under shared team turns that is
// the whole defending team (CR 805.10d, #9085).
//
// Caller must hold g.mu (read or write).
func (g *Game) UnblockedAttackerForEffect(id uuid.UUID) bool {
	if id == uuid.Nil || !g.blockersDeclaredStepLocked() {
		return false
	}
	c := findBattlefieldCard(g, id)
	if c == nil || c.AttackingTarget == uuid.Nil {
		return false
	}
	// #1279: and its defending player has DECLARED. Before they have,
	// the attacker is neither blocked nor unblocked.
	if !g.blockDeclarationCompleteForAttackerLocked(c) {
		return false
	}
	if g.attackerBlockedLocked(id) {
		return false
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].IsBlockingAttacker(id) {
			return false
		}
	}
	return true
}

// BlockedAttackerForEffect reports whether `id` is a BLOCKED creature
// right now (CR 509.1h): "target blocked creature" (Benalish
// Missionary, #2026). UnblockedAttackerForEffect's three facts with the
// last one turned round: the permanent is attacking, its defending
// player has declared blockers in this combat, and the blocked record
// names it — or a staged block points at it before the lock-in writes
// the record. The record outlives the blockers, so a creature whose
// blockers have all died, been bounced or been removed from combat is
// still blocked ("A creature remains blocked even if all the creatures
// blocking it are removed from combat"). Removing the attacker from
// combat clears its attack and so ends it.
//
// Caller must hold g.mu (read or write).
func (g *Game) BlockedAttackerForEffect(id uuid.UUID) bool {
	if id == uuid.Nil || !g.blockersDeclaredStepLocked() {
		return false
	}
	c := findBattlefieldCard(g, id)
	if c == nil || c.AttackingTarget == uuid.Nil {
		return false
	}
	if !g.blockDeclarationCompleteForAttackerLocked(c) {
		return false
	}
	if g.attackerBlockedLocked(id) {
		return true
	}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].IsBlockingAttacker(id) {
			return true
		}
	}
	return false
}

// blockersDeclaredStepLocked reports whether the cursor is at a step
// by which CR 509.1's declare-blockers turn-based action has happened
// — the declare-blockers step itself and the three combat steps after
// it. Every other step of the turn, combat's own first two included,
// answers false: there is no declaration yet, so no attacker is
// blocked OR unblocked.
//
// Caller must hold g.mu (read or write).
func (g *Game) blockersDeclaredStepLocked() bool {
	switch g.Turn.Step {
	case StepDeclareBlockers, StepFirstStrikeDamage, StepCombatDamage, StepLastStrikeDamage, StepEndCombat:
		return true
	}
	return false
}
