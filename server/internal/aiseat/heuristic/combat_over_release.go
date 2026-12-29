package heuristic

// combat_over_release.go is Config.CombatOverHoldsRemoval (#10061,
// judged133): once this combat's damage is dealt, a pick in combat with
// the bot no longer lets held instant removal go.
//
// HoldInstantRemoval (hold_removal.go, #6596) releases held removal at a
// pick that is in combat with the bot (inCombatWithMe), because removing
// it then stops the damage it is about to deal. An attacker stays
// attacking until the end of combat, so in the combat damage
// step and in the end of combat step that test still held after the
// damage was dealt, with nothing left to stop. judged133's seed 13310304,
// round 7, seq 1288: heuristic1 held Beast Within through blocks for the
// end step before its turn and Sower of Temptation (21.24). In the combat
// damage step, after Yuma, Proud Protector had hit it for 12, the release
// let Beast Within go at Yuma (7.12).
//
// With the switch on, the combat release is off in those two steps unless
// a damage step is still to come this combat (Turn.Upcoming names one:
// the regular damage after a first-strike step, or a last-strike step).
// The other releases are unchanged.

// combatDamageDone reports whether this combat's damage has all been
// dealt: the window is the combat damage or end of combat step, and no
// damage step is still to come.
func (st *state) combatDamageDone() bool {
	switch st.view.Turn.Step {
	case "combat_damage", "last_strike_damage", "end_combat":
	default:
		return false
	}
	return !stepUpcoming(st.view, "combat_damage") && !stepUpcoming(st.view, "last_strike_damage")
}

// liveCombat is fights limited to a combat whose damage is still to come,
// with Config.CombatOverHoldsRemoval on.
func (p *Policy) liveCombat(st *state, fights func(id string) bool) func(id string) bool {
	if !p.cfg.CombatOverHoldsRemoval || !st.combatDamageDone() {
		return fights
	}
	return func(string) bool { return false }
}
