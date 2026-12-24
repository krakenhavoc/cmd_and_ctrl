package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestLandRefundCountsOnlyWhatIsSureToComeBack is plan_land_refunds.go's
// mana, on its own: a spell that untaps n lands, then a second card.
func TestLandRefundCountsOnlyWhatIsSureToComeBack(t *testing.T) {
	tapped := func(c *protocol.CardView) { c.Tapped = true }
	island, swamp := planLand("{U}"), planLand("{B}")
	maze := protocol.CardView{Name: "Maze of Ith", TypeLine: "Land", Tapped: true}
	rock := protocol.CardView{Name: "Sol Ring", TypeLine: "Artifact",
		ManaAbilities: []protocol.ManaAbilityView{{TapCost: true, Produced: "{C}{C}"}}}
	for _, tc := range []struct {
		name       string
		bf         []protocol.CardView
		pool       []string
		n          int
		first      string
		second     string
		rocksFirst bool // KeepManaSources off
		want       bool
	}{
		{name: "the lands that paid come back", bf: []protocol.CardView{island, island, swamp}, n: 3, first: "{2}{U}", second: "{1}{U}{U}", want: true},
		{name: "no more than n", bf: []protocol.CardView{island, island, island}, n: 2, first: "{2}{U}", second: "{2}{U}"},
		{name: "exactly n of them", bf: []protocol.CardView{island, island, island}, n: 2, first: "{2}{U}", second: "{U}{U}", want: true},
		{name: "a land tapped earlier comes back too", bf: []protocol.CardView{island, island, planLand("{B}", tapped)}, n: 3, first: "{1}{U}", second: "{1}{U}{B}", want: true},
		{name: "a colour the worst choice loses is not counted", bf: []protocol.CardView{island, island, planLand("{B}", tapped), planLand("{B}", tapped)}, n: 2, first: "{1}{U}", second: "{U}"},
		{name: "a colour every choice keeps is", bf: []protocol.CardView{island, island, planLand("{B}", tapped)}, n: 2, first: "{1}{U}", second: "{1}{U}", want: true},
		{name: "a tapped land with no mana may be the one untapped", bf: []protocol.CardView{island, island, maze}, n: 2, first: "{1}{U}", second: "{1}{U}"},
		{name: "a rock kept out of the payment still taps", bf: []protocol.CardView{island, island, island, rock}, n: 3, first: "{2}{U}", second: "{4}{U}", want: true},
		{name: "a rock that has to pay does not untap", bf: []protocol.CardView{island, rock}, n: 3, first: "{2}{U}", second: "{2}"},
		{name: "a rock nothing keeps is taken to have paid", bf: []protocol.CardView{island, island, island, rock}, n: 3, first: "{2}{U}", second: "{4}{U}", rocksFirst: true},
		{name: "floating mana does not untap", bf: []protocol.CardView{island}, pool: []string{"C", "C"}, n: 3, first: "{2}{U}", second: "{1}{U}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			me := uuid.New()
			st := &state{me: me.String(), bf: map[string]*protocol.CardView{}}
			v := planSeatView(me, append([]protocol.CardView(nil), tc.bf...), tc.pool...)
			v.Seats[0].Hand.Cards = []protocol.CardView{{InstanceID: uuid.NewString(), Purpose: &protocol.PurposeView{RefundsLands: tc.n}}}
			st.view, st.seat = &v, &v.Seats[0]
			p := New()
			p.cfg.KeepManaSources = !tc.rocksFirst
			p.cfg.UntapForHand = false // the worst pick; untap_for_hand_internal_test.go has the bot's own
			cands := []*planCandidate{
				{cost: parseManaCost(tc.first, 0), refund: p.landRefundOf(st, purposeSet{refundsLands: tc.n})},
				{cost: parseManaCost(tc.second, 0)},
			}
			if got := planFeasible(st.manaAvailable(p.manaModel(st)), cands, identityOrder(2), 3, nil); got != tc.want {
				t.Errorf("%s then %s payable = %v, want %v", tc.first, tc.second, got, tc.want)
			}
		})
	}
}

