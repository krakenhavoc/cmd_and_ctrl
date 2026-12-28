package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// fight_keeps_kill.go is Config.FightPromptKeepsKill (#9124, judged112):
// an attacker does not take a "you may have it fight <creature>" fight
// that kills it out of a swing that kills the player it attacks.
//
// fight_prompt.go answers Grothama, All-Devouring's grant by fightValue,
// the fight alone. A fight that trades is worth having there. At seed
// 11200302, round 7, Patron of the Vein (9/9) and Cruel Celebrant (6/7)
// attacked a seat on 15 with no creature: "all-in for the kill". Patron
// was asked to fight Grothama (10/8), the trade was priced above zero,
// and Patron died. The seat took 7 and 1 from Celebrant's drain and lived
// on 4.
//
// With the switch on, the prompt is declined when the fight kills the
// attacker (the named creature's power is lethal damage to it), and the
// attack at the player it attacks kills that player with it but not
// without it: the attackers that player's untapped creatures can't block
// (unblockedAt, the crack-back's matching) deal at least its life. The
// fight can wait for a turn the swing doesn't need the creature. Off
// (the baseline and `heuristic-without:FightPromptKeepsKill`) the fight is
// priced as before.

// fightBreaksKill reports whether fighting foe kills src out of a lethal
// attack.
func (p *Policy) fightBreaksKill(st *state, src, foe *protocol.CardView) bool {
	if !p.cfg.FightPromptKeepsKill || src.AttackingTarget == "" || src.AttackingTargetKind != "player" {
		return false
	}
	if !damageKills(foe, src, max(foe.Power, 0)) {
		return false
	}
	def := src.AttackingTarget
	var life int
	found := false
	for _, o := range st.opps {
		if o != nil && o.ID == def && !o.Eliminated {
			life, found = o.Life, true
		}
	}
	if !found || life <= 0 {
		return false
	}
	var with, without, blockers []*protocol.CardView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if !isCreature(c) {
			continue
		}
		if c.Controller == def && !c.Tapped {
			blockers = append(blockers, c)
		}
		if c.Controller == st.me && c.AttackingTarget == def && c.AttackingTargetKind == "player" {
			with = append(with, c)
			if c.InstanceID != src.InstanceID {
				without = append(without, c)
			}
		}
	}
	return attackDealsLife(st, def, with, blockers, life) && !attackDealsLife(st, def, without, blockers, life)
}

// attackDealsLife reports whether the attackers defender's blockers can't
// stop deal at least life.
func attackDealsLife(st *state, defender string, attackers, blockers []*protocol.CardView, life int) bool {
	if len(attackers) == 0 {
		return false
	}
	weight := func(a *protocol.CardView) float64 { return float64(combatPower(a)) }
	dmg := 0
	for _, a := range unblockedAt(st, defender, attackers, blockers, weight) {
		if !hasKeyword(a, "infect") {
			dmg += combatPower(a)
		}
	}
	return dmg >= life
}
