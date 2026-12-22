package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pump_timing.go — #6598: a team pump that only adds power, toughness or
// a keyword that matters once blocks are made waits for the blocks.
//
// teamPumpValue (#4320) priced Purphoros, God of the Forge's "{2}{R}:
// Creatures you control get +1/+0" by the attack it adds, and in the
// first main phase that is an estimate made before anyone has declared
// an attacker or a blocker. In 30 curated-deck games the bot pumped 13
// times in its first main phase and 7 times after declaring attackers,
// each time showing the pump to the defender before it blocked, and
// spending mana the rest of the turn could have used. Pumped after the
// blockers are declared (CR 509), the same +1/+0 prices the real
// combat: the defender chose its blocks without it.
//
// With Config.HoldTeamPumps, on the bot's own turn:
//
//   - a pump that grants haste or evasion (flying, trample, menace and
//     the like, or "can't be blocked") keeps teamPumpValue's price: it
//     changes who can attack, or who can block, and is worth taking
//     before blocks;
//   - otherwise, before attackers are declared (the first main phase and
//     the beginning of combat), it is worth only the kill it makes
//     (LethalBonus): the attack decision does not know about a pump it
//     could make later, so a pump that makes the all-in lethal is the
//     one reason to show it early;
//   - in the declare attackers step, with an attacker some untapped
//     creature of its defender could block, it is worth nothing yet;
//   - in the declare blockers step it is priced by the blocks on the
//     battlefield (pumpAfterBlocks): an unblocked attacker's extra
//     damage, a blocked one's blockers it now kills and its own life
//     when it now survives, and the kill when the unblocked damage now
//     reaches a defender's life.

// heldTeamPump is teamPumpValue's price under Config.HoldTeamPumps, or
// false when the pump is priced as before.
func (p *Policy) heldTeamPump(st *state, pump *protocol.PumpView, lethal bool) (float64, bool) {
	return p.heldTeamPumpReach(st, pump, lethal, nil)
}

// heldTeamPumpReach is heldTeamPump for a pump that reaches only the
// creatures `reach` accepts (every one when nil, #7155).
func (p *Policy) heldTeamPumpReach(st *state, pump *protocol.PumpView, lethal bool, reach func(*protocol.CardView) bool) (float64, bool) {
	if !p.cfg.HoldTeamPumps || !st.myTurn || grantsAnAttack(pump) {
		return 0, false
	}
	switch st.step {
	case "precombat_main", "begin_combat":
		if lethal {
			return p.cfg.LethalBonus, true
		}
		return 0, true
	case "declare_attackers":
		if st.attackersBlockable() {
			return 0, true
		}
		// #6919: with nothing left to block, the attack is what it
		// will be, and lifelink's life and drain are priced on it.
		if p.cfg.LifelinkTeamDrain && grantsLifelink(pump) {
			return p.pumpAfterBlocks(st, pump, reach), true
		}
	case "declare_blockers":
		return p.pumpAfterBlocks(st, pump, reach), true
	}
	return 0, false
}

// grantsAnAttack reports whether a pump grants haste, evasion or
// "can't be blocked": something that changes who attacks or who can
// block, and so is worth having before blocks.
func grantsAnAttack(pump *protocol.PumpView) bool {
	if pump.CantBeBlocked {
		return true
	}
	return slices.ContainsFunc(pump.Keywords, func(k string) bool {
		switch k {
		case "haste", "flying", "trample", "menace", "shadow", "horsemanship", "fear", "intimidate", "skulk":
			return true
		}
		return false
	})
}

// attackersBlockable reports whether some creature of the bot's that is
// attacking could be blocked by an untapped creature of the player it
// attacks: blocks are still to be made, so a pump shown now changes
// them.
func (st *state) attackersBlockable() bool {
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller != st.me || a.AttackingTarget == "" {
			continue
		}
		for _, b := range defenderBlockers(st, a.AttackingTarget) {
			if couldBlock(st, a.AttackingTarget, a, b) {
				return true
			}
		}
	}
	return false
}

// pumpAfterBlocks is what a team pump adds to the bot's attack once the
// blockers are declared: for each attacker, the damage it now puts
// through (all of the extra power unblocked, a trampler's overflow
// blocked), the blockers it now kills and itself when it now survives,
// each at its permanent value; and LethalBonus once when the damage
// through now reaches a defender's life and did not before. The flat
// CombatGrant rides on a pump that changes something, as in
// teamPumpValue.
//
// #7155: a pump that reaches only the attackers `reach` accepts (every
// one when nil) leaves the others dealing what they dealt.
func (p *Policy) pumpAfterBlocks(st *state, pump *protocol.PumpView, reach func(*protocol.CardView) bool) float64 {
	v := 0.0
	before, after := map[string]int{}, map[string]int{}
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller != st.me || a.AttackingTarget == "" || !isCreature(a) {
			continue
		}
		up := a
		if reach == nil || reach(a) {
			up = pumped(a, []*protocol.PurposeView{{Pump: pump}})
		}
		blockers := blockersOn(st, a.InstanceID)
		was, now := connects(a, blockers), connects(up, blockers)
		before[a.AttackingTarget] += was
		after[a.AttackingTarget] += now
		v += float64(now-was) * p.cfg.DamageToOpponent
		if hasKeyword(up, "lifelink") && st.myEval != nil && !(p.cfg.LifelinkTeamDrain && grantsLifelink(pump)) {
			v += float64(combatPower(up)-combatPower(a)) * st.w.MarginalLife(st.myEval.Life)
		}
		if len(blockers) == 0 {
			continue
		}
		killed := map[string]bool{}
		for _, b := range orderedKills(a, blockers) {
			killed[b.InstanceID] = true
		}
		for _, b := range orderedKills(up, blockers) {
			if !killed[b.InstanceID] {
				v += st.permanentValue(b)
			}
		}
		if gangKills(a, blockers) && !gangKills(up, blockers) {
			v += st.permanentValue(a)
		}
	}
	killed := false
	for def, n := range after {
		if e := st.evals[def]; e != nil && !e.CantLoseLife && before[def] < e.Life && n >= e.Life {
			v += p.cfg.LethalBonus
			killed = true
			break
		}
	}
	// #6919: lifelink gains the damage dealt, blocked or not, and a
	// drain payoff makes an opponent lose it again (lifelink_drain.go).
	if lv, ok := p.lifelinkAttackGain(st, pump, after, killed); ok {
		v += lv
	}
	if v > 0 {
		v += p.cfg.CombatGrant
	}
	return v
}
