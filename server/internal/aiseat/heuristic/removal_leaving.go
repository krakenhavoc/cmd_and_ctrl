package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// removal_leaving.go is #8591's Config.RemovalSeesLeaving: a removal,
// damage or steal pick at an opposing permanent that a waiting delayed
// trigger takes off the battlefield this turn is worth what the permanent
// still does before it goes.
//
// data118 found two casts at such creatures in 24 four-seat precon games,
// and both were wasted:
//
//   - seed 11800103, round 7: heuristic0 at 7 life cast Withering Torment
//     ("Destroy target creature or enchantment. You lose 2 life.") at the
//     myriad copy of Chittering Dispatcher attacking it (+1.99). The copy
//     is exiled at end of combat anyway, so the spell's 2 life matched the
//     2 damage it stopped, and the copy's leave trigger gave its
//     controller an Eldrazi Spawn.
//   - seed 11800102, round 13: heuristic2 at 34 life cast Putrefy at an
//     encore token of Lamentation (+5.56), sacrificed at the end step
//     anyway. It saved 5 life.
//
// The server sends what such a trigger removes (delayed_triggers[].removes,
// #7865), which host_leaves.go already reads for the bot's own Equipment
// and Aura hosts. Here the same field prices an opposing permanent:
//
//   - Before its combat begins, the pick keeps its price: a Sneak Attack
//     creature still attacks this turn.
//   - Attacking the bot unblocked, it is worth the combat damage it would
//     deal (Weights.lifeLossCost at the bot's life).
//   - Attacking another seat, out of combat, or once its combat damage is
//     dealt, it is worth nothing.
//   - Blocked, blocking or attacking one of the bot's permanents, it keeps
//     its price: whether it kills a creature or a planeswalker of the bot's
//     is combat's question, and these rules don't answer it.

// leavingTargetValue is a pick at opposing permanent c when a delayed
// trigger takes it away this turn. ok is false when the switch is off, c
// does not leave, or the pick keeps its ordinary price.
func (st *state) leavingTargetValue(cfg Config, c *protocol.CardView) (float64, bool) {
	if !cfg.RemovalSeesLeaving || c == nil || c.Controller == st.me || st.leavingHow(c) == "" {
		return 0, false
	}
	switch st.view.Turn.Step {
	case "declare_attackers", "declare_blockers", "first_strike_damage":
	case "combat_damage", "end_combat", "postcombat_main", "end", "cleanup":
		return 0, true
	default:
		// Its combat is still to come: it may yet attack.
		return 0, false
	}
	if c.BlockingTarget != "" || len(c.BlockingTargets) > 0 {
		return 0, false
	}
	if c.AttackingTarget == "" {
		return 0, true
	}
	if len(blockersOn(st, c.InstanceID)) > 0 {
		return 0, false
	}
	if !st.atUs(c.AttackingTarget) {
		if t := st.bf[c.AttackingTarget]; t != nil && st.countsAsMine(t) {
			return 0, false
		}
		return 0, true
	}
	dmg := combatDamage(c)
	if st.view.Turn.Step == "first_strike_damage" {
		dmg = 0
		if hasKeyword(c, "double strike") || !hasKeyword(c, "first strike") {
			dmg = combatPower(c)
		}
	}
	if dmg <= 0 {
		return 0, true
	}
	return st.w.lifeLossCost(st.myLife(), float64(dmg*st.damageToMeFactor())), true
}
