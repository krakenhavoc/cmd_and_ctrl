package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enter_exile_each.go is Config.PriceEnterExileEach (#7986): a permanent
// whose enters trigger exiles, for each opponent, up to one nonland
// permanent that player controls is priced with those removals.
//
// Grasp of Fate was offered 36 times in judged65's two dsc-miracle-worker
// games and never cast: its trigger declared nothing, so the cast was a
// +0.90 enchantment, below Spirit-Sister's Call while Disa the Restless
// was a legal pick (seed 6565100, round 6). #7040's EntersRemovesCreature
// prices the n best opposing creatures wherever they are, which neither
// limits the picks to one per opponent nor sees a noncreature. The card now
// declares `enters_exiles_each_opponent`, and each live opponent's best
// nonland permanent is priced as a removal spell's pick on it
// (targetsValue), as enter_destroy.go prices its one pick.
//
// Off (the baseline and the arena's
// `heuristic-without:PriceEnterExileEach`) the trigger is left out, as
// before.

// enterExileEachValue is what c's declared per-opponent enters exile is
// worth: the removal price of the best nonland permanent of each live
// opponent, summed.
func (p *Policy) enterExileEachValue(st *state, c *protocol.CardView) float64 {
	if !p.cfg.PriceEnterExileEach || c == nil || c.Purpose == nil || !c.Purpose.EntersExilesEachOpponent || st.view == nil {
		return 0
	}
	best := map[string]float64{}
	for i := range st.view.Battlefield.Cards {
		t := &st.view.Battlefield.Cards[i]
		if t.Controller == st.me || isLand(t) || st.passesAway(t) || st.ownPasser(t) {
			continue
		}
		if v := st.targetsValue(p.cfg, []targetRef{{Kind: "card", ID: t.InstanceID}}); v > best[t.Controller] {
			best[t.Controller] = v
		}
	}
	var v float64
	for _, o := range st.opps {
		v += best[o.ID]
	}
	return v
}
