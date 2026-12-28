package gamestats

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Who drew a game everybody is out of (#9373), from what each kind of
// record can tell.
func TestWhoDrewAGameNobodySurvived(t *testing.T) {
	out := func(seat, turn int, batch uint64, cause string) exit {
		return exit{seat: seat, turn: turn, batch: batch, cause: cause}
	}
	const life, concede = "life", "concede"
	cases := []struct {
		name  string
		teams []int
		exits []exit
		left  map[int]int // seat → frame
		// lost is seats the log has no line for, out before the others.
		lost []int
		want []int
	}{
		{"the last batch", nil, []exit{out(2, 3, 5, life), out(0, 9, 8, life), out(1, 9, 8, life)}, nil, nil, []int{0, 1}},
		{"the same turn is not enough", nil, []exit{out(2, 9, 7, life), out(0, 9, 8, life), out(1, 9, 8, life)}, nil, nil, []int{0, 1}},
		{"one batch, an earlier commit", nil, []exit{out(2, 9, 8, life), out(0, 9, 8, life), out(1, 9, 8, life)}, map[int]int{2: 4, 0: 6, 1: 6}, nil, []int{0, 1}},
		{"a concession just before", nil, []exit{out(2, 9, 8, concede), out(0, 9, 8, life), out(1, 9, 8, life)}, map[int]int{2: 6, 0: 6, 1: 6}, nil, []int{0, 1}},
		{"an effect's loser and the check after it", nil, []exit{out(2, 3, 5, life), out(0, 9, 8, "effect"), out(1, 9, 9, life)}, nil, nil, []int{0, 1}},
		{"an old log: the frames", nil, []exit{out(2, 9, 0, life), out(0, 9, 0, life), out(1, 9, 0, life)}, map[int]int{2: 4, 0: 6, 1: 6}, nil, []int{0, 1}},
		{"an old log and no frames: the turn", nil, []exit{out(3, 8, 0, life), out(2, 9, 0, life), out(0, 9, 0, life), out(1, 9, 0, life)}, nil, nil, []int{0, 1, 2}},
		{"a lost line, by the frames", nil, []exit{out(0, 9, 8, life), out(1, 9, 8, life)}, map[int]int{2: 6, 3: 2, 0: 6, 1: 6}, []int{3, 2}, []int{0, 1, 2}},
		{"a lost line that nothing places", nil, []exit{out(0, 9, 8, life), out(1, 9, 8, life)}, nil, []int{2}, []int{0, 1, 2}},
		{"two teams", []int{1, 1, 2, 2}, []exit{out(0, 9, 8, "effect"), out(1, 9, 8, "effect"), out(2, 9, 9, life), out(3, 9, 9, life)}, nil, nil, []int{0, 1, 2, 3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			eliminated := append([]int(nil), tc.lost...)
			for _, e := range tc.exits {
				eliminated = append(eliminated, e.seat)
			}
			players := make([]protocol.PlayerView, len(eliminated))
			for i := range players {
				players[i].Seat = i
				if tc.teams != nil {
					players[i].Team = tc.teams[i]
				}
			}
			got := drewSeats(players, eliminated, tc.exits, &departures{left: tc.left})
			if len(got) != len(tc.want) {
				t.Fatalf("drew %v, want %v", got, tc.want)
			}
			for _, s := range tc.want {
				if !got[s] {
					t.Errorf("drew %v, want %v", got, tc.want)
				}
			}
		})
	}
}

// Someone still standing drew; of those who are out, only a player the
// game was a draw for as they left.
func TestADrawWithPlayersStandingIsTheirs(t *testing.T) {
	players := []protocol.PlayerView{{Seat: 0}, {Seat: 1}, {Seat: 2}, {Seat: 3}}
	exits := []exit{{seat: 1, turn: 4, batch: 3, cause: "life"}, {seat: 2, turn: 5, batch: 4, cause: "draw"}}
	got := drewSeats(players, []int{1, 2}, exits, &departures{})
	if len(got) != 1 || !got[2] {
		t.Errorf("drew %v, want seat 2 alone", got)
	}
}

// A live record kept over a replay with a hole still takes the draw.
func TestRecomputedCorrectsAKeptLiveRecord(t *testing.T) {
	old := Game{Version: 3, Source: SourceLive, LogComplete: true, Seats: []Seat{
		{Seat: 0, Result: ResultLoss, Place: ptr(1), SpellsCast: 9},
		{Seat: 1, Result: ResultLoss, Place: ptr(2)},
		{Seat: 2, Result: ResultLoss, Place: ptr(3)},
	}}
	rec := Game{Version: Version, Source: SourceReplay, Seats: []Seat{
		{Seat: 0, Result: ResultDraw, Place: ptr(1)},
		{Seat: 1, Result: ResultDraw, Place: ptr(1)},
		{Seat: 2, Result: ResultLoss, Place: ptr(3)},
	}}
	got := Recomputed(old, rec)
	if got.Seats[0].SpellsCast != 9 {
		t.Error("the live counts were not kept")
	}
	for i, want := range []Result{ResultDraw, ResultDraw, ResultLoss} {
		if got.Seats[i].Result != want {
			t.Errorf("seat %d: %s, want %s", i, got.Seats[i].Result, want)
		}
	}
	if *got.Seats[1].Place != 1 || *got.Seats[2].Place != 3 {
		t.Errorf("places %d and %d, want 1 and 3", *got.Seats[1].Place, *got.Seats[2].Place)
	}
}
