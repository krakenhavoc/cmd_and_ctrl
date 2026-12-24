package heuristic

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6665: both readers of a sweep agree on "colored" and on "mana value X or
// less": the price of the bot's own (sweepShare) and what an opponent's
// takes (sweepRemoves).
func TestSweepOfColoredPermanentsUpToX(t *testing.T) {
	s := &protocol.SweepView{Matches: coloredXSweep, How: "exile"}
	st := &state{me: "me", evals: map[string]*SeatEval{"me": {}, "opp": {}}}
	for _, c := range []struct {
		name string
		card protocol.CardView
		x    int
		want float64
	}{
		{"colored, at X", protocol.CardView{ManaCost: "{2}{W}{W}", Colors: []string{"W"}}, 4, 1},
		{"colored, above X", protocol.CardView{ManaCost: "{2}{W}{W}", Colors: []string{"W"}}, 3, 0},
		{"colorless", protocol.CardView{ManaCost: "{4}"}, 4, 0},
		{"a colored token at X=0", protocol.CardView{Colors: []string{"G"}, IsToken: true}, 0, 1},
		{"a colored land at X=0", protocol.CardView{TypeLine: "Land Creature — Forest Dryad", Colors: []string{"G"}}, 0, 1},
	} {
		c.card.Controller = "opp"
		if got := st.sweepShare(&c.card, s, c.x); got != c.want {
			t.Errorf("%s: sweepShare = %v, want %v", c.name, got, c.want)
		}
		if got := st.sweepRemoves(&c.card, s, "me", c.x); got != c.want {
			t.Errorf("%s: sweepRemoves = %v, want %v", c.name, got, c.want)
		}
	}
}
