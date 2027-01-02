package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// hold_removal.go is #6596's Config.HoldInstantRemoval: instant removal
// kept for an opponent's turn.
//
// In 30 all-heuristic games the bot cast 92 instant creature-removal
// spells in its own first main phase with an empty stack, and in 72 of
// them it then did not attack the target's controller: Cyclonic Rift at
// Stonecoil Serpent, Lightning Bolt at Liesa, Swords to Plowshares at
// whatever priced highest. Only 20 were cast on an opponent's turn. An
// instant cast in the bot's own turn spends the mana it would hold up,
// and the card, before the opponents have shown what they will do.
//
// So an instant whose every pick is an opposing creature it removes waits
// while nothing of an opponent's is on the stack, unless one of these
// holds:
//
//   - the window is the end step before the bot's turn (ADR 0126 §5):
//     the mana untaps next, so the cast spends nothing the bot keeps;
//   - a pick is in combat against the bot: attacking it or one of its
//     permanents, or blocking one of its attackers;
//   - it is the bot's own turn before its attack, and removing the pick
//     opens that attack: the swing cant_block.go prices (swingAt) gains
//     more than opensAttackBar at the pick's controller when the pick
//     cannot block and what the removal hands over can
//     (opened_attack_return.go, #7631). That is the one reason to cast removal at sorcery
//     speed. Since #6767 (Config.OpensAttackOnEmptyStack) it holds only
//     with the stack empty: with the bot's own spell still on the stack,
//     priority comes back in the same main phase once it resolves (CR
//     117.3b, CR 500.2), and the attack is weighed on the board the
//     spell leaves. judged17's `judged-4871e3e6-1443-s2`: Abrade at a
//     3/3 Cazur in response to the bot's own Chaos Warp on Baneslayer
//     Angel, where the judge let the Warp resolve and kept Abrade.
//
// With an opponent's spell or ability on the stack the cast is not held:
// it may answer what is there. The bot's own trigger is no such reason.
// Since #6691 (stack_hold.go) only an item that targets the pick is.
// A flash creature, a sweep, a burn spell at a face and removal at a
// noncreature permanent are not held. Nor is anything in the bot's
// upkeep or draw step, where WaitForMain already holds it.
//
// A held cast is not the window's best move and no member of the turn
// plan (plan.go), so the mana goes to what the bot develops; it passes
// when nothing else clears the bar. Since #6770 (Config.HoldRemovalMana)
// it is a hold card for holdup.go, which keeps its mana open when that
// is worth more than what the mana develops. The card stays in hand, and
// the end step before the bot's turn casts it with whatever mana is left.

// holdsRemoval reports whether m is instant removal held for an
// opponent's turn (Config.HoldInstantRemoval).
func (p *Policy) holdsRemoval(st *state, m legal.Move) bool {
	return p.holdsRemovalUnless(st, m, st.inCombatWithMe)
}

// holdsRemovalUnless is holdsRemoval with fights saying which picks are in
// a combat with the bot that lets the removal go (hold_chip_attack.go).
func (p *Policy) holdsRemovalUnless(st *state, m legal.Move, fights func(id string) bool) bool {
	return p.holdsRemovalOpening(st, m, fights, true)
}

