package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// leader_grade_internal_test.go is #7213's Config.GradeLeaderBoost: the
// removal boost for the table threat model's leader grows with its lead
// over the second opponent instead of being all or nothing.

// gradeTable is a view with the bot at seat 0 and one creature for each
// opponent, and a threat model with the opponents' Scores set as given.
func gradeTable(t *testing.T, cfg Config, scores []float64, bodies [][2]int) (*state, []string) {
	t.Helper()
	ids := make([]string, len(scores)+1)
	for i := range ids {
		ids[i] = uuid.MustParse("00000000-0000-0000-0000-00000000000" + string(rune('0'+i))).String()
	}
	v := protocol.GameView{}
	for i, id := range ids {
		v.Seats = append(v.Seats, protocol.PlayerView{ID: id, Seat: i, Life: 40})
	}
	cards := make([]string, len(scores))
	for i := range scores {
		c := "c" + string(rune('1'+i))
		cards[i] = c
		v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
			InstanceID: c, Name: "Body " + c, TypeLine: "Creature — Beast",
			Owner: ids[i+1], Controller: ids[i+1], Power: bodies[i][0], Toughness: bodies[i][1],
		})
	}
	st := NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: uuid.MustParse(ids[0])})
	tt := &TableThreat{Me: ids[0], Seats: map[string]*SeatThreat{ids[0]: {ID: ids[0], Seat: 0, Score: 20}}}
	for i, sc := range scores {
		s := &SeatThreat{ID: ids[i+1], Seat: i + 1, Score: sc}
		tt.Seats[s.ID] = s
		tt.Ranked = append(tt.Ranked, s)
	}
	st.threat = tt
	return st, cards
}

func gradeOff() Config {
	c := DefaultConfig()
	c.GradeLeaderBoost = false
	return c
}

// tieOn is DefaultConfig with GradeLeaderBoost's near-tie half on. It
// ships on since Kaervek's damage is read (Config.PriceCastMVDamage),
// which kept judged-7ddfb4db-1436-s1; tieOn pins the ratio the tests use.
func tieOn() Config {
	c := DefaultConfig()
	c.LeaderTieRatio = 1.1
	return c
}

// fbec3218-635 (190202, C, T4): three opponents at 24.5, 23.8 and 23.0.
// With the near-tie half on, the leader's 3% lead is worth about no
// boost. With the near-tie half off, a lead short of LeaderRunawayRatio
// keeps LeaderBoost.
func TestNearTiedLeaderGetsAboutNoBoost(t *testing.T) {
	scores, bodies := []float64{24.5, 23.8, 23.0}, [][2]int{{2, 2}, {2, 2}, {2, 2}}
	tie := tieOn()
	st, cards := gradeTable(t, tie, scores, bodies)
	if b := st.removalBoost(tie, st.bf[cards[0]]); b < 1 || b > 1.15 {
		t.Errorf("near-tie half: boost for a 3%% leader = %.3f, want about 1", b)
	}
	if b := st.removalBoost(tie, st.bf[cards[1]]); b != 1 {
		t.Errorf("boost for the second seat = %.3f, want 1", b)
	}
	notie := DefaultConfig()
	notie.LeaderTieRatio = 1
	st, cards = gradeTable(t, notie, scores, bodies)
	if b := st.removalBoost(notie, st.bf[cards[0]]); b != notie.LeaderBoost {
		t.Errorf("tie half off: boost for a 3%% leader = %.3f, want LeaderBoost %.2f", b, notie.LeaderBoost)
	}
	if def := DefaultConfig(); def.LeaderTieRatio <= 1 {
		t.Errorf("DefaultConfig's LeaderTieRatio = %.2f, want the near-tie half on", def.LeaderTieRatio)
	}
	off := gradeOff()
	st, cards = gradeTable(t, off, scores, bodies)
	if b := st.removalBoost(off, st.bf[cards[0]]); b != off.LeaderBoost {
		t.Errorf("switch off: boost = %.3f, want LeaderBoost %.2f", b, off.LeaderBoost)
	}
}

