package heuristic

// combat_removal_pending.go is #8380's Config.PendingCombatRemoval: an
// attacker the bot's own Labyrinth of Skophos activation is already
// taking out of combat deals the bot no combat damage.
//
// data101, seed 10110601 round 13: heuristic3 on 22 life faced a 16/16
// trampling Kalonian Hydra, Evercoat Ursine and Tekuthal, Inquiry
// Dominus. It activated Labyrinth of Skophos ("{4}, {T}: Remove target
// attacking or blocking creature from combat.") at the Hydra, and with
// that on the stack cast Fateful Absence at the same Hydra at +68.96, the
// price it had on an empty stack: the Hydra's 16 was still counted at the
// bot, so the pick kept the credit for stopping a lethal attack
// (attacker_save.go) that the Labyrinth had already stopped. stack_doom.go
// reads a pending removal or exile, but #8302's RemovesAttacker leaves the
// permanent alive, out of combat.
//
// With the switch on, an attacker that a pending activation the bot
// controls targets, whose row declares RemovesAttacker, is left out of
// the combat damage coming at the bot (incomingCombatDamage, the damage
// attackerSaved prices, and combatDamageComing, which a fog or a shield
// is priced by: Riot Control after the Labyrinth already stopped the
// lethal attack saves nothing it needed to). Its body is still priced as before: what
// is left of a second answer is removing a creature that is no longer
// attacking. An opponent's Labyrinth is not read: it may be aimed to
// let the attacker's other blockers die. A teammate's is, with
// Config.MateCombatRemoval (#9574). Like the bot's other stack
// reads, this bets on the item resolving.

// leavesCombat reports whether the attacker id is the target of a
// pending RemovesAttacker activation of the bot's own, or of its
// teammate's.
func (st *state) leavesCombat(id string) bool {
	if !st.pendingCombatRemoval || len(st.view.StackItems) == 0 {
		return false
	}
	if st.leaving == nil {
		st.leaving = map[string]bool{}
		for i := range st.view.StackItems {
			it := &st.view.StackItems[i]
			if !(it.Controller == st.me || st.mateCombatRemoval && st.mate(it.Controller)) || it.Kind != "activated" {
				continue
			}
			if _, row := st.stackItemRow(it); !combatRemovalRow(row) {
				continue
			}
			for _, ref := range it.Targets {
				st.leaving[ref.ID] = true
			}
		}
	}
	return st.leaving[id]
}
