package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"

// doomed_life_outlet.go is Config.DoomedLifeOutlets: a sacrifice outlet
// whose only other cost is a little life clears the dying-anyway bar.
//
// dyingAnywayEligible gives ADR 0126 §7's leftover bar to a move whose
// every non-mana cost is a permanent the bot is about to lose, and it
// refused any move with life in its cost. Warren Soultrader's "Pay 1
// life, Sacrifice another creature: Create a Treasure token." is the
// aristocrats decks' commonest outlet, so a chump blocker beside it died
// for nothing while one beside Viscera Seer was sacrificed first. In the
// round-15 mixed-table study (#3615, seeds 38000–38712, 208 games), of
// the creatures today's heuristic lost in combat while killing nothing
// with an outlet offered after blocks, 24 of 31 were sacrificed; 6 of
// the 7 left died beside an untapped Soultrader.
//
// The life is still priced by costValue, on the quadratic life curve;
// this only lets the move take the bar. It is allowed when the cost is
// at most doomedOutletMaxLife, none of it pays a Phyrexian symbol or a
// target tax, and the bot keeps at least doomedOutletLifeAfter.

const (
	// doomedOutletMaxLife is the most life the bar lets an outlet cost.
	doomedOutletMaxLife = 2
	// doomedOutletLifeAfter is the life the bot must keep after paying.
	doomedOutletLifeAfter = 10
)

// doomedLifeOK reports whether c's life is small enough, at the bot's
// life, for a dying-anyway sacrifice to take the bar with it.
func (p *Policy) doomedLifeOK(st *state, c *legal.MoveCost) bool {
	if !p.cfg.DoomedLifeOutlets || c == nil || c.Life <= 0 || c.Life > doomedOutletMaxLife {
		return false
	}
	if c.PhyrexianLife > 0 || c.TargetTaxLife > 0 || st.myEval == nil {
		return false
	}
	return st.myEval.Life-c.Life >= st.lifeBar(doomedOutletLifeAfter)
}
