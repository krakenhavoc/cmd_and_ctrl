package heuristic

// damage_reflect_back.go is Config.DamageReflectBack (#10330): what an
// opponent's reflecting row hands back to the bot for the damage its
// attacker's division deals.
//
// judged-5d2b2c0e-2313-s3: on 5 life, the bot's Curator Beastie (9/9) was
// blocked by Dire Fleet Daredevil, Otepec Huntmaster and an opponent's
// Wrathful Raptors ("Whenever a Dinosaur you control is dealt damage, it
// deals that much damage to any target that isn't a Dinosaur"). Of the two
// divisions on offer, damageKillsValue (#6901) priced 5 to the Raptors
// above 5 to the Daredevil, since each killed two blockers and the
// Raptors are worth more. The Raptors dealt the 5 back and the bot died;
// the other division handed back 2.
//
// #6610's reflectsDamageOf reads the row for the bot's own reflectors. Here
// it is read on the opponent's side: each opponent row that reflects the
// damage dealt to a creature of its subtype that opponent controls deals
// that much again, and the opponent picks the target, so the bot counts
// it at its own face. That total comes off the division's price at the
// life price (LifeCostValue), and a division whose total is the bot's
// last life is refused (suicideValue), so any other division wins. Nothing
// is charged when the bot can't be dealt damage or can't be targeted.

// reflectBackCharge is v, the price of the division ap, less what the
// opponents' reflecting rows hand back to the bot for it.
func (st *state) reflectBackCharge(ap damageAssignParams, v float64) float64 {
	n := st.reflectedBack(ap)
	if n <= 0 || st.myEval == nil {
		return v
	}
	if n >= st.myEval.Life {
		return suicideValue
	}
	return v - st.w.LifeCostValue(st.myEval.Life, n)
}

// reflectedBack is the damage the opponents' ReflectsDamageOf rows deal on
// for the division ap: each row once for each of its controller's
// creatures of its subtype the division damages, by the amount dealt.
func (st *state) reflectedBack(ap damageAssignParams) int {
	if st.myEval == nil || st.myEval.NoDamage || st.untargetable(st.me) {
		return 0
	}
	rows := map[string][]string{} // controller → reflected subtypes, one per row
	for _, c := range st.bfCards() {
		if c.Controller == st.me || c.Unimplemented || st.doomedOnStack(c, true, true) {
			continue
		}
		for i := range c.AbilityRows {
			if r := &c.AbilityRows[i]; r.Kind == "triggered" && r.Purpose != nil && r.Purpose.ReflectsDamageOf != "" {
				rows[c.Controller] = append(rows[c.Controller], r.Purpose.ReflectsDamageOf)
			}
		}
	}
	if len(rows) == 0 {
		return 0
	}
	n := 0
	for _, a := range ap.Assignments {
		b := st.bf[a.BlockerID]
		if b == nil || a.Amount <= 0 || b.Controller == st.me {
			continue
		}
		for _, sub := range rows[b.Controller] {
			if typeLineWord(b.TypeLine, sub) {
				n += a.Amount
			}
		}
	}
	return n
}
