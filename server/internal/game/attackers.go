package game

import (
	"slices"

	"github.com/google/uuid"
)

// attackers.go — the attack declaration's lock-in (#859).
//
// CR 508.1 makes declaring attackers ONE turn-based action, and
// CR 508.2 gives the active player priority afterwards — the boundary
// at which the triggers the declaration produced go on the stack.
// This engine's DeclareAttacker is a per-creature verb the client
// sends once per click while the declare-attackers window is open,
// and the sandbox's "Re-declare attacker" re-points an already
// declared attacker at a different defending player, planeswalker or
// battle before the declaration is finished.
//
// So the verb only STAGES the attack on Card.AttackingTarget.
// Nothing is announced until the declaration is locked in, which is
// the first point at which play moves on inside the step:
//
//   - runStateChecksLocked, the engine's "a player would receive
//     priority" boundary (a trick cast in the step, a resolution), and
//   - the two places the cursor can leave the step — AdvanceStep and
//     PassPriority's wrap — which call runStateChecksLocked themselves
//     when a declaration is still staged, so the lock-in always
//     happens INSIDE declare_attackers and never a step late.
//
// Under shared team turns the first of these waits until both players on
// the active team have declared (team_attack_declaration.go, #9339).
//
// A staged attacker that leaves the battlefield locks the declaration in
// just before it goes (#9439, announceAttackBeforeExitLocked), so it is
// still there for everything that reads an attacker. Not under shared team
// turns, where that would end the attack before the teammate declares.
//
// commitAttackDeclarationLocked is the one place attack-declaration
// triggers are harvested from: it emits the events, and the ordinary
// kind-keyed event harvester (triggers.go) does the rest. This is the
// attack-side twin of #830's commitBlockDeclarationLocked, and it is
// here for the same reason: before #859 the per-click EventAttack was
// the trigger-bearing event, so a creature declared against player A
// and then re-pointed at player B kept naming A — every "attacks
// <player>" reader, and every trigger CONDITION gated on the defender
// (Curse of Opulence's enchanted player, Breena's "one of your
// opponents", the "attacked a player" tests a planeswalker re-point
// flips), saw the defender the attacker had already left.
//
// One difference from the block side, and it is CR 508.1's: a
// creature is declared as an attacker ONCE. announcedAttacks is keyed
// on PRESENCE, not on the defender it named, so an attacker that has
// been announced is never announced again this combat however often
// it is re-pointed afterwards — exactly the "one EventAttack per
// declared attacker" contract Adeline and every other OncePerBatch
// attack payoff is built on. EventBlock, which is per (blocker,
// attacker) PAIR, compares the pairing instead.

// attackDeclarationPendingLocked reports whether any creature is
// staged as an attacker without having been announced yet — i.e.
// whether a lock-in would emit anything. Cheap battlefield scan;
// callers use it to avoid running a state-check pass for nothing.
//
// Caller must hold g.mu.
func (g *Game) attackDeclarationPendingLocked() bool {
	if g.Battlefield == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.AttackingTarget == uuid.Nil {
			continue
		}
		if !g.announcedAttacks[c.InstanceID] {
			return true
		}
	}
	return false
}

