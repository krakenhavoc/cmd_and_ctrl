package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sweep_hold.go is #9818's Config.SweepWaitsForMyUntap: an instant-speed
// sweep waits for the end step before the bot's turn.
//
// look18 (seed 1018106, turn 5) saw esper-control overload Cyclonic Rift
// in its own first main phase, tapping all five lands: it bounced 13
// cheap permanents, most of them cast again the next turn, and
// Counterspell, Murder and Mortify went uncast that round. bot285 saw the
// same of Evacuation on 3 of its 3 casts. HoldInstantRemoval
// (hold_removal.go, #6596) holds only removal with a pick, and a sweep
// names none.
//
// A player holds such a sweep for the end step of the seat before them.
// Mana left untapped is still there then (CR 502.3), so the sweep costs
// nothing it would not cost now. It takes what the opponents cast in
// their turns as well, no opponent has a main phase to cast again what it
// bounced before the bot untaps, and the mana stays open meanwhile for
// the counterspell or removal in hand (holdup.go keeps it as a hold card).
//
// So an instant whose declared sweep removes an opposing permanent, cast
// with no target, is held unless:
//
//   - the window is the end step before the bot's turn (ADR 0126 §5),
//     the bot's upkeep or draw step (WaitForMain), or a step of the bot's
//     own combat after its attackers are declared. Since #10320
//     (Config.SweepOwnCombatNeedsBlocker) that last is only the
//     declare-attackers step, and only when the sweep takes an untapped
//     creature that could block one of the bot's attackers; later steps
//     go by the combat clause below. Seed 44440302 overloaded a Rift in
//     its own combat at a seat with no untapped creature, tapping 7
//     mana beside Counterspell, Negate and Swan Song;
//   - an opponent's spell or ability on the stack targets a permanent it
//     removes (stack_hold.go, as HoldRemovalThroughStack has it for held
//     removal; with that switch off, any opponent's item on the stack):
//     a group-hug seat's Horn of Greed trigger is no reason to fire;
//   - a creature it removes is in combat with the bot: attacking it or
//     one of its permanents, or blocking one of its attackers. That is
//     the attack it stops, cast at its declaration;
//   - it is the bot's own turn before its attack, and with what the sweep
//     takes gone the bot's attackers deal an opponent its life
//     (unblockedPower): the sweep opens a kill now.
//
// The owner's decision on #9818 (12-30, ADR 0136's amendment of that
// day) widens and narrows these. In an opponent's turn an attack lets the
// sweep go only when it is significant (Config.SweepHoldsMinorAttacks,
// sweepStopsBigAttack): a 2/2 swinging at a bot on 38 is no reason to
// spend the Rift a turn early. And it goes in an end step while every
// opponent that could counter it is tapped out, when the next seat to
// take a turn is one of them (Config.SweepReleasesWhileCountersTapped,
// sweepBeatsCounters): that seat untaps before the window it waits for.
//
// Every release of HoldInstantRemoval that comes before its own switch
// (a cleanup discard, a locked turn, a signature spell's window, …)
// lets this hold go too, since it is checked in the same place.

// holdsInstantSweep reports whether m is an instant sweep held for the
// end step before the bot's turn (Config.SweepWaitsForMyUntap). fights
// says which permanents are in combat with the bot.
func (p *Policy) holdsInstantSweep(st *state, m legal.Move, fights func(id string) bool) bool {
	ownCombat := st.myTurn && ownCombatStep(st.step)
	if !p.cfg.SweepWaitsForMyUntap || m.Kind != legal.KindCast || st.beforeMyUntap || st.beforeMyMain || (ownCombat && !p.cfg.SweepOwnCombatNeedsBlocker) {
		return false
	}
	cp := decode[castParams](m.Params)
	card := st.castCard(cp)
	if card == nil || !isType(card, "instant") || isPermanentSpell(card) || len(spellTargets(card, cp)) > 0 {
		return false
	}
	sweeps := castPurpose(card, cp).sweeps
	if len(sweeps) == 0 || (!p.cfg.HoldRemovalThroughStack && st.opponentOnStack()) {
		return false
	}
	// #10401: an attacker of the bot's the sweep takes too gains nothing
	// from the blocker it clears (Evacuation after the attack).
	keeps := func(a *protocol.CardView) bool {
		for k := range sweeps {
			if st.sweepRemoves(a, &sweeps[k], st.me, cp.XValue) > 0 {
				return false
			}
		}
		return true
	}
	swept := map[string]bool{}
	takes, fought := false, false
	cards := st.view.Battlefield.Cards
	for i := range cards {
		c := &cards[i]
		for k := range sweeps {
			if st.sweepRemoves(c, &sweeps[k], st.me, cp.XValue) <= 0 {
				continue
			}
			swept[c.InstanceID] = true
			if c.Controller != st.me {
				if p.cfg.HoldRemovalThroughStack && st.stackReleasesRemoval(p.cfg, card, c.InstanceID) {
					return false
				}
				if ownCombat && st.step == "declare_attackers" && st.couldBlockMyAttack(c, keeps) {
					// #10320: a blocker it clears before blocks, for an
					// attacker the sweep leaves in combat (#10401).
					return false
				}
				if fights(c.InstanceID) {
					if !p.cfg.SweepHoldsMinorAttacks || st.myTurn {
						return false
					}
					fought = true
				}
				takes = true
			}
			break
		}
	}
	if !takes {
		return false
	}
	if fought && st.sweepStopsBigAttack(p.cfg, swept) {
		// #9818, owner (b): the attack it stops is a large share of
		// the bot's life, its life, or a commander's lethal damage.
		return false
	}
	if p.sweepBeatsCounters(st) {
		// #9818, owner (a): every seat that could counter it is tapped
		// out now, and the next to take a turn is one of them.
		return false
	}
	return !(st.myTurn && attackAhead(st.step) && st.sweepOpensKill(swept))
}

