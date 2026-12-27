package heuristic

import (
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// phase_shield_attack.go is #8672's Config.PhaseShieldKeepsKill: a
// shield that phases out the bot's side (Teferi's Protection) is not cast
// in the bot's own combat when it would throw away a kill the attack
// still makes without what the stack threatens.
//
// #6596 (shield_save.go) prices such a shield by the permanents it saves
// from the stack. A phased-out permanent is treated as though it does not
// exist (CR 702.26b), so a phased-out attacker leaves combat (CR 506.4)
// and deals no combat damage. judged105, seed 10550302 round 7: the bot's
// Adeline (11/4), Archangel of Thune, Usher of the Fallen, an Ape and seven
// 1/1 Humans attacked a seat on 13 with one untapped 4/4. That seat cast
// Chaos Warp at Adeline, and the bot answered with Teferi's Protection
// (+10.24, "saves my permanents from the stack"). Every attacker phased
// out and the seat lived. Without Adeline the attack was still 15 power
// against one 4/4, and Adeline's trigger on the stack was making one more
// 1/1 Human attacking that seat: 13 through, exactly lethal.
//
// With the switch on, in the declare attackers or declare blockers step
// of the bot's own turn, a shield that declares SurvivePhasesOut saves
// nothing (and so is held at shieldIdle) when the bot's attackers that no
// opponent's item on the stack threatens (threatsTo at RemovalConfidence)
// still kill a player they attack:
//
//   - once blocks are declared, by the unblocked attackers' combat damage
//     and a blocked trampler's excess over its blockers' toughness;
//   - before, by the attackers that player's untapped creatures can't
//     stop (unblockedAt, crackUnblocked's matching at that defender),
//     with the tokens a "whenever you attack" or "whenever this creature
//     attacks" trigger of the bot's still on the stack makes attacking
//     each opponent (stackAttackTokens: Adeline's Human, as
//     attack_tokens.go counts it before the attack, a 1/1 each). The
//     trigger resolves whatever happens to its source;
//
// by its life, or by 21 commander damage from one commander. An attack
// the stack's threats break is left to the shield's price as before: the
// kill is lost either way, and the shield still saves the permanents.
//
// Off (BaselineConfig and the arena's
// `heuristic-without:PhaseShieldKeepsKill`), the shield is priced as
// before.

// phaseShieldForfeitsKill reports whether casting a phasing shield with
// purpose pv now would phase out an attack of the bot's that kills a
// player even after the stack's threats resolve.
func (p *Policy) phaseShieldForfeitsKill(st *state, pv *protocol.PurposeView) bool {
	if !p.cfg.PhaseShieldKeepsKill || pv == nil || !pv.SurvivePhasesOut || !st.myTurn {
		return false
	}
	if st.step != "declare_attackers" && st.step != "declare_blockers" {
		return false
	}
	byTarget := map[string][]*protocol.CardView{}
	var targets []string
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller != st.me || a.AttackingTarget == "" || !isCreature(a) {
			continue
		}
		if t, ok := st.threatsTo(a, p.cfg.RemovalConfidence); ok && t.chance > 0 {
			continue
		}
		if _, seen := byTarget[a.AttackingTarget]; !seen {
			targets = append(targets, a.AttackingTarget)
		}
		byTarget[a.AttackingTarget] = append(byTarget[a.AttackingTarget], a)
	}
	for _, target := range targets {
		def := st.evals[target]
		if def == nil || def.Eliminated {
			continue
		}
		atk := byTarget[target]
		if st.step == "declare_attackers" {
			atk = append(atk, st.stackAttackTokens(target)...)
		}
		if st.ownAttackKills(target, def, atk) {
			return true
		}
	}
	return false
}

// stackAttackTokens is the creature tokens the bot's per-opponent attack
// triggers still on the stack make attacking def, as 1/1 stand-ins. The
// trigger's row is the one on its source whose label is the item's.
func (st *state) stackAttackTokens(def string) []*protocol.CardView {
	var out []*protocol.CardView
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me || it.Kind != "triggered" {
			continue
		}
		src := st.bf[it.SourceCardID]
		if src == nil || src.Unimplemented {
			continue
		}
		for ri := range src.AbilityRows {
			r := &src.AbilityRows[ri]
			pp := r.Purpose
			if r.Kind != "triggered" || r.Label != it.Label || pp == nil || !pp.PerOpponent ||
				pp.Fires != "you_attack" && pp.Fires != "self_attacks" {
				continue
			}
			for k := 0; k < pp.CreatureTokens; k++ {
				out = append(out, &protocol.CardView{
					InstanceID:      it.ID + ":token:" + strconv.Itoa(k),
					Name:            "Token",
					Controller:      st.me,
					Owner:           st.me,
					TypeLine:        "Token Creature",
					Power:           1,
					Toughness:       1,
					IsToken:         true,
					Tapped:          true,
					AttackingTarget: def,
				})
			}
			break
		}
	}
	return out
}

// ownAttackKills reports whether the bot's attackers at player target
// kill it this combat, by life or one commander's damage.
func (st *state) ownAttackKills(target string, def *SeatEval, attackers []*protocol.CardView) bool {
	cmdrLethal := 21
	if s := st.view.Settings; s != nil && s.CommanderDamage > 0 {
		cmdrLethal = s.CommanderDamage
	}
	var cmdrDealt map[string]int
	for i := range st.view.Seats {
		if st.view.Seats[i].ID == target {
			cmdrDealt = st.view.Seats[i].CommanderDamage
		}
	}
	dmg := 0
	hit := func(a *protocol.CardView, through int) bool {
		if through <= 0 || hasKeyword(a, "infect") {
			return false
		}
		dmg += through
		return a.IsCommander && cmdrDealt[a.InstanceID]+through >= cmdrLethal
	}
	if st.step == "declare_blockers" {
		for _, a := range attackers {
			through := combatDamage(a)
			if blockers := blockersOn(st, a.InstanceID); len(blockers) > 0 {
				if !hasKeyword(a, "trample") {
					continue
				}
				for _, b := range blockers {
					through -= max(b.Toughness, 0)
				}
			}
			if hit(a, through) {
				return true
			}
		}
	} else {
		var blockers []*protocol.CardView
		for i := range st.view.Battlefield.Cards {
			b := &st.view.Battlefield.Cards[i]
			if b.Controller == target && isCreature(b) && !b.Tapped {
				blockers = append(blockers, b)
			}
		}
		weight := func(a *protocol.CardView) float64 { return float64(combatDamage(a)) }
		for _, a := range unblockedAt(st, target, attackers, blockers, weight) {
			if hit(a, combatDamage(a)) {
				return true
			}
		}
	}
	return !def.CantLoseLife && dmg > 0 && dmg >= def.Life
}
