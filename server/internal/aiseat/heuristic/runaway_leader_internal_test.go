package heuristic

import (
	"sort"
	"testing"
)

// runaway_leader_internal_test.go is Config.RunawayLeaderFocus (#9057):
// with one opponent's Score 15 or more ahead of every other seat's, the
// bot's included, damage at the other opponents is worth half; the leader's
// price, and every price at a table with no runaway leader, is unchanged.
func TestRunawayLeaderHalvesTheTrailingSeats(t *testing.T) {
	scale := func(on bool, mine float64, opps ...float64) []float64 {
		tt := &TableThreat{Me: "me", Seats: map[string]*SeatThreat{"me": {ID: "me", Seat: 0, Score: mine}}}
		for i, sc := range opps {
			s := &SeatThreat{ID: string(rune('a' + i)), Seat: i + 1, Score: sc}
			tt.Seats[s.ID] = s
			tt.Ranked = append(tt.Ranked, s)
		}
		// Ranked is highest Score first, as assess builds it.
		sort.SliceStable(tt.Ranked, func(i, j int) bool { return tt.Ranked[i].Score > tt.Ranked[j].Score })
		st := &state{me: "me", threat: tt, runawayFocus: on}
		out := make([]float64, len(opps))
		for i := range opps {
			out[i] = st.threatDamageScale(string(rune('a' + i)))
		}
		return out
	}
	cases := []struct {
		name string
		on   bool
		mine float64
		opps []float64
		want []float64
	}{
		{"runaway, off", false, 4, []float64{4, 4, 20}, []float64{0.4286, 0.4286, 2}},
		{"runaway, on", true, 4, []float64{4, 4, 20}, []float64{0.2143, 0.2143, 2}},
		{"the bot is close behind", true, 6, []float64{4, 4, 20}, []float64{0.4286, 0.4286, 2}},
		{"no runaway", true, 4, []float64{6, 4, 18}, []float64{0.6429, 0.4286, 1.9286}},
		{"the bot leads", true, 40, []float64{4, 4, 5}, []float64{0.9231, 0.9231, 1.1538}},
		{"one opponent", true, 1, []float64{20}, []float64{1}},
	}
	for _, c := range cases {
		got := scale(c.on, c.mine, c.opps...)
		for i := range got {
			if d := got[i] - c.want[i]; d > 1e-4 || d < -1e-4 {
				t.Errorf("%s: seat %d scale %.4f, want %.4f", c.name, i, got[i], c.want[i])
			}
		}
	}
}

func TestRunawayLeaderFocusIsOffByDefault(t *testing.T) {
	if DefaultConfig().RunawayLeaderFocus || BaselineConfig().RunawayLeaderFocus {
		t.Error("RunawayLeaderFocus: want off in both configs until the owner decides #9057")
	}
}
