package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// fetch_own_land_test.go — #8239: a fetch land that makes no mana itself
// is worth the land it puts down, and its point of life is charged at the
// bot's life now. bot124, seed 12400003, rounds 11–13: Marsh Flats at 8
// life beside an 18-power board was −3.42 in every window and was never
// cracked. 13 life is out of the 10/10's reach after the point; 8 is in
// it with or without the point.

// ownFetchRank prices seat 0 cracking `fetch` at `life`, on the end step
// before its turn (seat 3 active), with five Mountains and a 10/10 of
// seat 1's on the table.
func ownFetchRank(t *testing.T, cfg heuristic.Config, fetch protocol.CardView, life int) float64 {
	t.Helper()
	bf := []protocol.CardView{fetch, creature(cardID(30), 1, "Big Attacker", 10, 10)}
	for i := range 5 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(11, 3, "end"))
	m := fetchMove(t, fetch.InstanceID)
	m.Cost = &legal.MoveCost{Life: 1}
	in := input(0, v, passMove(0), m)
	for _, c := range heuristic.NewWithConfig(cfg).Rank(context.Background(), in) {
		if c.Index == 1 {
			return c.Value
		}
	}
	t.Fatal("the fetch was not ranked")
	return 0
}

func TestFetchUnderPressureIsWorthItsLand(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.FetchCountsItsLand = false
	threshold := on.PassThreshold
	for _, life := range []int{13, 8} {
		fetch := fetchLand(cardID(1), 1)
		if v := ownFetchRank(t, off, fetch, life); v > threshold {
			t.Errorf("back-out at %d life: %.2f; want it to reproduce the fetch under the pass threshold", life, v)
		}
		if v := ownFetchRank(t, on, fetch, life); v <= threshold {
			t.Errorf("at %d life: %.2f; want the fetch above the pass threshold %.2f", life, v, threshold)
		}
	}
	// At 11 the point is what puts the bot in the 10/10's reach, and
	// #7117's price for that stays.
	if v := ownFetchRank(t, on, fetchLand(cardID(1), 1), 11); v > threshold {
		t.Errorf("at 11 life facing 10 power: %.2f; want the fetch to wait", v)
	}
	// Near death the point of life still wins.
	if v := ownFetchRank(t, on, fetchLand(cardID(1), 1), 4); v > threshold {
		t.Errorf("at 4 life: %.2f; want the fetch to wait", v)
	}
}

// A fetch that taps for mana itself (Myriad Landscape's {T}: Add {C})
// trades one mana source for another and is priced as before.
func TestFetchWithItsOwnManaGetsNothing(t *testing.T) {
	on := heuristic.DefaultConfig()
	off := on
	off.FetchCountsItsLand = false
	fetch := fetchLand(cardID(1), 1)
	fetch.ManaAbilities = []protocol.ManaAbilityView{{Index: 1, TapCost: true, Produced: "{C}"}}
	if a, b := ownFetchRank(t, on, fetch, 30), ownFetchRank(t, off, fetch, 30); a != b {
		t.Errorf("a fetch with a mana ability: %.2f on, %.2f off; want the same", a, b)
	}
}
