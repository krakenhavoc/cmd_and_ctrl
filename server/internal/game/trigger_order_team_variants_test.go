package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// trigger_order_team_variants_test.go (#8924, #8925): who puts triggers on
// the stack first at the team tables. Only shared team turns (Two-Headed
// Giant) group a team's players (CR 805.7); an Emperor table has teams but
// every player takes their own turn (CR 809.4), so its drain and its
// announcements are the plain APNAP walk (CR 101.4, 603.3b).

// walkFromActive is every seat in turn order from the active seat.
func walkFromActive(g *Game) []int {
	out := make([]int, len(g.Seats))
	for i := range out {
		out[i] = g.SeatInTurnOrderForEffect(g.Turn.ActiveSeat, i)
	}
	return out
}

// At an Emperor table the drain walks the seats in turn order from the
// active player, whichever way the order runs: a teammate the walk meets
// last is placed last, not moved up beside the active player.
func TestEmperorDrainSeatsAreTheTurnOrderWalk(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		g := newEmperorGame(t)
		var got, want []int
		g.WithWriteLock(func() {
			if reverse {
				g.ReverseTurnOrderForEffect()
			}
			got = g.triggerDrainSeatsLocked()
			want = walkFromActive(g)
		})
		if !slices.Equal(got, want) {
			t.Errorf("reversed=%v: drain seats %v, want the turn-order walk %v", reverse, got, want)
		}
	}
}

// With one trigger each, an Emperor table places them one seat at a time
// in turn order, each seat its own batch.
func TestEmperorDrainPlacesEachSeatInTurnOrder(t *testing.T) {
	g := newEmperorGame(t)
	placed := drainOneTriggerPerSeat(t, g, false)
	var walk []int
	g.WithWriteLock(func() { walk = walkFromActive(g) })
	wantPlacement(t, placed, walk)
}

// announcementFor is a queued target prompt for a triggered ability seat
// controls.
func announcementFor(p *Player) *PendingChoice {
	return &PendingChoice{
		ID: uuid.New(), Chooser: p.ID,
		triggerResume: &triggerResumeFrame{source: Card{InstanceID: uuid.New(), Controller: p.ID}},
	}
}

// The announcers' order is the order the drain places the batches in. At a
// Two-Headed Giant table with the turn order reversed that keeps the active
// team together (CR 805.7): the teammate announces before the other team,
// as their triggers go on the stack before the other team's.
func TestTriggerAnnouncersFollowTheDrainOrder(t *testing.T) {
	for _, tc := range []struct {
		name string
		make func(*testing.T) *Game
	}{
		{"two-headed giant", newTwoHeadedGiantGame},
		{"emperor", newEmperorGame},
		{"free-for-all", newFourPlayerActiveGame},
	} {
		for _, reverse := range []bool{false, true} {
			g := tc.make(t)
			var got, want []uuid.UUID
			g.WithWriteLock(func() {
				if reverse {
					g.ReverseTurnOrderForEffect()
				}
				for _, p := range g.Seats {
					g.PendingChoices = append(g.PendingChoices, announcementFor(p))
				}
				for _, s := range g.triggerDrainSeatsLocked() {
					want = append(want, g.Seats[s].ID)
				}
				got = g.TriggerAnnouncers()
			})
			if !slices.Equal(got, want) {
				t.Errorf("%s, reversed=%v: announcers %v, want the drain order %v", tc.name, reverse, got, want)
			}
		}
	}
}
