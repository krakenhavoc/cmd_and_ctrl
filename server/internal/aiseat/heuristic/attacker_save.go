package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attacker_save.go is #7089's Config.CreditAttackerRemoval: removal at
// an attacker is credited with the lethal combat damage it stops.
//
// A removal pick is priced by the target's body, less what its removal
// gives back (net_removal.go). Facing lethal from unblocked attackers the
// bot priced killing one of them as that body alone, and passed: on
// mixed M8 (55705 B, T14) azorius-counters held Rapid Hybridization at
// 4 life, chump-blocked one 5/5 Demon, and died to the other, which the
// Hybridization would have turned into a 3/3 Lizard that is not
// attacking. combatDamageSave (shield_save.go) already credits a
// prevention spell and an attackers-only sweep with shieldLethalSave
// when the damage coming at the bot would kill it. With the switch on,
// a pick that removes an attacker (destroys it, exiles it, bounces it,
// phases it out, or deals it lethal damage) gets the same credit when
// the damage still coming without that attacker no longer kills the
// bot, by life or by one commander's damage.
//
// Blocks must be known for the damage to be read: in the declare
// blockers step, or in the declare attackers step when the bot has no
// untapped creature to block with. Config.EvasiveAttackSave (#7089's
// second slice) also reads the declare attackers step when the bot's
// untapped creatures can block none of the attackers: a ground team
// under fliers is no block, and removal there is the only answer
// before damage. While a blocker could stop an attacker, the step is
// still not read (the owner's call on #7089), except for a big hit:
// Config.AttackerRemovalBigHit (attacker_big_hit.go, #10348).

// incomingCombatDamage is the combat damage coming at the bot from
// attackers not blocked (or trampling over their blockers), leaving out
// the attackers in skip, and whether one commander's damage alone kills
// the bot.
func (st *state) incomingCombatDamage(skip map[string]bool) (int, bool) {
	cmdrLethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		cmdrLethal = s.CommanderDamage
	}
	dmg := 0
	lethal := false
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if !st.atUs(a.AttackingTarget) || skip[a.InstanceID] || st.leavesCombat(a.InstanceID) {
			continue
		}
		through := combatDamage(a)
		if blockers := blockersOn(st, a.InstanceID); len(blockers) > 0 {
			if !hasKeyword(a, "trample") {
				continue
			}
			for _, b := range blockers {
				through -= max(b.Toughness, 0)
			}
		}
		if through <= 0 {
			continue
		}
		dmg += through
		if a.IsCommander && st.seat != nil && st.seat.CommanderDamage[a.InstanceID]+through >= cmdrLethal {
			lethal = true
		}
	}
	return dmg, lethal
}

// combatKills reports whether the combat damage coming at the bot,
// leaving out the attackers in skip, kills it with gain more life.
func (st *state) combatKills(skip map[string]bool, gain int) bool {
	dmg, cmdr := st.incomingCombatDamage(skip)
	if cmdr {
		return true
	}
	return st.myEval != nil && !st.myEval.CantLoseLife && dmg > 0 && dmg >= st.myEval.Life+gain
}

// blocksKnown reports whether the combat damage coming at the bot is
// settled enough to read: an opponent's declare blockers step, or its
// declare attackers step with no untapped creature of the bot's to
// block. With evasion (Config.EvasiveAttackSave) an untapped creature
// that can block none of the creatures attacking the bot (couldBlock:
// fliers against no flier or reach, "can't be blocked", landwalk)
// leaves the damage settled too.
func (st *state) blocksKnown(evasion bool) bool {
	if st.myTurn || st.myEval == nil {
		return false
	}
	switch st.step {
	case "declare_blockers":
		return true
	case "declare_attackers":
		for i := range st.view.Battlefield.Cards {
			c := &st.view.Battlefield.Cards[i]
			if c.Controller == st.me && isCreature(c) && !c.Tapped {
				if !evasion || st.blocksAnAttacker(c) {
					return false
				}
			}
		}
		return true
	}
	return false
}

// blocksAnAttacker reports whether the bot's creature b could block one
// of the creatures attacking the bot.
func (st *state) blocksAnAttacker(b *protocol.CardView) bool {
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if st.atUs(a.AttackingTarget) && couldBlock(st, st.me, a, b) {
			return true
		}
	}
	return false
}

// takesFromCombat reports whether a pick with entry e takes an attacker
// out of combat without killing it. The kills are killedPicks'.
func takesFromCombat(e *protocol.TargetPurposeView) bool {
	return e != nil && e.Damage == 0 && (e.Exiles || e.PhasesOut)
}