// A second refund counts none of the lands the first left in doubt.
func TestTwoLandRefundsInOnePlan(t *testing.T) {
	land := manaU | manaOfLand
	snap := func() *planCandidate {
		return &planCandidate{cost: parseManaCost("{1}{U}", 0), refund: &landRefund{n: 2, landsPay: true}}
	}
	cands := []*planCandidate{snap(), snap(), {cost: parseManaCost("{U}{U}", 0)}}
	if !planFeasible([]manaUnit{land, land}, cands, identityOrder(3), 7, nil) {
		t.Error("two Islands pay for Snap, Snap and {U}{U}")
	}
	cands[2].cost = parseManaCost("{1}{U}{U}", 0)
	if planFeasible([]manaUnit{land, land}, cands, identityOrder(3), 7, nil) {
		t.Error("two Islands never make three mana at once")
	}
}

// A tapped land whose mana only some costs may spend comes back as itself
// when every tapped land does. As one of more than N it may be the one
// untapped, so it is not mana any cost can count on.
func TestARestrictedLandIsNotGenericManaBack(t *testing.T) {
	island := manaU | manaOfLand
	cavern := manaU<<manaRestrictedShift | 1<<manaClassShift | manaOfLand
	c := &planCandidate{refund: &landRefund{n: 2}}
	w := &refundWalk{tapped: []manaUnit{island, cavern}, sure: 2}
	if got := w.untap(nil, c, nil); len(got) != 2 || got[1] != cavern {
		t.Errorf("both lands back = %v, want the restricted one as itself", got)
	}
	w = &refundWalk{tapped: []manaUnit{island, island, cavern}, sure: 3}
	if got := w.untap(nil, c, nil); len(got) != 1 || got[0] != island {
		t.Errorf("two of three back = %v, want one blue only", got)
	}
}

// A sweep the mana pays for holds back a refund that discards, whether the
// lands pay for it or a rock cast before it does. A refund that discards
// nothing (Snap), and a sweep only the refund pays for, hold nothing back.
func TestADiscardingRefundStaysBehindAPaidSweep(t *testing.T) {
	land := manaU | manaOfLand
	rock := &planCandidate{cost: parseManaCost("{1}", 0), adds: []manaSource{{units: []manaUnit{manaC, manaC}}}}
	sweep := func(cost string) *planCandidate {
		return &planCandidate{cost: parseManaCost(cost, 0), sweep: true}
	}
	refund := func(discards bool) *planCandidate {
		return &planCandidate{cost: parseManaCost("{2}{U}", 0), refund: &landRefund{n: 3, landsPay: true}, discards: discards}
	}
	lands := func(n int) []manaUnit {
		var out []manaUnit
		for range n {
			out = append(out, land)
		}
		return out
	}
	for _, tc := range []struct {
		name  string
		base  []manaUnit
		cands []*planCandidate
		want  bool
	}{
		{"a discarding refund cannot lead a paid sweep", lands(4), []*planCandidate{refund(true), sweep("{4}")}, false},
		{"one that discards nothing can", lands(4), []*planCandidate{refund(false), sweep("{4}")}, true},
		{"a sweep a rock pays for counts", lands(4), []*planCandidate{refund(true), rock, sweep("{5}")}, false},
		{"it follows the sweep where that is payable", lands(6), []*planCandidate{refund(true), sweep("{3}"), {cost: parseManaCost("{3}", 0)}}, true},
		{"a sweep only the refund pays for may follow it", lands(4), []*planCandidate{
			{cost: parseManaCost("{1}{U}", 0), refund: &landRefund{n: 3, tapped: lands(1), landsPay: true}, discards: true}, sweep("{5}")}, true},
	} {
		s := setSearch{base: tc.base}
		if _, _, ok := s.refunded(tc.cands, identityOrder(len(tc.cands)), 1<<len(tc.cands)-1, nil); ok != tc.want {
			t.Errorf("%s: payable = %v, want %v", tc.name, ok, tc.want)
		}
	}
}
