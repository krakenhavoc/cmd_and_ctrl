package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// held_attacker_pick.go is #10382: removal the combat lets go at one
// attacker moves to the card's best held pick when that pick is an
// attacker #10335 holds and stops as much of the combat's damage.
//
// HeldAttackerKeepsRemoval (held_attacker_hold.go) keeps HoldInstantRemoval's
// combat release off an attacker the bot's own untapped creature can block
// and survive, so the card goes only at an attacker nothing holds. atBestPick
// (#6767) then moves it to the card's best held pick, but bestPickOf prices
// that pick as one outside the combat: under a lethal attack attackerSaved
// returns no swap, and otherwise the held pick must be worth twice the
// released attacker and its damage. Both guards keep the card on an
// attacker whose damage the other pick doesn't stop. A held attacker's
// removal frees the blocker that held it, and that blocker picks up
// another attacker.
//
// look49's seed 474701206 (curated table 2, round 8, seq 1293):
// wubrg-dragons on 12 life, with The Ur-Dragon and Jegantha untapped, was
// attacked for 19 by nine creatures. Beast Within was released at a 3/3 Cat
// (+28.13) and kept off Arahbo, the First Fang (+36.16), which Jegantha
// holds. After the bot's best blocks either kill leaves 9 coming, and the
// Cat's left Arahbo making every Cat bigger.
//
// The cast moves when every target of the held pick is an attacker at the
// bot that heldAttackers holds, every target of the released cast is an
// attacker at the bot, the held pick is priced more than HeldPickMargin
// higher, and, after the bot's best blocks (bestBlockedDamage), it stops at
// least as much combat damage.

// heldAttackerPick returns the index of the card's best held pick for the
// released cast moves[i] under #10382's rule.
func (p *Policy) heldAttackerPick(st *state, moves []legal.Move, i int) (int, bool) {
	if !p.cfg.HeldAttackerKeepsRemoval || !p.cfg.KeepBestPick || st.myTurn || st.view == nil ||
		i < 0 || i >= len(moves) || i >= len(st.generalVals) || moves[i].Kind != legal.KindCast {
		return 0, false
	}
	cp := decode[castParams](moves[i].Params)
	best, ok := st.heldPickBest[cp.InstanceID]
	if !ok || best.index == i || best.index < 0 || best.index >= len(moves) ||
		best.value <= st.generalVals[i]+HeldPickMargin || p.holdsRemoval(st, moves[i]) {
		return 0, false
	}
	released := st.attackersAtMe(cp.Targets, nil)
	if released == nil {
		return 0, false
	}
	held := st.attackersAtMe(decode[castParams](moves[best.index].Params).Targets, st.heldAttackers())
	if held == nil {
		return 0, false
	}
	// The held pick stops at least as much damage after the best blocks.
	if st.bestBlockedDamage(held) > st.bestBlockedDamage(released) {
		return 0, false
	}
	return best.index, true
}

// attackersAtMe is the set of the card targets, when every target is a
// creature attacking the bot (and in only, when only is not nil), and nil
// otherwise.
func (st *state) attackersAtMe(targets []targetRef, only map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil || c.Controller == st.me || !st.atUs(c.AttackingTarget) ||
			st.leavesCombat(t.ID) || (only != nil && !only[t.ID]) {
			return nil
		}
		out[t.ID] = true
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
