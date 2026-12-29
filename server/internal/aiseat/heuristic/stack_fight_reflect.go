package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_fight_reflect.go is Config.StackFightReflectAnswer (#10060): removal
// at a fighter in an opponent's fight on the stack is worth the damage the
// fight would reflect at the bot.
//
// Brash Taunter reads "Whenever this creature is dealt damage, it deals
// that much damage to target opponent. {2}{R}, {T}: This creature fights
// another target creature." fight_reflect.go (#7892) prices the bot's own
// Taunter. Nothing priced an opponent's. In judged133's seed 13310103
// (round 8, seq 1406; seq 1405 in the replay on develop 86fd214c9) the
// dsc-endless-punishment seat had its Taunter fight the dsc-jump-scare
// seat's own 8/8 Hydra Omnivore. The jump-scare seat was at 9 life with
// Reality Shift in hand and mana up. Reality Shift at the Taunter was
// priced 1.21, and the cast was held for an opponent's turn at Rakdos, Lord
// of Riots (10.15). The fight resolved, the Taunter sent 8 at the seat,
// and a Theater of Horrors ping finished it with Reality Shift still in
// hand.
//
// A fight whose fighter has left the battlefield deals no damage (CR
// 701.14b), so removal at either fighter stops it. Removal doesn't
// counter the trigger once the damage is dealt (CR 113.7a), so the window
// is the fight on the stack, not the reflect trigger after it. With the
// switch, an opponent's activated fight on the stack ("this creature
// fights another target creature", "target creature you control fights
// target creature") is read for each fighter with a reflect row
// (reflectingFighter) controlled by an opponent of the bot: the other
// fighter's power, as damage to the bot, at the bot's share of the
// reflector's live opponents (the row's controller picks the target).
// A cast that removes either fighter is credited that loss at
// LifeCostValue, and LethalBonus as well when it is all the bot's life.
// Such a cast is offered once: the fight resolves before the turn a hold
// waits for. So no hold sets it aside, and KeepBestPick moves it only to a
// held pick worth InCombatPickRatio times as much, as for an attacker in
// combat with the bot (held_pick.go).
//
// Not read: a fight spell (Prey Upon) or a fight trigger on the stack, and
// activated removal. A destroy or damage pick that wouldn't remove the
// fighter (an indestructible one, or damage under its toughness) is not
// credited.

// fightReflectLossAtMe is the price of the reflected damage the opponent's
// fight it would take to the bot: its share of the reflector's opponents,
// at LifeCostValue, with LethalBonus when the damage is all its life.
// Zero when it is no fight the switch reads.
func (p *Policy) fightReflectLossAtMe(st *state, it *protocol.StackItemView) (fighter, victim *protocol.CardView, price float64) {
	if it.Kind != "activated" || it.Controller == st.me || !st.isOpponent(it.Controller) {
		return nil, nil, 0
	}
	src, row := st.stackItemRow(it)
	if row == nil {
		return nil, nil, 0
	}
	switch {
	case selfFight.MatchString(row.Label) && len(it.Targets) >= 1:
		fighter, victim = st.bf[src.InstanceID], st.bf[it.Targets[0].ID]
	case twoPickFight.MatchString(row.Label) && len(it.Targets) >= 2:
		fighter, victim = st.bf[it.Targets[0].ID], st.bf[it.Targets[1].ID]
	default:
		return nil, nil, 0
	}
	if fighter == nil || victim == nil || !isCreature(fighter) || !isCreature(victim) || fighter.InstanceID == victim.InstanceID {
		return nil, nil, 0
	}
	if st.myEval == nil || st.myEval.NoDamage {
		return fighter, victim, 0
	}
	life := st.myLife()
	for _, side := range [2][2]*protocol.CardView{{fighter, victim}, {victim, fighter}} {
		reflector, other := side[0], side[1]
		if !reflectingFighter(reflector) || !st.isOpponent(reflector.Controller) || protectedFrom(reflector, other) {
			continue
		}
		n := max(other.Power, 0) * st.damageToMeFactor()
		opps := st.liveOpponentsOf(reflector.Controller)
		if n <= 0 || opps <= 0 || life <= 0 {
			continue
		}
		share := 1 / float64(opps)
		if n >= life {
			price += share * (st.w.LifeCostValue(life, life-1) + p.cfg.LethalBonus)
		} else {
			price += share * st.w.LifeCostValue(life, n)
		}
	}
	return fighter, victim, price
}

// removesFighter reports whether pick t of cast card takes the creature
// off the battlefield: an exile or a bounce, or a removal pick it isn't
// indestructible to, and damage at least its toughness.
func removesFighter(card *protocol.CardView, cp castParams, t targetRef, c *protocol.CardView) bool {
	if c == nil || !removalPick(card, cp, t) {
		return false
	}
	e := castEntryFor(card, cp, t)
	if e != nil && e.Exiles {
		return true
	}
	if pv := castStatementPurpose(card, cp, t); pv != nil && (pv.RemovesByExile || pv.RemovesByBounce) {
		return true
	}
	if hasKeyword(c, "indestructible") {
		return false
	}
	if e != nil && e.Damage > 0 && !e.DamageIsX && e.Damage < c.Toughness {
		return false
	}
	return true
}

// stoppedFightReflect is the price of the reflected damage the opponents'
// fights on the stack would deal the bot that cast m stops by removing a
// fighter: 0 for any other move, or with the switch off.
func (p *Policy) stoppedFightReflect(st *state, m legal.Move) float64 {
	if !p.cfg.StackFightReflectAnswer || m.Kind != legal.KindCast || len(st.view.StackItems) == 0 {
		return 0
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil {
		return 0
	}
	removed := map[string]bool{}
	for _, t := range spellTargets(card, cp) {
		if t.Kind == "card" && removesFighter(card, cp, t, st.bf[t.ID]) {
			removed[t.ID] = true
		}
	}
	if len(removed) == 0 {
		return 0
	}
	var v float64
	for i := range st.view.StackItems {
		fighter, victim, price := p.fightReflectLossAtMe(st, &st.view.StackItems[i])
		if price > 0 && (removed[fighter.InstanceID] || removed[victim.InstanceID]) {
			v += price
		}
	}
	return v
}

// answersReflectFight reports whether m is a cast that stops an opponent's
// fight on the stack from reflecting damage at the bot.
func (p *Policy) answersReflectFight(st *state, m legal.Move) bool {
	return p.stoppedFightReflect(st, m) > 0
}

// creditStoppedFightReflect adds stoppedFightReflect to m's price.
func (p *Policy) creditStoppedFightReflect(st *state, m legal.Move, v float64, reason string) (float64, string) {
	if s := p.stoppedFightReflect(st, m); s > 0 {
		return v + s, reason + " (stops a fight's reflected damage at me)"
	}
	return v, reason
}
