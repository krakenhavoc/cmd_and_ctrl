package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestThePlanCountsTheLandsTheBotWouldUntap is Config.UntapForHand in the
// plan (#7634): a spell that untaps n lands, then a card in a colour the
// bot's other tapped lands could crowd out.
func TestThePlanCountsTheLandsTheBotWouldUntap(t *testing.T) {
	tapped := func(c *protocol.CardView) { c.Tapped = true }
	island, forest := planLand("{U}"), planLand("{G}")
	spent := planLand("{G}", tapped)
	maze := protocol.CardView{Name: "Maze of Ith", TypeLine: "Land", Tapped: true}
	for _, tc := range []struct {
		name          string
		bf            []protocol.CardView
		first, second string
		n             int
		off, on       bool
	}{
		{"the Island that paid comes back", []protocol.CardView{island, forest, forest, forest, spent, spent, spent}, "{2}{U}", "{3}{U}", 3, false, true},
		{"a land with no mana is not the pick", []protocol.CardView{island, island, maze}, "{1}{U}", "{1}{U}", 2, false, true},
		{"one Island never makes two blue", []protocol.CardView{island, forest, forest, forest, spent, spent, spent}, "{2}{U}", "{2}{U}{U}", 3, false, false},
		{"n lands never make more than n mana", []protocol.CardView{island, forest, forest, forest, spent, spent, spent}, "{2}{U}", "{4}{U}", 3, false, false},
		{"a second Island tapped earlier is picked too", []protocol.CardView{island, forest, forest, forest, spent, spent, planLand("{U}", tapped)}, "{2}{U}", "{2}{U}{U}", 3, false, true},
	} {
		for _, on := range []bool{false, true} {
			me := uuid.New()
			st := &state{me: me.String(), bf: map[string]*protocol.CardView{}}
			v := planSeatView(me, append([]protocol.CardView(nil), tc.bf...))
			v.Seats[0].Hand.Cards = []protocol.CardView{{InstanceID: uuid.NewString(), Purpose: &protocol.PurposeView{RefundsLands: tc.n}}}
			st.view, st.seat = &v, &v.Seats[0]
			p := New()
			p.cfg.UntapForHand = on
			cands := []*planCandidate{
				{cost: parseManaCost(tc.first, 0), refund: p.landRefundOf(st, purposeSet{refundsLands: tc.n})},
				{cost: parseManaCost(tc.second, 0)},
			}
			want := tc.off
			if on {
				want = tc.on
			}
			if got := planFeasible(st.manaAvailable(p.manaModel(st)), cands, identityOrder(2), 3, nil); got != want {
				t.Errorf("%s: UntapForHand %v: payable = %v, want %v", tc.name, on, got, want)
			}
		}
	}
}
