package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// held_pick_saving.go is #7808's Config.BestPickSavingOnce: what removing
// an in-combat pick saves this combat counts once, not twice.
//
// held_pick.go moves a removal card off a pick in combat with the bot when
// the card's best held pick is worth InCombatPickRatio (2.0) times the
// pick's price plus the combat's saving. The ratio is slack for two board
// prices that are estimates. The saving is not one: it is the life curve
// at the damage that would connect. Doubling it kept Infernal Grasp on a
// 4/4 flier (+5.37, saving 5.28) attacking the bot at 9 life, with a 10/10
// at home (+17.39): seed 580012, turn 7. So the bar is the ratio times the
// price, plus the saving.
//
// Two wider rules were tried and not kept: the plain sum with no ratio,
// and that sum with the card held instead of moved. The numbers are in
// docs/bot-measurements/7808-a-combat-saving-counts-once.md.

// inCombatBar is what the card's best held pick must be worth more than
// for the card to leave the in-combat pick id, priced v, whose removal
// saves saved this combat.
func (p *Policy) inCombatBar(st *state, id string, v, saved float64) float64 {
	if p.cfg.BestPickSavingOnce && p.savingIsAll(st, id) {
		return InCombatPickRatio*v + saved
	}
	return InCombatPickRatio * (v + saved)
}

// savingIsAll reports whether the saving attackerSaved or blockerSaved
// gives is all that removing id saves. For an attacker at the bot's
// planeswalker it is never taken to be: walkerAttackerSaved is a board price
// too, and no game has measured the lower bar there. For an attacker at the
// bot it is not when
//
//   - its hit is half or more of the bot's life, or of what is left on its
//     commander-damage track: a hit that size is answered;
//   - an attacker at the bot has infect, toxic or double strike, or is a
//     commander about to deal the last of its 21: the attack may be lethal
//     where the life total says it is not;
//   - the bot blocks it: the damage is not what is at stake;
//   - it, or something attached to it, declares a combat damage trigger;
//   - it is a chip attacker, which hold_chip_attack.go holds the card
//     through.
func (p *Policy) savingIsAll(st *state, id string) bool {
	atk := st.bf[id]
	if atk == nil || atk.AttackingTarget == "" {
		return true
	}
	if atk.AttackingTarget != st.me {
		return false
	}
	power := combatPower(atk)
	if st.myEval == nil || 2*power >= st.myEval.Life || atk.IsCommander && 2*power >= st.commanderTrack(atk) ||
		len(blockersOn(st, id)) > 0 || p.cfg.HoldThroughChip && p.chipAttacker(st, id) {
		return false
	}
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != st.me && c.AttackingTarget == st.me &&
			(hasKeyword(c, "infect") || hasKeyword(c, "double strike") || toxic(c) > 0 ||
				c.IsCommander && combatPower(c) >= st.commanderTrack(c)) {
			return false
		}
		if (c.InstanceID == id || c.AttachedTo != nil && c.AttachedTo.ID == id) && declaresHitTrigger(c) {
			return false
		}
	}
	return true
}

// declaresHitTrigger reports whether a triggered row of c is declared as a
// combat damage trigger. mayFireOnHit also counts a row that does not say
// when it fires, which is most of them.
func declaresHitTrigger(c *protocol.CardView) bool {
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.Fires == "combat_damage_to_player" {
			return true
		}
	}
	return false
}