// The tie decides the pick with the flat boost: the leader's 2/2 beats
// the second seat's 2/3 only because of the 1.5. With the near-tie half
// on, the bigger body goes.
func TestNearTiedLeaderDoesNotDrawTheRemoval(t *testing.T) {
	bodies := [][2]int{{2, 2}, {2, 3}, {1, 1}}
	scores := []float64{24.5, 23.8, 23.0}
	off := gradeOff()
	st, cards := gradeTable(t, off, scores, bodies)
	if a, b := st.cardTargetValue(off, cards[0]), st.cardTargetValue(off, cards[1]); a <= b {
		t.Fatalf("switch off: leader's 2/2 %.2f not above the 2/3 %.2f; the test shows nothing", a, b)
	}
	tie := tieOn()
	st, cards = gradeTable(t, tie, scores, bodies)
	if a, b := st.cardTargetValue(tie, cards[0]), st.cardTargetValue(tie, cards[1]); a >= b {
		t.Errorf("near-tie half: leader's 2/2 %.2f still above the 2/3 %.2f of a seat 3%% behind", a, b)
	}
}

// 882969c9-2515 (190605, W1, T13): golgari-reanimator at 103 against the
// other opponent's 28. A runaway leader gets more than the flat 1.5, so
// its threat is taken over a somewhat bigger body of the trailing seat.
func TestRunawayLeaderGetsMoreThanTheFlatBoost(t *testing.T) {
	scores := []float64{103, 28}
	bodies := [][2]int{{4, 4}, {6, 6}}
	on := DefaultConfig()
	st, cards := gradeTable(t, on, scores, bodies)
	if b := st.removalBoost(on, st.bf[cards[0]]); b <= on.LeaderBoost || b > on.LeaderBoostMax {
		t.Errorf("graded boost for a 3.7x leader = %.3f, want above %.2f and at most %.2f", b, on.LeaderBoost, on.LeaderBoostMax)
	}
	off := gradeOff()
	st2, cards2 := gradeTable(t, off, scores, bodies)
	if a, b := st2.cardTargetValue(off, cards2[0]), st2.cardTargetValue(off, cards2[1]); a >= b {
		t.Fatalf("switch off: leader's 4/4 %.2f already above the 6/6 %.2f; the test shows nothing", a, b)
	}
	if a, b := st.cardTargetValue(on, cards[0]), st.cardTargetValue(on, cards[1]); a <= b {
		t.Errorf("graded: the runaway leader's 4/4 %.2f is not above the trailing seat's 6/6 %.2f", a, b)
	}
	// judged-6364001c-503-s2's table, 17.0 against 11.5: a 1.48x lead is
	// not a runaway, and keeps LeaderBoost.
	st, cards = gradeTable(t, on, []float64{17.0, 11.5, 9}, [][2]int{{2, 2}, {2, 2}, {2, 2}})
	if b := st.removalBoost(on, st.bf[cards[0]]); b != on.LeaderBoost {
		t.Errorf("boost for a 1.48x leader = %.3f, want LeaderBoost %.2f", b, on.LeaderBoost)
	}
}

// A duel has nobody to grade against: the sole opponent keeps
// LeaderBoost. LeaderBoostMax at LeaderBoost turns the runaway half off.
func TestLeaderGradeDuelAndCap(t *testing.T) {
	on := DefaultConfig()
	st, cards := gradeTable(t, on, []float64{103}, [][2]int{{2, 2}})
	if b := st.removalBoost(on, st.bf[cards[0]]); b != on.LeaderBoost {
		t.Errorf("duel boost = %.3f, want LeaderBoost %.2f", b, on.LeaderBoost)
	}
	capped := DefaultConfig()
	capped.LeaderBoostMax = capped.LeaderBoost
	st, cards = gradeTable(t, capped, []float64{103, 28}, [][2]int{{2, 2}, {2, 2}})
	if b := st.removalBoost(capped, st.bf[cards[0]]); b != capped.LeaderBoost {
		t.Errorf("capped runaway boost = %.3f, want %.2f", b, capped.LeaderBoost)
	}
}
