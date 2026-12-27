package heuristic

import (
	"strconv"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// landing_sweep.go is Config.PriceLandingSweep (#7633): a planeswalker's
// cast is priced with a sweep it can make the turn it lands.
//
// PriceLandingAbility (landing_ability.go, #6715) adds the best targeted
// removal and left sweeps out. So Elspeth, Sun's Champion was worth her
// body alone (+4.60) facing boards her −3 would clear, and the bot cast
// two creatures instead (judged-bd926ae1-1304-s2).
//
// The sweep is worth what the same sweep is worth as a spell (sweepValue),
// the bot's own losses included, less the loyalty it spends and the life
// its deaths cost. One loyalty ability is activated a turn (CR 606.3), so
// it competes with the targeted removal and is not added to it. A sweep
// that takes the walker's last loyalty is left out: the body the cast is
// priced on would be gone. So is a −X.

// landingSweepValue is what the best sweep c could make on landing adds to
// its cast, or zero.
func (p *Policy) landingSweepValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceLandingSweep || c.StartingLoyalty <= 0 {
		return 0
	}
	best := 0.0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind != "activated" || r.Purpose == nil || r.Purpose.Sweep == nil {
			continue
		}
		cost, ok := loyaltyLabelCost(r.Label)
		if !ok || c.StartingLoyalty+cost <= 0 {
			continue
		}
		sweeps := []protocol.SweepView{*r.Purpose.Sweep}
		drain, refused := p.sweepDrainCost(st, sweeps, 0, nil)
		if refused {
			continue
		}
		best = max(best, p.sweepValue(st, sweeps, 0, nil)-drain-st.w.Loyalty*float64(max(-cost, 0)))
	}
	return best
}

// loyaltyLabelCost is the signed loyalty cost a row's label opens with: -3
// for "−3: Destroy ...", 1 for "+1: ...". A card in hand sends its rows as
// labels, without the cost field a permanent's rows have.
func loyaltyLabelCost(label string) (int, bool) {
	head, _, ok := strings.Cut(label, ":")
	if !ok {
		return 0, false
	}
	n, err := strconv.Atoi(strings.Replace(strings.TrimSpace(head), "−", "-", 1))
	return n, err == nil
}