// commitAttackDeclarationLocked locks the staged attack declaration
// in: one EventAttack per creature that is attacking and has not been
// announced yet, carrying the defender it is attacking NOW.
//
// Idempotent, and cheap when there is nothing to do, so it can sit at
// the top of runStateChecksLocked. Everything it emits lands in one
// event batch (nothing here opens a new one), which is what makes a
// whole declaration one occurrence for OncePerBatch — the property
// Adeline's one batch of Humans depends on (#854, ADR 0049).
//
// The battlefield is walked in order, so the events of one
// declaration are deterministic and a replay reproduces them.
//
// Caller must hold g.mu in write mode.
func (g *Game) commitAttackDeclarationLocked() {
	if !g.attackDeclarationPendingLocked() {
		return
	}
	// #4154: a declaration another player is choosing is locked in once
	// both halves are done, never midway (declaration_control.go). One
	// whose declarer left is taken back first.
	g.settleOrphanedHandoffLocked()
	if !g.attackDeclarationPendingLocked() {
		return
	}
	if g.attackHandoffOpenLocked() {
		return
	}
	// CR 805.10b (#9339): a team's combined attack is announced once both
	// players have declared (team_attack_declaration.go).
	if g.teamAttackOpenLocked() {
		g.RecomputeLayersIfStaleLocked()
		if g.attackDeclarationHeldLocked() {
			return
		}
		// #9438: the pass that handed the declaration on was not a pass
		// over the declared attack (CR 508.2).
		g.restartPassSuccessionLocked()
	}
	// Collect by value first: EmitEvent harvests triggers, whose
	// Build functions can reallocate the battlefield slice out from
	// under a *Card.
	type declaration struct {
		attacker   uuid.UUID
		controller uuid.UUID
		defender   uuid.UUID
		exert      bool
		enlist     uuid.UUID
	}
	var fresh []declaration
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.AttackingTarget == uuid.Nil || g.announcedAttacks[c.InstanceID] {
			continue
		}
		fresh = append(fresh, declaration{
			attacker:   c.InstanceID,
			controller: c.Controller,
			defender:   c.AttackingTarget,
			exert:      c.ExertOnAttack,
			enlist:     c.EnlistOnAttack,
		})
		// The staged choice is spent here: once the declaration is
		// locked in, the exert is paid, like the tap.
		c.ExertOnAttack = false
		c.EnlistOnAttack = uuid.Nil
	}
	for _, d := range fresh {
		g.noteAttackAnnouncedLocked(d.attacker)
	}
	// #6219: a masked attacker the declaration tapped (CR 508.1f) is
	// turned face up as it becomes tapped (Illusionary Mask,
	// illusionary_mask.go). Here, as the declaration is locked in, and not
	// at staging, which a player may still take back.
	for _, d := range fresh {
		if c := findBattlefieldCard(g, d.attacker); c != nil && c.Tapped {
			g.unmaskLocked(d.attacker)
		}
	}
	// ADR 0130 §2 (owner decision 2): the optional costs to attack the
	// player chose (CR 508.1g) are paid now (CR 508.1j), before the
	// creatures become attacking creatures (CR 508.1k) and in the same
	// event batch as the EventAttacks below, so the triggers the exerts
	// cause are harvested with the attack triggers (CR 508.1m) and go
	// on the stack together at CR 508.2, before blockers. The exert is
	// keyed to the attacking player, the declaration's controller.
	for _, d := range fresh {
		if d.exert {
			g.exertLocked(d.attacker, d.controller, d.defender)
		}
	}
	// #5658: enlist is an optional cost to attack too (CR 702.154b),
	// paid here for the same reason: the enlisted creature is tapped
	// and EventEnlist joins the batch ahead of the EventAttacks.
	for _, d := range fresh {
		if d.enlist != uuid.Nil {
			g.payEnlistLocked(d.attacker, d.controller, d.enlist)
		}
	}
	for _, d := range fresh {
		g.EmitEvent(Event{
			Kind:   EventAttack,
			Actor:  d.controller,
			CardID: d.attacker,
			Target: d.defender,
		})
	}
	// #3621 / CR 508.1: the declaration is announced, so it is over —
	// the triggers it produced are on the stack and a creature declared
	// now would be announced on its own, late. Close it the way the
	// active player's pass does (attackCheckpointLocked), with the one
	// exception that the checkpoint keeps: a CR 508.1d requirement a
	// free addition could still obey leaves it OPEN, because that pass
	// is refused until the requirement is met and a closed declaration
	// would refuse the very attack that meets it.
	_ = g.attackCheckpointLocked()
}

// announceAttackBeforeExitLocked locks the staged attack in as `cardID`, or
// a permanent leaving with it, is about to leave the battlefield while
// staged as an attacker (#9439). It was declared, so it attacked
// (CR 508.3a), though nothing else has reached the lock-in yet.
//
// Not while a cost to attack is being paid: a creature sacrificed for that
// is gone before the chosen creatures become attacking creatures
// (CR 508.1j-k), and the declaration isn't finished. A chosen attack's open
// halves are held back by the lock-in itself (#4154).
//
// Caller must hold g.mu in write mode.
func (g *Game) announceAttackBeforeExitLocked(cardID uuid.UUID) {
	if g.Turn.Step != StepDeclareAttackers || g.payingAttackCost || g.sharedTeamLocked() ||
		!g.playerInGameLocked(g.activeSeatIDLocked()) {
		return
	}
	staged := func(id uuid.UUID) bool {
		c := findBattlefieldCard(g, id)
		return c != nil && c.AttackingTarget != uuid.Nil && !g.announcedAttacks[id]
	}
	if staged(cardID) || slices.ContainsFunc(g.simultaneousExit, func(c Card) bool { return staged(c.InstanceID) }) {
		g.commitAttackDeclarationLocked()
	}
}

// noteAttackAnnouncedLocked records that `id` has had its one
// EventAttack for this combat, so no later lock-in announces it
// again.
//
// It is also how a permanent that was PUT onto the battlefield
// attacking is kept out of the declaration entirely (CR 506.3c): such
// a permanent was never DECLARED as an attacker, so it fires no
// "whenever ~ attacks" trigger and nothing that watches attack
// declarations sees it. Marking it here is what stops the
// battlefield scan above from mistaking its AttackingTarget for a
// staged declaration. Nobody reaches it for that reason directly:
// stampEntryAttackerLocked below is the one door, shared by both
// battlefield-entry paths, and it is what CreateTokensAttackingForEffect
// (a token created attacking) and ZoneEntryOptions.Attacking (a card
// put onto the battlefield attacking — ninjutsu) both arrive through.
//
// Caller must hold g.mu.
func (g *Game) noteAttackAnnouncedLocked(id uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	if g.announcedAttacks == nil {
		g.announcedAttacks = map[uuid.UUID]bool{}
	}
	g.announcedAttacks[id] = true
	// CR 508.8: a declared attacker and a creature put onto the
	// battlefield attacking both keep the declare blockers and combat
	// damage steps in the turn (stepExistsLocked).
	g.combatHadAttackers = true
}