// holdsRemovalOpening is holdsRemovalUnless with opening saying whether the
// attack a pick's removal opens lets the cast go (opened_pick.go, #9038).
func (p *Policy) holdsRemovalOpening(st *state, m legal.Move, fights func(id string) bool, opening bool) bool {
	// #10061 (combat_over_release.go): a combat whose damage is dealt
	// lets nothing go.
	fights = p.liveCombat(st, fights)
	// #10335 (held_attacker_hold.go): nor does an attacker the bot's own
	// creature holds.
	fights = p.heldAttackerFights(st, fights)
	// #9467 (own_pick_hold.go): a pick of the bot's own lets nothing go.
	m = p.withoutOwnLosses(st, m)
	if p.turnGrantEnds(st, m) {
		// #8253 (turn_grant_hold.go): its grant ends before the turn the
		// hold waits for.
		return false
	}
	if p.timingLockVoidsHold(st, m) {
		// #10268 (timing_lock_hold.go): an opponent's Teferi, Time Raveler
		// shuts the window the hold waits for.
		return false
	}
	if p.untapHexproofLosesWindow(st, m) {
		// #10007 (hold_untap_hexproof.go): the pick's hexproof comes back
		// at its controller's untap, before the turn the hold waits for.
		return false
	}
	if p.signatureSpellLosesItsWindow(st, m) {
		// #8647 (signature_spell_rescue.go): the stack takes the
		// Oathbreaker it needs before that turn.
		return false
	}
	if p.discardedAtCleanup(st, m) && !p.cleanupSparesAnswer(st, m) {
		// #6969 (cleanup_release.go): the cleanup would discard it.
		return false
	}
	if p.savesFromLockedTurn(st, m) {
		// #6696 (locked_turn.go): it can't be cast in the turn it is
		// held for, and that turn's swing kills the bot.
		return false
	}
	if p.undoesExile(st, m) {
		// #9449 (undone_exiles.go): the exile it undoes is on the stack now.
		return false
	}
	if p.answersGraveyardKill(st, m) {
		// #6767 (stack_graveyard_kill.go): it kills the bot otherwise.
		return false
	}
	if p.releasesLethalAmp(st, m) {
		// #10135 (amp_lethal_release.go): its pick doubles the combat
		// damage that kills the bot.
		return false
	}
	if p.answersFiringPunisher(st, m) {
		// #8506 (cast_punisher_hold.go): its controller's casts this turn
		// hurt the bot before the window the hold waits for.
		return false
	}
	if p.answersReflectFight(st, m) {
		// #10060 (stack_fight_reflect.go): the fight on the stack reflects
		// damage at the bot before the window the hold waits for.
		return false
	}
	if p.keepsAnswer(st, m, fights) {
		// #6626 (keep_answers.go): the only answer, kept for a real threat.
		return true
	}
	if p.keepsCounter(st, m) {
		// #6657 (counter_threat.go): a counter kept for a spell worth it.
		return true
	}
	if p.holdsInstantSweep(st, m, fights) {
		// #9818 (sweep_hold.go): an instant sweep waits for the end step
		// before the bot's turn.
		return true
	}
	if !p.cfg.HoldInstantRemoval || m.Kind != legal.KindCast || st.beforeMyUntap || st.beforeMyMain {
		return false
	}
	cp := decode[castParams](m.Params)
	if !p.cfg.HoldRemovalThroughStack && st.opponentOnStack() {
		return false
	}
	card := st.castCard(cp)
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) {
		return false
	}
	targets := spellTargets(card, cp)
	if len(targets) == 0 {
		return false
	}
	opensAttack := opening && st.myTurn && attackAhead(st.step) && !(p.cfg.OpensAttackOnEmptyStack && st.stackBusy())
	for _, t := range targets {
		if t.Kind != "card" {
			return false
		}
		bc := st.bf[t.ID]
		if bc == nil || bc.Controller == st.me || !isCreature(bc) || !removalPick(card, cp, t) {
			return false
		}
		if fights(bc.InstanceID) {
			return false
		}
		if p.discountEndsWithCombat(m, card, bc) {
			// discounted_removal.go (#7627): it costs more after combat.
			return false
		}
		if st.tokenEngineLethal(p.cfg, bc) {
			// token_engine_lethal.go (#6719): it kills the bot next turn,
			// and a hold loses its mana to whatever develops more.
			return false
		}
		if st.readySweepFloor(p.cfg, bc) > 0 {
			// ready_sweep_removal.go (#9055): Magus of the Disk can fire
			// before the end step the hold waits for.
			return false
		}
		if st.duelOpeningDorkTempo(p.cfg, bc) > 0 {
			// duel_dork_kill.go (#8055): the mana it adds is spent in its
			// controller's next main phase, before the end step the hold
			// waits for.
			return false
		}
		if st.drawPunisherClock(p.cfg, bc) == 1 {
			// draw_punisher_lethal.go (#7633): nor this, for the same reason.
			return false
		}
		if st.seenDrainLethal(p.cfg, bc) {
			// seen_drain_lethal.go (#10034): its drains last round were the
			// bot's life, and the hold waits through the next round's.
			return false
		}
		if st.punisherKillPick(p.cfg, bc.InstanceID) {
			// punisher_kill_hold.go (#10146): its attack trigger kills the
			// bot when attackers are declared, before the window the hold
			// waits for.
			return false
		}
		if p.pickOutgrowsDamage(st, card, cp, t, bc) {
			// outgrow_hold.go (#8065): a land or a team pump grows it out
			// of the damage before the window the hold waits for.
			return false
		}
		if st.landfallTeamAhead(p.cfg, bc) {
			// landfall_team_hold.go (#10381): its controller's land drop
			// grows the board before the window the hold waits for.
			return false
		}
		if p.cfg.ReleaseMarkedKills && killsOnlyWithMarked(card, cp, t, bc) {
			// marked_damage.go (#6771): the kill ends at cleanup.
			return false
		}
		if p.cfg.HoldRemovalThroughStack && st.stackReleasesHeldRemoval(p.cfg, card, bc.InstanceID) {
			// The stack item would do something to or with the pick:
			// remove it now, before it resolves (stack_hold.go). A
			// trigger's counter on it is no reason (stack_counter_trigger.go).
			return false
		}
		if opensAttack && p.removalOpens(st, card, cp, t, bc) > p.opensAttackBar() {
			return false
		}
	}
	return true
}

