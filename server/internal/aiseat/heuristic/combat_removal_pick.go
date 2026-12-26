package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// combat_removal_pick.go is #8302's Config.CombatRemovalAimsAtMe: a row
// whose whole effect takes its target attacking creature out of combat
// (Labyrinth of Skophos's "{4}, {T}: Remove target attacking or blocking
// creature from combat.") spent on an opponent's attacker aimed at
// another player gives the bot nothing.
//
// The row declared no purpose, so moves.go priced its pick as harm, by the
// attacker's threat, whoever it was attacking. In data96's seed 9696600,
// round 8, heuristic2 on 14 life faced exactly 14 (Felix Five-Boots and
// Shadowmage Infiltrator) with Selfless Squire in hand, and spent all four
// of its mana taking out Nighthawk Scavenger (+12.69), which was attacking
// heuristic0 on 4. Nothing was left for the Squire in declare blockers,
// and the 14 killed it. Seed 9696502, round 12: Fate Unraveler, attacking
// a seat on 8, at +6.87.
//
// With the switch on, such a pick of an opponent's attacker aimed at a
// player other than the bot, or at a permanent the bot doesn't control, is
// declined as an empty activation. An attacker aimed at the bot or its
// permanents, a blocker, and the bot's own creature keep their price.
// The row declares `removes_attacker` (game.Purpose.RemovesAttacker).
// #8255's maze_pick.go is the same rule for a Maze of Ith row, which
// declares `shields_attacker`.

// combatRemovalRow reports whether row declares that its whole effect
// removes its target attacking creature from combat (RemovesAttacker).
func combatRemovalRow(row *protocol.ActivatedAbilityView) bool {
	return row != nil && row.Purpose != nil && row.Purpose.RemovesAttacker
}

// combatRemovalElsewhere reports whether every pick is an opponent's
// attacker aimed at a player other than the bot, or at a permanent the
// bot doesn't control.
func (st *state) combatRemovalElsewhere(targets []targetRef) bool {
	if len(targets) == 0 {
		return false
	}
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind == "player" || c == nil || c.Controller == st.me || c.AttackingTarget == "" || st.atUs(c.AttackingTarget) {
			return false
		}
		if at := st.bf[c.AttackingTarget]; at != nil && st.ally(at.Controller) {
			return false
		}
	}
	return true
}
