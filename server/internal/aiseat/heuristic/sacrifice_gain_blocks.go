package heuristic

// sacrifice_gain_blocks.go — #8233: a defender's free sacrifice outlet
// and its life-gain death payoffs in the kill checks
// (Config.SacrificeGainBlocks).
//
// #6727 taught unblockedPower and lethalCombat that a lifelink blocker
// gains its controller life in the middle of the swing. A seat can gain
// life another way that needs no mana and no card in hand: it
// sacrifices its own creatures to a free outlet while a death payoff
// that gains life is on the battlefield. Audit bot123, seed 12300203,
// round 7: heuristic2 was on 23 with Teysa Karlov, Cruel Celebrant and
// Spawning Pit. The bot sent four attackers, the trim called the seat
// dead with nothing to spare, and Imperiosaur stayed home. heuristic2
// chumped, sacrificed the Celebrant to the Pit, gained 2 (Teysa doubles
// the trigger) and lived on 2.
//
// With the knob on, both checks also take off what the seat gains by
// sacrificing every creature it controls to the outlet, in the drain
// count's death order (deathOrder): each death fires every life-gain
// death payoff still on its battlefield, its own included unless the
// row is an "another creature" one, times one plus its living doublers.
// The outlets never die in the count. That only ever makes a kill
// rarer, the direction these estimates are allowed to err, as #6727's
// lifelink does.

// sacrificeGain is the life defender gains by sacrificing its creatures
// to a free outlet it controls, through its own life-gain death payoffs.
// Zero with the knob off, without an outlet, or for the bot itself.
func sacrificeGain(st *state, defender string) int {
	if st == nil || !st.sacGainBlocks || defender == st.me {
		return 0
	}
	// Both halves first: most boards have neither, and a body's death is
	// read off the whole battlefield (deathStopped, #8623).
	outlet, gains := false, false
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != defender || isLand(c) {
			continue
		}
		outlet = outlet || hasSacrificeOutlet(c)
		for _, r := range deathDrainRows(c) {
			gains = gains || r.gain > 0
		}
	}
	if !outlet || !gains {
		return 0
	}
	var bodies []drainBody
	for i := range st.view.Battlefield.Cards {
		c := &st.view.Battlefield.Cards[i]
		if c.Controller != defender || isLand(c) {
			continue
		}
		b := drainBody{
			id:       c.InstanceID,
			creature: isCreature(c) && !st.deathStopped(c),
			extra:    deathExtraTriggers(c),
			outlet:   hasSacrificeOutlet(c),
			token:    c.IsToken,
		}
		for _, r := range st.tokenRowsRead(deathDrainRows(c)) {
			if r.gain > 0 {
				b.rows = append(b.rows, drainRow{gain: r.gain, othersOnly: r.othersOnly, tokensOnly: r.tokensOnly})
			}
		}
		if !b.creature && len(b.rows) == 0 && b.extra == 0 && !b.outlet {
			continue
		}
		bodies = append(bodies, b)
	}
	gain := 0
	dead := make([]bool, len(bodies))
	for _, d := range deathOrder(bodies) {
		mult := 1
		for i := range bodies {
			if !dead[i] {
				mult += bodies[i].extra
			}
		}
		for i := range bodies {
			if dead[i] {
				continue
			}
			for _, r := range bodies[i].rows {
				if r.othersOnly && i == d {
					continue
				}
				if r.tokensOnly && !bodies[d].token { // #9480
					continue
				}
				gain += mult * r.gain
			}
		}
		dead[d] = true
	}
	return gain
}

// netOfSacrificeGain is through less defender's sacrificeGain, never
// below zero.
func netOfSacrificeGain(st *state, defender string, through int) int {
	if g := sacrificeGain(st, defender); g > 0 {
		return max(through-g, 0)
	}
	return through
}
