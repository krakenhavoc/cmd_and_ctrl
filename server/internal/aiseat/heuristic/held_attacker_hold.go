package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// held_attacker_hold.go is Config.HeldAttackerKeepsRemoval (#10335): an
// attacker the bot's own creature holds doesn't let held removal go.
//
// judged-783ea7d2-1548-s1: on 10 life, group-hug had held Path to Exile
// for a turn for an opponent's Legion Lieutenant (+23.52). When another
// opponent's Steelburr Champion (6/6) attacked it, HoldInstantRemoval's
// combat release (a pick in combat with the bot, hold_removal.go) let
// Path go at the Champion and nowhere else, so Path exiled the Champion
// (+6.52) in declare attackers. The bot's untapped Kynaios and Tiro of
// Meletis (2/8) blocks the Champion and lives, and the vampire board
// killed the seat the next turn.
//
// On an opponent's turn an attacker at the bot is no release when the
// bot's own creature holds it:
//
//   - before blocks, an untapped creature of the bot can block it and
//     lives (blockerDies), each creature matched to one attacker, the
//     biggest attackers first. A menace or double-strike attacker is
//     never matched;
//   - after blocks, it is blocked only by creatures of the bot that all
//     live, and nothing tramples over them.
//
// Every other release (an attacker nothing holds, a blocker of the bot's
// attacker, the end step before the bot's turn) is unchanged, and the
// removal stays castable at the held pick once the hold's own reasons let
// it go.

// heldAttackerFights is fights without the attackers at the bot that its
// own creatures hold.
func (p *Policy) heldAttackerFights(st *state, fights func(id string) bool) func(id string) bool {
	if !p.cfg.HeldAttackerKeepsRemoval || st == nil || st.view == nil || st.myTurn {
		return fights
	}
	held := st.heldAttackers()
	if len(held) == 0 {
		return fights
	}
	return func(id string) bool { return !held[id] && fights(id) }
}

// heldAttackers is the attackers at the bot that its own creatures hold.
func (st *state) heldAttackers() map[string]bool {
	var attackers []*protocol.CardView
	blocked := false
	for i := range st.view.Battlefield.Cards {
		a := &st.view.Battlefield.Cards[i]
		if a.Controller == st.me || a.AttackingTarget == "" || !st.atUs(a.AttackingTarget) {
			continue
		}
		attackers = append(attackers, a)
		if len(blockersOn(st, a.InstanceID)) > 0 {
			blocked = true
		}
	}
	if len(attackers) == 0 {
		return nil
	}
	held := map[string]bool{}
	if blocked || st.step != "declare_attackers" {
		// Blocks are declared: an attacker the bot's blockers all survive.
		for _, a := range attackers {
			bs := blockersOn(st, a.InstanceID)
			if len(bs) == 0 {
				continue
			}
			through := combatDamage(a)
			ok := true
			for _, b := range bs {
				if b.Controller != st.me || blockerDies(a, b) {
					ok = false
					break
				}
				through -= max(effectiveToughness(b), 0)
			}
			if ok && (!hasKeyword(a, "trample") || through <= 0) {
				held[a.InstanceID] = true
			}
		}
		return held
	}
	// Before blocks: match each attacker to an untapped creature of the
	// bot that blocks it and lives, the biggest attackers first.
	slices.SortStableFunc(attackers, func(x, y *protocol.CardView) int { return combatDamage(y) - combatDamage(x) })
	used := map[string]bool{}
	for _, a := range attackers {
		if hasKeyword(a, "menace") || hasKeyword(a, "double strike") {
			continue
		}
		for i := range st.view.Battlefield.Cards {
			b := &st.view.Battlefield.Cards[i]
			if b.Controller != st.me || b.Tapped || !isCreature(b) || used[b.InstanceID] || b.AttackingTarget != "" {
				continue
			}
			if !couldBlock(st, st.me, a, b) || blockerDies(a, b) {
				continue
			}
			used[b.InstanceID] = true
			held[a.InstanceID] = true
			break
		}
	}
	return held
}
