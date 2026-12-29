package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_duel_boost_internal_test.go is Config.TeamDuelBoost (#9871): at
// Two-Headed Giant the opposing team is one opponent, so its two players
// draw the same LeaderBoost instead of being graded against each other.

// duelBoostTable is a 2HG view (the bot at seat 0 with its teammate at
// seat 1, the opposing team at seats 2 and 3, one life of 30 each team)
// with one creature for each opponent, and a threat model that scores the
// opponents as given. teams false strips the teams: a free-for-all table
// of the same seats.
func duelBoostTable(t *testing.T, cfg Config, teams bool, scores [2]float64, bodies [2][2]int) (*state, [2]string, [2]string) {
	t.Helper()
	ids := make([]string, 4)
	for i := range ids {
		ids[i] = uuid.MustParse("00000000-0000-0000-0000-00000000000" + string(rune('1'+i))).String()
	}
	v := protocol.GameView{State: "active"}
	for i, id := range ids {
		pv := protocol.PlayerView{ID: id, Seat: i, Life: 30}
		if teams {
			pv.Team = 1 + i/2
		}
		v.Seats = append(v.Seats, pv)
	}
	v.Turn = protocol.TurnView{ActiveSeat: 0, Step: "precombat_main"}
	if teams {
		v.Turn.ActiveTeam = 1
	}
	cards := [2]string{"c1", "c2"}
	for i, c := range cards {
		v.Battlefield.Cards = append(v.Battlefield.Cards, protocol.CardView{
			InstanceID: c, Name: "Body " + c, TypeLine: "Creature — Beast",
			Owner: ids[i+2], Controller: ids[i+2], Power: bodies[i][0], Toughness: bodies[i][1],
		})
	}
	st := NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: uuid.MustParse(ids[0])})
	tt := &TableThreat{Me: ids[0], Seats: map[string]*SeatThreat{ids[0]: {ID: ids[0], Seat: 0, Score: 20}}}
	for i, sc := range scores {
		s := &SeatThreat{ID: ids[i+2], Seat: i + 2, Score: sc}
		tt.Seats[s.ID] = s
		tt.Ranked = append(tt.Ranked, s)
	}
	if !teams {
		s := &SeatThreat{ID: ids[1], Seat: 1, Score: 10}
		tt.Seats[s.ID] = s
		tt.Ranked = append(tt.Ranked, s)
	}
	st.threat = tt
	st.leader = ids[2]
	return st, cards, [2]string{ids[2], ids[3]}
}

func duelBoostOff() Config {
	c := DefaultConfig()
	c.TeamDuelBoost = false
	return c
}

// TestLeaderGradeDuelAndCap's table at 2HG: the opposing teammates at 103
// and 28. Graded against each other, the "runaway" teammate's 4/4 drew
// the removal over the other's 6/6, though both swing at the one life the
// bot shares (CR 810.9). With the switch on both get the duel's
// LeaderBoost, and the bigger body goes.
func TestTeamDuelBoostTakesTheBiggerBodyOfEitherOpponent(t *testing.T) {
	scores, bodies := [2]float64{103, 28}, [2][2]int{{4, 4}, {6, 6}}
	off := duelBoostOff()
	st, cards, _ := duelBoostTable(t, off, true, scores, bodies)
	if !st.teamOpponents() {
		t.Fatal("the view is not a 2HG table seen by a team player")
	}
	if a, b := st.cardTargetValue(off, cards[0]), st.cardTargetValue(off, cards[1]); a <= b {
		t.Fatalf("switch off: the leading teammate's 4/4 %.2f not above the other's 6/6 %.2f; the test shows nothing", a, b)
	}
	on := DefaultConfig()
	st, cards, _ = duelBoostTable(t, on, true, scores, bodies)
	for i, c := range cards {
		if b := st.removalBoost(on, st.bf[c]); b != on.LeaderBoost {
			t.Errorf("removal boost at opponent %d = %.3f, want LeaderBoost %.2f", i, b, on.LeaderBoost)
		}
	}
	if a, b := st.cardTargetValue(on, cards[0]), st.cardTargetValue(on, cards[1]); a >= b {
		t.Errorf("switch on: the leading teammate's 4/4 %.2f still above the other's 6/6 %.2f", a, b)
	}
}

// leaderBoost (a counterspell's body, damage at a player, a curse) is the
// same at either opponent of the team, and nothing at the bot's teammate
// or the bot.
func TestTeamDuelBoostEvensThePlayerPayoffs(t *testing.T) {
	on := DefaultConfig()
	st, _, opps := duelBoostTable(t, on, true, [2]float64{103, 28}, [2][2]int{{2, 2}, {2, 2}})
	for _, o := range opps {
		if b := st.leaderBoost(on, o); b != on.LeaderBoost {
			t.Errorf("leaderBoost at opponent %s = %.3f, want %.2f", o, b, on.LeaderBoost)
		}
	}
	for id := range st.mates {
		if b := st.leaderBoost(on, id); b != 1 {
			t.Errorf("leaderBoost at the teammate = %.3f, want 1", b)
		}
	}
	if b := st.leaderBoost(on, st.me); b != 1 {
		t.Errorf("leaderBoost at the bot = %.3f, want 1", b)
	}
	off := duelBoostOff()
	st, _, opps = duelBoostTable(t, off, true, [2]float64{103, 28}, [2][2]int{{2, 2}, {2, 2}})
	if a, b := st.leaderBoost(off, opps[0]), st.leaderBoost(off, opps[1]); a == b {
		t.Errorf("switch off: leaderBoost %.2f at both opponents; the test shows nothing", a)
	}
}

// A free-for-all table of the same seats is unchanged: the runaway leader
// keeps its graded boost and the trailing seat 1.
func TestTeamDuelBoostLeavesFreeForAll(t *testing.T) {
	on := DefaultConfig()
	st, cards, opps := duelBoostTable(t, on, false, [2]float64{103, 28}, [2][2]int{{4, 4}, {6, 6}})
	if st.teamOpponents() {
		t.Fatal("free-for-all view read as a team table")
	}
	if b := st.removalBoost(on, st.bf[cards[0]]); b <= on.LeaderBoost {
		t.Errorf("free-for-all runaway leader's boost = %.3f, want above %.2f", b, on.LeaderBoost)
	}
	if b := st.removalBoost(on, st.bf[cards[1]]); b != 1 {
		t.Errorf("free-for-all trailing seat's boost = %.3f, want 1", b)
	}
	if b := st.leaderBoost(on, opps[1]); b != 1 {
		t.Errorf("free-for-all leaderBoost at a non-leader = %.3f, want 1", b)
	}
}
