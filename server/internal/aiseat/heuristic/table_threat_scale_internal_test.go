package heuristic

import "testing"

// TestThreatDamageScaleClamp: threatDamageScale is the opponents' count
// times a seat's share of their Score, clamped to [0.25, 2.0] (#8030).
// Scores 1, 2, 9 of 12 give 0.25, 0.5 and 2.25; the leader is clamped to
// 2, and a seat with a twentieth of the Score to 0.25, not the old 0.5.
func TestThreatDamageScaleClamp(t *testing.T) {
	scale := func(scores ...float64) []float64 {
		tt := &TableThreat{Seats: map[string]*SeatThreat{}}
		for i, sc := range scores {
			s := &SeatThreat{ID: string(rune('a' + i)), Seat: i, Score: sc}
			tt.Seats[s.ID] = s
			tt.Ranked = append(tt.Ranked, s)
		}
		st := &state{threat: tt}
		out := make([]float64, len(scores))
		for i := range scores {
			out[i] = st.threatDamageScale(string(rune('a' + i)))
		}
		return out
	}
	cases := []struct {
		name   string
		scores []float64
		want   []float64
	}{
		{"level", []float64{5, 5, 5}, []float64{1, 1, 1}},
		{"runaway leader", []float64{1, 2, 9}, []float64{0.25, 0.5, 2}},
		{"far behind", []float64{1, 9.5, 9.5}, []float64{0.25, 1.425, 1.425}},
		{"leader at two thirds", []float64{2, 2, 8}, []float64{0.5, 0.5, 2}},
		{"one opponent", []float64{7}, []float64{1}},
		{"nothing scored", []float64{0, 0, 0}, []float64{1, 1, 1}},
	}
	for _, c := range cases {
		got := scale(c.scores...)
		for i := range got {
			if d := got[i] - c.want[i]; d > 1e-9 || d < -1e-9 {
				t.Errorf("%s: seat %d scale %.4f, want %.4f", c.name, i, got[i], c.want[i])
			}
		}
	}
}
