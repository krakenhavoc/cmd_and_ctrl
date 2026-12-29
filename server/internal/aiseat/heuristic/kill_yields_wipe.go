package heuristic

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// kill_yields_wipe.go is Config.KillYieldsToWipe (#10083, bot322's
// board-wipe timing audit).
//
// lethalLine (#6610) casts a kill line's first piece before anything the
// ordinary scoring prefers. When the kill ends the game that is right.
// When it doesn't, the seat it kills may be the least of the bot's
// problems. In seed 3222002, round 6, esper-control sat at 33 life
// holding Farewell and Day of Judgment (+35.63 and +31.53) against
// mono-green-stompy's five creatures with 33 power. The search found
// "Pull from Tomorrow kills heuristic1 (0 to spare)": Y'shtola's cast
// trigger and the attack finished a seat at 3 life whose board was two
// creatures with 3 power. Pull from Tomorrow took the six mana Farewell
// needed, the green seat hit the bot for 30 and it died the next round.
//
// With the switch on, a kill line yields to the ordinary scoring when:
//
//   - an opponent outside the seats the line kills, and outside the
//     target's team, is still in the game afterwards;
//   - the line holds no sweep of its own;
//   - a castable wipe outside the line is priced at LethalBonus or more,
//     the price of a kill, both as a move (valueOf) and as a sweep of
//     every board but the target's (sweepValue with the target's
//     permanents spared, since the kill takes that board away anyway);
//   - and the bot's mana can't pay for the line and the wipe together.
//     When it can, the kill goes first and the wipe is still there.

// killYieldsToWipe reports whether kill line plan should give way to a
// wipe among moves.
func (p *Policy) killYieldsToWipe(st *state, moves []legal.Move, plan lethalPlan) bool {
	if !p.cfg.KillYieldsToWipe || !p.cfg.PriceSweeps || st.view == nil || len(plan.pieces) == 0 {
		return false
	}
	// The game goes on: some opponent outside the target's team lives
	// through every kill the line makes.
	left := 0
	for _, id := range st.livingOpponentIDs() {
		if id != plan.target && !st.sameTeam(id, plan.target) {
			left++
		}
	}
	if left-(plan.kills-1) <= 0 {
		return false
	}
	inLine := make(map[int]bool, len(plan.pieces))
	for _, k := range plan.pieces {
		if k.wipesOwn || len(castPurpose(k.card, decode[castParams](k.move.Params)).sweeps) > 0 {
			return false
		}
		inLine[k.index] = true
	}
	spares := map[string]bool{}
	for i := range st.view.Battlefield.Cards {
		if c := &st.view.Battlefield.Cards[i]; c.Controller == plan.target {
			spares[c.InstanceID] = true
		}
	}
	base := st.manaAvailable(p.manaModel(st))
	scratch := make([]manaUnit, 0, len(base)+8)
	for i := range moves {
		m := moves[i]
		if inLine[i] || !planEligible(m) {
			continue
		}
		cp := decode[castParams](m.Params)
		card := st.castCard(cp)
		if card == nil {
			continue
		}
		sweeps := castPurpose(card, cp).sweeps
		if len(sweeps) == 0 {
			continue
		}
		if p.sweepValue(st, sweeps, cp.XValue, spares) < p.cfg.LethalBonus {
			continue
		}
		if v, _ := p.valueOf(st, m); v < p.cfg.LethalBonus {
			continue
		}
		cost, ok := st.planCastCost(m, card, cp)
		if !ok {
			continue
		}
		both := append(slices.Clone(plan.pieces), &killPiece{index: i, move: m, card: card, cost: cost})
		if lineFeasible(base, both, scratch) {
			continue
		}
		return true
	}
	return false
}
