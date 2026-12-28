package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// sacrificed_engine_cost_test.go is Config.SacrificeCostKeepsEngines's
// guards (#9470); its board is aiseat/stolen_commander_cost_bot_test.go.

func keepsEngines(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.SacrificeCostKeepsEngines = on
	return heuristic.NewWithConfig(c)
}

// stolenFodderWindow is chatterfangWindow with its first Squirrel, the X=1
// cost, changed by mut.
func stolenFodderWindow(t *testing.T, mut cardOpt, opts ...viewOpt) aiseat.Input {
	t.Helper()
	in := chatterfangWindow(t, creature(cardID(5), 1, "Warkite Marauder", 2, 1, keywords("flying"),
		func(c *protocol.CardView) { c.ManaCost = "{1}{U}" }))
	for i := range in.View.Battlefield.Cards {
		if c := &in.View.Battlefield.Cards[i]; c.InstanceID == cardID(10) {
			c.Owner, c.IsToken, c.IsCommander, c.Power, c.Toughness = seatID(1).String(), false, true, 3, 3
			if mut != nil {
				mut(c)
			}
		}
	}
	for _, o := range opts {
		o(&in.View)
	}
	return in
}

// x1Price is what p's trace prices the X=1 activation at.
func x1Price(t *testing.T, p *heuristic.Policy, in aiseat.Input) float64 {
	t.Helper()
	_, tr, err := p.DecideTraced(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range tr.Candidates {
		if c.Index == 1 {
			return c.Value
		}
	}
	t.Fatal("the X=1 move has no price")
	return 0
}

func TestSacrificedStolenCommanderIsCharged(t *testing.T) {
	forGoodLog := stolen(8, cardID(10), cardID(50), forGood)
	for _, tc := range []struct {
		name    string
		in      aiseat.Input
		charged bool
	}{
		{"stolen for good, on an earlier turn", stolenFodderWindow(t, nil), true},
		{"stolen for good this turn", stolenFodderWindow(t, nil, forGoodLog), true},
		{"stolen until end of turn", stolenFodderWindow(t, nil, stolen(8, cardID(10), cardID(50), untilEOT)), false},
		{"a stolen creature that is no commander", stolenFodderWindow(t, func(c *protocol.CardView) { c.IsCommander = false }), false},
		{"sacrificed at the end step anyway", stolenFodderWindow(t, nil, func(v *protocol.GameView) {
			v.DelayedTriggers = append(v.DelayedTriggers, protocol.DelayedTriggerView{At: "end",
				Removes: &protocol.DelayedRemovalView{How: "sacrifice", Cards: []string{cardID(10)}}})
		}), false},
	} {
		on, off := x1Price(t, keepsEngines(true), tc.in), x1Price(t, keepsEngines(false), tc.in)
		if charged := on < off; charged != tc.charged {
			t.Errorf("%s: X=1 is priced %.2f with the switch on and %.2f with it off, want charged %v", tc.name, on, off, tc.charged)
		}
	}
}
