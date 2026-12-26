package heuristic

// crown_wide.go is Config.WideSwingTakesCrown (#8267): a whole swing
// (attack_wide.go) that puts damage through on the monarch, or on the
// player with the initiative, takes the crown.
//
// Combat damage to the monarch makes the attacking player the monarch
// (CR 725.2), and combat damage to the player with the initiative takes
// it (CR 726.3a). #7225's crownStealValue prices that for one attacker,
// but only when attackValueOf already reads that attacker as connecting:
// a first 1/1 into two blockers never is, so the creature-at-a-time
// price passes, and AttackWide's swing priced only the damage. Seven 1/1
// Soldiers stayed home against the monarch's 13/13 and 5/5, where five
// would have connected and taken the crown (judged79, seed 7979303,
// judged-8aa58d29-1699-s1). With the switch on, a swing with damage
// through is worth CrownCards cards for each crown the defender holds,
// as #7225 prices them. A swing under way keeps that price while its
// members are declared one window at a time. A lethal swing needs no
// crown.

// wideCrownValue is what the crowns def holds add to a swing at def
// that puts through damage.
func (p *Policy) wideCrownValue(st *state, def *SeatEval, through int) float64 {
	if !p.cfg.WideSwingTakesCrown || !p.cfg.AttackForCrown || def == nil || def.ID == st.me || def.NoDamage || through <= 0 {
		return 0
	}
	n := crownsHeld(st.view, def.ID)
	if n == 0 {
		return 0
	}
	return float64(n) * p.cfg.CrownCards * st.w.Hand
}
