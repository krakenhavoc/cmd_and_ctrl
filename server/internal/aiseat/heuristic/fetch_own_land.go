package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// fetch_own_land.go is #8239's Config.FetchCountsItsLand: a fetch land
// that makes no mana itself is priced with the first land it puts down as
// a mana source, and its life at the life the bot pays it at.
//
// fetchLandfallValue (#3146) counts as ramp only the lands beyond the one
// the fetch sacrifices, as if the fetch were a land like any other. It
// isn't: Windswept Heath taps for nothing, so the Forest it finds is a
// mana the bot did not have. Nothing priced that, while the 1 life was
// priced at the life the opposing board leaves (declared_life.go, #7117),
// quadratic under DangerLife: with a strong attacker on the table, as
// the bot's last point. Under any pressure the fetch went negative and
// stayed on the battlefield making nothing. Marsh Flats at 8 life facing
// an 18-power board was −3.42 in every window for the rest of the game
// (bot124, seed 12400003, rounds 11–13), and Windswept Heath at 13 life
// −1.42 (seed 12400103, round 9).
//
// With the switch on, the first land counts ManaSource, as the lands
// beyond it already do, and the life is charged at the bot's life now:
// costValue's price, less the LifePayoff proxy as for any declared row.
// #7117's attack reading stays where the point is what puts the bot in
// the strongest attack's reach (10 life facing 9 power). Out of reach,
// or in it either way, the point changes no attack, and it buys mana for
// every turn after. Near death (7 life and under) the price still wins and the
// fetch waits. When the fetch is cracked stays the business of the hold
// rules (the end step before the bot's turn, a landfall payoff cast
// first). A fetch with a mana ability of its own (Myriad Landscape)
// replaces one mana source with another and gets neither.

// fetchCountsItsLand reports whether the switch applies to src's row: a
// fetch land of the bot's (fetchRow) that makes no mana itself.
func (p *Policy) fetchCountsItsLand(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, ps purposeSet) bool {
	return p.cfg.FetchCountsItsLand && p.cfg.PriceFetchLandfall && p.cfg.PricePurposes &&
		src != nil && len(src.ManaAbilities) == 0 && st.fetchRow(src, row, ps)
}

// fetchOwnLandValue is what the first land a fetch puts down adds: a
// mana source the bot did not have.
func (p *Policy) fetchOwnLandValue(st *state, src *protocol.CardView, row *protocol.ActivatedAbilityView, ps purposeSet) float64 {
	if !p.fetchCountsItsLand(st, src, row, ps) {
		return 0
	}
	return st.w.ManaSource
}

// lifeEntersReach reports that paying life puts the bot within the
// strongest opponent's attack (attackReach) when it is not already.
func (p *Policy) lifeEntersReach(st *state, life int) bool {
	if st.myEval == nil {
		return false
	}
	now, reach := st.myEval.Life, p.attackReach(st)
	return now > reach && now-life <= reach
}