// couldBlockMyAttack reports whether c is an untapped creature that could
// block one of the bot's declared attackers: one attacking c's controller,
// or a permanent c's controller controls or protects
// (Config.SweepOwnCombatNeedsBlocker, #10320). Only an attacker keeps
// reports true for counts (#10401): one the sweep leaves in combat.
func (st *state) couldBlockMyAttack(c *protocol.CardView, keeps func(*protocol.CardView) bool) bool {
	if c.Tapped || !isCreature(c) {
		return false
	}
	cards := st.view.Battlefield.Cards
	for i := range cards {
		a := &cards[i]
		if a.Controller != st.me || a.AttackingTarget == "" || st.leavesCombat(a.InstanceID) || (keeps != nil && !keeps(a)) {
			continue
		}
		def := a.AttackingTarget
		if t := st.bf[def]; t != nil {
			def = t.Controller
			if t.ProtectorPlayer != "" {
				def = t.ProtectorPlayer
			}
		}
		if def == c.Controller && couldBlock(st, c.Controller, a, c) {
			return true
		}
	}
	return false
}

// sweepStopsBigAttack reports whether the attack at the bot that the
// sweep takes (the attackers in swept) is significant
// (Config.SweepHoldsMinorAttacks): the combat damage it stops is
// SweepAttackLifeShare of the bot's life or more, or the attack kills
// the bot (by life or by one commander's damage) and stops killing it
// without them, or the attackers it takes at one of the bot's
// planeswalkers or battles would remove it.
func (st *state) sweepStopsBigAttack(cfg Config, swept map[string]bool) bool {
	if st.combatKills(nil, 0) && !st.combatKills(swept, 0) {
		return true
	}
	all, _ := st.incomingCombatDamage(nil)
	left, _ := st.incomingCombatDamage(swept)
	life := 0
	if st.myEval != nil {
		life = st.myEval.Life
	}
	if stopped := all - left; stopped > 0 && float64(stopped) >= cfg.SweepAttackLifeShare*float64(max(life, 1)) {
		return true
	}
	at := map[string]int{}
	cards := st.view.Battlefield.Cards
	for i := range cards {
		a := &cards[i]
		if !swept[a.InstanceID] || a.AttackingTarget == "" || st.leavesCombat(a.InstanceID) || len(blockersOn(st, a.InstanceID)) > 0 {
			continue
		}
		if t := st.bf[a.AttackingTarget]; t != nil && (t.Controller == st.me || t.ProtectorPlayer == st.me) {
			at[t.InstanceID] += combatDamage(a)
		}
	}
	for id, dmg := range at {
		t := st.bf[id]
		if left := max(t.Counters["loyalty"], t.Counters["defense"]); left > 0 && dmg >= left {
			return true
		}
	}
	return false
}

// sweepBeatsCounters reports whether a held sweep goes now, before a
// counter can meet it (Config.SweepReleasesWhileCountersTapped): it is an
// end step, every opponent that could counter it (a card in hand, and a
// deck that may be blue or has countered a spell this game) has no counter
// it can cast now (counterChance, counter_wary.go), and the seat whose turn
// comes next is one of them. That seat untaps before the end step the
// sweep waits for; this is the last window in which it is tapped out. With
// no such opponent, or one with blue open, the sweep waits.
func (p *Policy) sweepBeatsCounters(st *state) bool {
	if !p.cfg.SweepReleasesWhileCountersTapped || st.step != "end" {
		return false
	}
	next := st.turnAfter()
	if next < 0 {
		return false
	}
	nextID := st.view.Seats[next].ID
	nextCounters := false
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.Hand <= 0 || !st.mayCastBlue(o.ID) && p.countersSeenBy(o.ID) == 0 {
			continue
		}
		if p.counterChance(st, o) > 0 {
			return false
		}
		if o.ID == nextID {
			nextCounters = true
		}
	}
	return nextCounters
}

// ownCombatStep reports whether step, in the bot's own turn, comes after
// its attackers are declared and before combat ends: a sweep there clears
// blockers or saves attackers in the combat under way, and the
// declared-kill and stack prices (SweepKeepsDeclaredKill, …) weigh it.
func ownCombatStep(step string) bool {
	switch step {
	case "declare_attackers", "declare_blockers", "first_strike_damage", "combat_damage":
		return true
	}
	return false
}

// sweepOpensKill reports whether the bot's attackers, with the
// permanents in swept gone, deal some opponent its life through the
// blockers it has left.
func (st *state) sweepOpensKill(swept map[string]bool) bool {
	cards := st.view.Battlefield.Cards
	var attackers []*protocol.CardView
	for i := range cards {
		c := &cards[i]
		if c.Controller == st.me && !swept[c.InstanceID] && couldAttack(c) {
			attackers = append(attackers, c)
		}
	}
	if len(attackers) == 0 {
		return false
	}
	for _, o := range st.opps {
		if o == nil || o.Eliminated || o.CantLoseLife {
			continue
		}
		var blockers []*protocol.CardView
		for i := range cards {
			c := &cards[i]
			if c.Controller == o.ID && !swept[c.InstanceID] && isCreature(c) && !c.Tapped {
				blockers = append(blockers, c)
			}
		}
		if unblockedPower(st, o.ID, attackers, blockers) >= o.Life {
			return true
		}
	}
	return false
}

// sweepAttackLifeShare is Config.SweepAttackLifeShare's default: an
// attack for a quarter of the bot's life (10 of 40) is a significant one.
const sweepAttackLifeShare = 0.25
