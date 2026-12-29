package heuristic

// star_removal.go is #9888's Config.StarAllyRemoval.
//
// ADR 0252 §6 makes the focus of the bot's attacks and removal an enemy
// whenever one is in the game. Removal didn't follow: removalBoost scales
// a pick by LeaderBoost only for the table threat model's leader, and by
// 1 for everyone else, so an ally of convenience's permanent (an
// opponent whose departure wins the bot nothing) was priced as an
// enemy's, and the bigger body won. judged125 counted 46 of 135 targeted
// removal picks at an ally's permanent at Star tables, among them a
// turn-2 Wild Slash at the ally's Knight of the White Orchid (2.04) over
// the enemy's Viscera Seer (0.80) in seed 12500402. Counters split the
// same way (9 of 17), through answerBoost.
//
// So at a Star table a pick at an ally of convenience is scaled by that
// ally's weight over an enemy's. An ally one departure from winning
// (StarRacingAllyWeight) is not an ally of convenience and is unchanged,
// and so is every other table.

// starAllyShare is the factor a removal or answer pick at something seat
// controls is scaled by: StarAllyWeight / StarEnemyWeight for an ally of
// convenience at a Star table, else 1.
func (st *state) starAllyShare(cfg Config, seat string) float64 {
	if !cfg.StarAllyRemoval || !cfg.StarAware || seat == st.me || !starAllyOfConvenience(st.evals[seat]) {
		return 1
	}
	return StarAllyWeight / StarEnemyWeight
}