// clearAttackAnnouncementsLocked forgets this combat's announcements.
// Called from clearCombatLocked, alongside the AttackingTarget wipe
// they describe: next combat's declaration is a new declaration and
// announces again. Caller must hold g.mu.
func (g *Game) clearAttackAnnouncementsLocked() {
	g.announcedAttacks = nil
	// #1571: and the CR 508.1d checkpoint — next combat's declaration
	// is judged afresh.
	g.attacksDeclared = false
	// #2899: and CR 508.8's record of whether anything attacked.
	g.combatHadAttackers = false
	// #1364: the last-known defending players describe this combat's
	// attacks too.
	g.attackDefenders = nil
	// ADR 0224: and the bands this combat's attacks were declared in.
	g.attackBands = nil
	// #4154: and a chosen declaration's handoff (declaration_control.go).
	g.AttackHandoff = nil
	// #6098: and the record of what had to attack.
	g.hadToAttack = nil
}

// canEnterAttackingLocked reports whether a permanent that has just landed
// is one that can be put into combat attacking. A token that is not a creature
// cannot (CR 506.3a): the Food made beside two attacking Humans. One that is
// not a creature by its own type line is asked again once the layers have seen
// it: a Food under March of the Machines is a creature as it enters.
//
// A card is not asked. Kaito, Bane of Nightmares is a creature while he has
// loyalty counters, and those are put on after this point.
//
// Caller must hold g.mu.
func (g *Game) canEnterAttackingLocked(c *Card) bool {
	if !c.IsToken() || c.IsCreature() {
		return true
	}
	g.RecomputeLayersIfStaleLocked()
	return c.IsCreature()
}

// stampEntryAttackerLocked makes a permanent that has just landed on
// the battlefield an ATTACKER without declaring it one (CR 506.3c) —
// "put onto the battlefield tapped and attacking". `defender` is the
// player, planeswalker or battle it attacks: ninjutsu hands it the
// attack the returned creature was making (CR 702.49a), Parhelion II
// hands it the player its Angels are created attacking.
//
// ONE function for both battlefield-entry doors, reached from the
// shared tail of each, so a card put onto the battlefield attacking
// and a token created attacking cannot disagree about what that
// means. The three things it does are the whole of the rule:
//
//   - stamp Card.AttackingTarget, which is what the combat damage
//     steps build their attacker set from;
//   - mark the permanent announced (noteAttackAnnouncedLocked), which
//     is CR 506.3c itself — it was never DECLARED as an attacker, so
//     the lock-in must not announce it, no "whenever ~ attacks"
//     trigger fires and nothing watching attack declarations sees it;
//   - drop the layer cache, because "is this creature attacking" just
//     became true for a permanent no EventAttack will ever name. That
//     is #1218's fourth exit and it was missing on the token door:
//     the three call sites the EventAttack arm could not reach were a
//     control change, combat ending and — this one — an entry.
//
// A `defender` that is no longer attackable (an eliminated seat, a
// planeswalker that died while the entry was paused on a CR 616
// prompt) leaves the permanent on the battlefield NOT attacking rather
// than erroring: the effect that asked for it has already resolved,
// and the body is the part of it that can still be delivered. That is
// CreateTokensAttackingForEffect's posture, said once for both doors.
// The same goes for a token that is not a creature
// (canEnterAttackingLocked).
//
// A permanent whose controller is not an attacking player is the same
// (CR 506.3b): Andúril on an opponent's legendary creature makes its
// controller two Spirits that aren't attacking, and attacking tokens
// Crafty Cutpurse takes arrive tapped but not attacking.
//
// That case CLEARS the field rather than leaving it, which matters on
// the token door alone: a token is minted with its AttackingTarget
// already stamped, so bailing out quietly would leave it attacking a
// defender nobody can be attacking AND unmarked, and the next lock-in
// would mistake it for a staged declaration and hand it an attack
// trigger. A card arrives with the field already clear (the exit wipes
// it, zone.go), so for every other caller this write is a no-op.
//
// Caller must hold g.mu.
func (g *Game) stampEntryAttackerLocked(id, defender uuid.UUID) {
	if id == uuid.Nil {
		return
	}
	c := findBattlefieldCard(g, id)
	if c == nil {
		return
	}
	if defender == uuid.Nil || g.classifyAttackTargetLocked(defender) == AttackTargetNone ||
		!g.IsActiveTeamPlayerLocked(c.Controller) || !g.canEnterAttackingLocked(c) {
		g.setAttackTargetLocked(c, uuid.Nil)
		return
	}
	g.setAttackTargetLocked(c, defender)
	g.noteAttackAnnouncedLocked(id)
	g.invalidateLayersForAttackChangeLocked()
}