// stackBusy reports whether anything, the bot's own or an opponent's,
// is on the stack.
func (st *state) stackBusy() bool {
	return len(st.view.StackItems) > 0 || len(st.view.Stack.Cards) > 0
}

// opponentOnStack reports whether anything on the stack is an opponent's:
// a spell or ability the removal may answer. The bot's own triggers are
// no reason to cast it.
func (st *state) opponentOnStack() bool {
	for i := range st.view.StackItems {
		if st.view.StackItems[i].Controller != st.me {
			return true
		}
	}
	for i := range st.view.Stack.Cards {
		if st.view.Stack.Cards[i].Controller != st.me {
			return true
		}
	}
	return false
}

// removalPick reports whether pick t of a cast removes the creature it
// picks: its statement declares "remove" and nothing that helps the
// pick (own_removal.go), or its entry deals damage to it or exiles it.
func removalPick(c *protocol.CardView, cp castParams, t targetRef) bool {
	if e := castEntryFor(c, cp, t); e != nil && (e.Damage > 0 || e.DamageIsX || e.Exiles) {
		return true
	}
	return removesOwn(castStatementPurpose(c, cp, t))
}

// opensAttackBar is what the swing a held removal's pick opens must be
// worth for the bot to cast it now (#6719): Config.HoldOpensAttackMin,
// or PassThreshold with it unset, as #6596 had it. In #3615 round 9 two
// 1/1 Pests into a seat on 47 (0.60) released Cyclonic Rift at Lyra
// Dawnbringer, and a 2/2 commander into a seat on 41 released it at a
// Benevolent Hydra in answer to the bot's own Vandalblast; the blind
// judge kept the Rift both times.
//
// The gain is one swing's total less another's, so a gain of exactly the
// bar can come out a rounding error above it: 1.2 + 1.5 - 1.2 is
// 1.5000000000000002, and five damage released Beast Within where the
// same five damage into an emptier board did not
// (judged-94db6771-1170-s0). With Config.OpensAttackBarExact (#7631) the
// bar is raised by planEpsilon, so equal is equal whatever the order of
// the sums.
func (p *Policy) opensAttackBar() float64 {
	if p.cfg.HoldOpensAttackMin > 0 {
		if p.cfg.OpensAttackBarExact {
			return p.cfg.HoldOpensAttackMin + planEpsilon
		}
		return p.cfg.HoldOpensAttackMin
	}
	return p.cfg.PassThreshold
}

// attackAhead reports whether a step of the bot's own turn comes before
// its attackers are declared.
func attackAhead(step string) bool {
	switch step {
	case "precombat_main", "begin_combat":
		return true
	}
	return false
}
