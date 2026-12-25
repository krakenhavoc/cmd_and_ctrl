package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// blocker_frees_damage.go is Config.BlockerShieldsOthers (#8114, #3615
// judged73): a blocker that soaks the attacker's damage is not dying
// "for nothing" when, with it gone, the same damage kills more of the
// blockers beside it.
//
// losingCombat (sacrifice.go) calls a blocker lost once it is among the
// attacker's estimated kills (st.losses) and the gang still kills the
// attacker without it. dyingAnyway then reads it as lost for certain, so
// a sacrifice of it clears the leftover bar (ADR 0126 §7). But the
// attacker's damage is assigned among the blockers still in combat
// (CR 510.1c): take one away and the damage it would have taken goes to
// the rest. In judged73's `judged-b9ced725-1199-s3` (seed 7373200,
// round 6, seat 3) Yuma, Proud Protector (6/6) was blocked by Whisperwood
// Elemental (4/4), Eternal Witness (2/1) and two face-down 2/2s. Yuma
// dies either way; its 6 damage kills Whisperwood and one 2/2 at most.
// The bot sacrificed Whisperwood at +0.20 "dying anyway", and Witness
// and both 2/2s died to the freed damage.
//
// With the switch on, a blocker is not dying anyway when the combat
// value of the other blockers the attacker kills without it is more than
// what it kills of them with it there.

// blockerShieldsOthers reports whether c, one of the bot's blockers,
// keeps the attacker it blocks from killing more of the other blockers
// than it does with c in combat.
func (st *state) blockerShieldsOthers(c *protocol.CardView) bool {
	if c == nil || c.AttackingTarget != "" {
		return false
	}
	blocked := c.BlockingTargets
	if len(blocked) == 0 && c.BlockingTarget != "" {
		blocked = []string{c.BlockingTarget}
	}
	for _, id := range blocked {
		a := st.bf[id]
		if a == nil {
			continue
		}
		blockers := blockersOn(st, id)
		without := slices.DeleteFunc(slices.Clone(blockers), func(b *protocol.CardView) bool { return b == c })
		if len(without) == 0 {
			continue
		}
		with := 0.0
		for _, b := range st.losses(a, blockers) {
			if b != c && b.Controller == st.me {
				with += st.w.CombatValue(b)
			}
		}
		alone := 0.0
		for _, b := range st.losses(a, without) {
			if b.Controller == st.me {
				alone += st.w.CombatValue(b)
			}
		}
		if alone > with+1e-9 {
			return true
		}
	}
	return false
}
