package game

import (
	"testing"

	"github.com/google/uuid"
)

// star_trigger_order_test.go: APNAP placement of simultaneous triggers at
// a Star table (ADR 0252, trig127). Star is not a team game, so CR
// 101.4's APNAP order runs over all five seats from the active player in
// turn order, allies and enemies alike, and a player who has left is
// skipped (CR 800.4a) without the seats closing up.

// queueOneTriggerPerSeat queues one trigger for each seat in a scrambled
// order and returns them by seat.
func queueOneTriggerPerSeat(t *testing.T, g *Game) map[int]uuid.UUID {
	t.Helper()
	srcs := make([]uuid.UUID, len(g.Seats))
	for i, p := range g.Seats {
		srcs[i] = pushCreatureToBattlefield(t, g, p)
	}
	queued := make(map[int]uuid.UUID, len(g.Seats))
	g.WithWriteLock(func() {
		for _, seat := range []int{4, 2, 0, 3, 1} {
			id := uuid.New()
			queued[seat] = id
			g.PendingTriggers = append(g.PendingTriggers, &StackItem{
				ID: id, Kind: StackItemTriggered,
				Controller: g.Seats[seat].ID, Owner: g.Seats[seat].ID,
				SourceCardID: srcs[seat], Label: "trigger",
			})
		}
	})
	return queued
}

// placedSeats is the seats whose queued trigger reached the stack, in the
// order the drain placed them (bottom first).
func placedSeats(g *Game, queued map[int]uuid.UUID) []int {
	type at struct {
		seat int
		seq  uint64
	}
	var got []at
	for seat, id := range queued {
		if it := g.StackMeta[id]; it != nil {
			got = append(got, at{seat, it.Seq})
		}
	}
	for i := 1; i < len(got); i++ {
		for j := i; j > 0 && got[j].seq < got[j-1].seq; j-- {
			got[j], got[j-1] = got[j-1], got[j]
		}
	}
	out := make([]int, len(got))
	for i, a := range got {
		out[i] = a.seat
	}
	return out
}

func TestStarTriggersGoOnTheStackInAPNAPOrderAcrossFiveSeats(t *testing.T) {
	cases := []struct {
		name     string
		active   int
		reversed bool
		out      int
		want     []int
	}{
		{name: "from seat 0", active: 0, out: -1, want: []int{0, 1, 2, 3, 4}},
		{name: "from seat 3", active: 3, out: -1, want: []int{3, 4, 0, 1, 2}},
		{name: "reversed from seat 1", active: 1, reversed: true, out: -1, want: []int{1, 0, 4, 3, 2}},
		{name: "seat 4 has left", active: 2, out: 4, want: []int{2, 3, 0, 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newStarGame(t)
			if !g.StarInPlay() {
				t.Fatal("not a Star game under way")
			}
			g.WithWriteLock(func() {
				g.Turn.ActiveSeat = tc.active
				g.TurnOrderReversed = tc.reversed
				if tc.out >= 0 {
					g.Seats[tc.out].Eliminated = true
				}
			})
			queued := queueOneTriggerPerSeat(t, g)
			var drained bool
			g.WithWriteLock(func() { drained = g.drainPendingTriggersAPNAPLocked() })
			if !drained {
				t.Fatal("drain held")
			}
			got := placedSeats(g, queued)
			if len(got) != len(tc.want) {
				t.Fatalf("placed seats %v, want %v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("placed seats %v, want %v (APNAP from the active player, CR 101.4)", got, tc.want)
				}
			}
		})
	}
}

// starLossItem is a trigger of mine whose one step makes its target
// player lose n life, and its access.
func starLossItem(t *testing.T, g *Game, src uuid.UUID, me, target *Player, n int) (*StackItem, triggerAccess) {
	t.Helper()
	item := &StackItem{
		Kind: StackItemTriggered, ID: uuid.New(), Controller: me.ID, SourceCardID: src,
		Label: "Test — target player loses life", Targets: []TargetRef{{Kind: TargetPlayer, ID: target.ID}},
	}
	a := newTriggerAccess(me.ID)
	a.source = src
	var ok bool
	g.WithWriteLock(func() {
		ok = g.addFootprintStepLocked(&a, item, FootprintStep{Kind: FootprintTargetPlayerLosesLife, N: n}, nil)
	})
	if !ok {
		t.Fatal("the check refused the loss step")
	}
	return item, a
}