// attackerRemovalSave is Config.CreditAttackerRemoval's credit for the
// move's picks: shieldLethalSave when the combat damage coming at the bot
// kills it and, with the attackers the picks remove gone, no longer does.
func (p *Policy) attackerRemovalSave(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView, source *protocol.CardView) float64 {
	if !p.cfg.CreditAttackerRemoval {
		return 0
	}
	if !st.blocksKnown(p.cfg.EvasiveAttackSave) {
		// #10348 (attacker_big_hit.go): a big hit counts before blocks.
		return p.attackerBigHitSave(st, targets, entryOf, source)
	}
	if p.attackerRemovalSkip(st, targets, entryOf, source) == nil {
		return 0
	}
	return shieldLethalSave
}

// attackerRemovalSkip is the set of attackers at the bot the picks
// remove from combat when that turns lethal combat damage into damage
// the bot survives, and nil otherwise.
func (p *Policy) attackerRemovalSkip(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView, source *protocol.CardView) map[string]bool {
	skip := p.removedAttackers(st, targets, entryOf, source)
	if len(skip) == 0 {
		return nil
	}
	// #10407 (attacker_save_doom.go): what the stack already removes is gone.
	base, full, ok := p.withoutStackRemoved(st, skip)
	if !ok || !st.combatKills(base, 0) || st.combatKills(full, 0) {
		return nil
	}
	return full
}

// removedAttackers is the set of attackers at the bot the picks kill or
// take out of combat.
func (p *Policy) removedAttackers(st *state, targets []targetRef, entryOf func(targetRef) *protocol.TargetPurposeView, source *protocol.CardView) map[string]bool {
	dead := map[string]bool{}
	for _, t := range p.killedPicks(st, targets, entryOf, source) {
		dead[t.ID] = true
	}
	skip := map[string]bool{}
	for _, t := range targets {
		if t.Kind == "player" {
			continue
		}
		c := st.bf[t.ID]
		if c == nil || !st.atUs(c.AttackingTarget) {
			continue
		}
		// #10429 (return_removes_attacker.go): and Swords' or Path's return.
		if e := entryOf(t); dead[t.ID] || takesFromCombat(e) || returnRemoves(e, c, source) {
			skip[c.InstanceID] = true
		}
	}
	return skip
}

// Config.DrawSavesFromLethal (#7087): a draw instant held for the end
// step before the bot's turn (eot_draws.go) was held through every
// window, an opponent's lethal attack included. On curated A (52014 A,
// T8) esper-control died at 1 life holding Sphinx's Revelation for X=3,
// which would have left it on 1 with three more cards: the hold had no
// release, and the life the spell gains was not declared. The catalog
// now declares a spell's X life gain (Purpose.GainLifeX), and with the
// switch on a cast whose life gain keeps the bot alive through the
// combat damage coming at it is not held, and is credited
// shieldLethalSave, as a prevention spell is (combatDamageSave).

// castLifeGain is the life a cast move gains its controller: its card's
// declared X life gain at the move's announced X.
func castLifeGain(card *protocol.CardView, cp castParams) int {
	if card == nil || card.Purpose == nil || !card.Purpose.GainLifeX {
		return 0
	}
	if card.Purpose.HalvesX {
		// #7138: Hydroid Krasis gains half X, rounded down.
		return max(cp.XValue, 0) / 2
	}
	return max(cp.XValue, 0)
}

// lifeGainSave reports whether cast move m's life gain keeps the bot
// alive through the combat damage coming at it, which kills it without.
// With Config.LifeSaveReadsStack the stack's damage and life loss at
// the bot count too (stack_life_save.go).
func (p *Policy) lifeGainSave(st *state, m legal.Move) bool {
	if !p.cfg.DrawSavesFromLethal || m.Kind != legal.KindCast {
		return false
	}
	combat, stackLoss := st.blocksKnown(p.cfg.EvasiveAttackSave), 0
	if p.cfg.LifeSaveReadsStack && st.myEval != nil {
		// stack_life_save.go: a burn spell or drain aimed at the bot.
		stackLoss = st.stackLossAtMe()
	}
	if !combat && stackLoss == 0 {
		return false
	}
	cp := decode[castParams](m.Params)
	gain := castLifeGain(st.castCard(cp), cp)
	if gain <= 0 {
		return false
	}
	return st.lossKills(combat, stackLoss, 0) && !st.lossKills(combat, stackLoss, gain)
}

// lifeGainSaveValue is the credit for a life gain that keeps the bot alive.
func (p *Policy) lifeGainSaveValue(st *state, m legal.Move) float64 {
	// #9177 (life_save_rows.go): or an activation's.
	if p.lifeGainSave(st, m) || p.lifeRowSave(st, m) {
		return shieldLethalSave
	}
	return 0
}
