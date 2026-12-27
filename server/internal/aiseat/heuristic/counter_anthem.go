package heuristic

import (
	"slices"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_anthem.go — #6724: the anthem the bot's own attack switches
// on.
//
// Beastmaster Ascension puts a quest counter on itself for each
// creature its controller attacks with, and with seven or more its
// controller's creatures get +5/+5. Judged window
// judged-1aa7416f-1626-s3: the Ascension had six counters and the bot
// five untapped creatures against a seat on 7 with three blockers.
// Attacking with all five makes every attacker at least 6/7, so two
// unblocked ones kill. The bot read its 1/2 Spiders and 1/3 Voice as
// they stand, saw no kill, and cast Austere Command on its own board.
//
// The catalog declares the trigger as Fires "creature_attacks" with a
// CounterAnthem {kind, threshold, pump}. With Config.CounterAnthems,
// lethalCombatWith (every check that asks what the bot's swing deals)
// adds the pump to the attackers when the source's counters are below
// the threshold now and the creatures the bot declares in the swing
// bring them to it. A token put onto the battlefield attacking was never
// declared, so it adds no counter, but it is the controller's creature
// and gets the pump. The "you may" is the bot's to answer, so it is
// read as yes. Once the source is at the threshold the view's power
// already shows the anthem, and nothing is added. As with the attack
// pumps (own_attack_pumps.go) it counts only while the attack is still
// to come, and a source the stack already removes adds nothing.

// counterAnthemPumped is attackers with the anthems their declaration
// switches on added, or attackers itself when none is switched on. The
// view is not touched.
func counterAnthemPumped(st *state, attackers []*protocol.CardView) []*protocol.CardView {
	if st == nil || !st.counterAnthems || !st.myTurn || len(attackers) == 0 || !st.attackToCome() || st.view == nil {
		return attackers
	}
	declared := 0
	for _, a := range attackers {
		if a.Controller != st.me {
			return attackers
		}
		if !strings.HasPrefix(a.InstanceID, "attack-token:") {
			declared++
		}
	}
	var pumps []protocol.PumpView
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me || c.Unimplemented {
			continue
		}
		from := len(pumps)
		for ri := range c.AbilityRows {
			r := &c.AbilityRows[ri]
			if r.Kind != "triggered" || r.Purpose == nil || r.Purpose.Fires != "creature_attacks" || r.Purpose.CounterAnthem == nil {
				continue
			}
			ca := r.Purpose.CounterAnthem
			if have := c.Counters[ca.Kind]; have < ca.Threshold && have+declared >= ca.Threshold {
				pumps = append(pumps, ca.Pump)
			}
		}
		// Asked last: it walks the stack (#8623, attackPingRows).
		if len(pumps) > from && st.doomedOnStack(c, true, true) {
			pumps = pumps[:from]
		}
	}
	if len(pumps) == 0 {
		return attackers
	}
	out := make([]*protocol.CardView, len(attackers))
	for i, a := range attackers {
		cp := *a
		cp.Abilities = slices.Clone(a.Abilities)
		for _, pm := range pumps {
			cp.Power += pm.Power
			cp.Toughness += pm.Toughness
			cp.Abilities = append(cp.Abilities, pm.Keywords...)
		}
		out[i] = &cp
	}
	return out
}