// Seat s's enemies are s+2 and s+3. Seat 0 is the controller, with seat 2
// already out: seat 3's departure gives seat 0 the win, and seat 1's gives
// seat 4 (enemies 1 and 2) the win. Two losses, one at each, decide the
// winner by their order, so the batch asks.
func TestStarTwoLethalLossesAtDifferentPlayersAskWhenOneEndsTheGame(t *testing.T) {
	cases := []struct {
		name    string
		out     []int
		want    bool
		players [2]int
	}{
		{name: "seat 2 out: either departure ends the game", out: []int{2}, players: [2]int{3, 1}, want: true},
		{name: "nobody out: neither departure ends the game", players: [2]int{3, 1}, want: false},
		// Seat 4 out: seat 1's departure reaches seat 3 (enemies 0
		// and 1), whose seat 0 is in; seat 2's reaches seat 0 (enemies
		// 2 and 3), whose seat 3 is in. Neither ends the game.
		{name: "seat 4 out, losses at 1 and 2: neither ends it", out: []int{4}, players: [2]int{1, 2}, want: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := newStarGame(t)
			src := pushCreatureToBattlefield(t, g, g.Seats[0])
			g.WithWriteLock(func() {
				for _, s := range tc.out {
					g.Seats[s].Eliminated = true
				}
				g.Seats[tc.players[0]].Life = 2
				g.Seats[tc.players[1]].Life = 2
			})
			x, a := starLossItem(t, g, src, g.Seats[0], g.Seats[tc.players[0]], 3)
			y, b := starLossItem(t, g, src, g.Seats[0], g.Seats[tc.players[1]], 3)
			var w triggerOrderWhy
			var shows bool
			g.WithWriteLock(func() { w, shows = g.starDepartureOrderLocked([]*StackItem{x, y}, []triggerAccess{a, b}) })
			if shows != tc.want {
				t.Fatalf("asks = %v (%+v), want %v", shows, w, tc.want)
			}
			if shows && w.reason != TriggerOrderReasonElimination {
				t.Errorf("reason %q, want %q", w.reason, TriggerOrderReasonElimination)
			}
		})
	}
}

// Losses that can't take anyone out, and copies of one trigger lowering
// the same players' life, give one game in either order.
func TestStarDepartureOrderPassesOverWhatCantShow(t *testing.T) {
	g := newStarGame(t)
	src := pushCreatureToBattlefield(t, g, g.Seats[0])
	g.WithWriteLock(func() {
		g.Seats[2].Eliminated = true
		g.Seats[3].Life = 10
		g.Seats[1].Life = 10
	})
	x, a := starLossItem(t, g, src, g.Seats[0], g.Seats[3], 3)
	y, b := starLossItem(t, g, src, g.Seats[0], g.Seats[1], 3)
	var shows bool
	g.WithWriteLock(func() { _, shows = g.starDepartureOrderLocked([]*StackItem{x, y}, []triggerAccess{a, b}) })
	if shows {
		t.Error("two losses nobody dies to asked")
	}
}

// Off a Star table two lethal losses at different players commute: both
// leave, and the batch's end is the same in either order.
func TestFourSeatLethalLossesAtDifferentPlayersStayIndependent(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	src := pushCreatureToBattlefield(t, g, g.Seats[0])
	g.WithWriteLock(func() {
		g.Seats[1].Life = 2
		g.Seats[2].Life = 2
	})
	x, a := starLossItem(t, g, src, g.Seats[0], g.Seats[1], 3)
	y, b := starLossItem(t, g, src, g.Seats[0], g.Seats[2], 3)
	var shows bool
	g.WithWriteLock(func() { _, shows = g.starDepartureOrderLocked([]*StackItem{x, y}, []triggerAccess{a, b}) })
	if shows {
		t.Error("a four-seat table asked")
	}
}
