package heuristic_test

import (
	"sort"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cleanup_kept_hand_test.go is Config.CleanupPricesKeptHand (#8314):
// data97, seed 9797601 turn 10. After Upheaval, at four mana sources
// with eight lands in a hand of 24, the cleanup discard of seventeen
// threw away every land.

// upheavalWindow is the bot at four sources (three Islands and a Sol
// Ring-like rock) holding eight lands and sixteen spells of two to
// eight mana, in its cleanup step with seven its maximum.
func upheavalWindow() (protocol.GameView, []protocol.CardView) {
	var hand []protocol.CardView
	for i := 0; i < 8; i++ {
		name, color := "Island", "{U}"
		if i%2 == 1 {
			name, color = "Swamp", "{B}"
		}
		hand = append(hand, manaLand(cardID(1+i), 0, name, "Basic Land — "+name, color))
	}
	// Griselbrand, Ink-Eyes, Baleful Strix, Solemn Simulacrum, Throat
	// Slitter, Frantic Search and Yuriko were kept; the rest are the deck's
	// other four- to eight-drops.
	costs := []string{"{4}{B}{B}{B}{B}", "{3}{B}{B}", "{U}{B}", "{4}", "{4}{B}", "{2}{U}", "{1}{U}{B}", "{4}{U}{B}",
		"{5}{U}", "{6}{B}", "{4}{B}{B}", "{3}{U}{U}", "{5}{U}{U}", "{5}{B}", "{4}{U}{U}", "{6}{U}"}
	for i, cost := range costs {
		c := creature(cardID(20+i), 0, "Spell", 4, 4)
		c.ManaCost = cost
		hand = append(hand, c)
	}
	var bf []protocol.CardView
	for i := 0; i < 2; i++ {
		bf = append(bf, manaLand(cardID(60+i), 0, "Island", "Basic Land — Island", "{U}"))
	}
	bf = append(bf, manaLand(cardID(62), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	bf = append(bf, manaLand(cardID(63), 0, "Command Tower", "Land", "{U}"))
	bf = append(bf, creature(cardID(70), 1, "Ogre", 3, 3))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1)},
		withBattlefield(bf...), withTurn(10, 0, "cleanup"))
	return v, hand
}

// landsDiscarded is how many lands the cheapest `owed` cards of the hand
// hold, by the policy's DiscardPrice.
func landsDiscarded(t *testing.T, p *heuristic.Policy, v protocol.GameView, hand []protocol.CardView, owed int) int {
	t.Helper()
	order := p.DiscardPrice(input(0, v))
	if order == nil {
		t.Fatal("DiscardPrice is nil")
	}
	idx := make([]int, len(hand))
	price := make([]float64, len(hand))
	for i := range hand {
		idx[i] = i
		price[i] = order(legal.TargetCandidate{ID: uuid.MustParse(hand[i].InstanceID)})
	}
	sort.SliceStable(idx, func(a, b int) bool { return price[idx[a]] < price[idx[b]] })
	n := 0
	for _, i := range idx[:owed] {
		if isLandCard(hand[i]) {
			n++
		}
	}
	return n
}

func isLandCard(c protocol.CardView) bool {
	return len(c.TypeLine) >= 10 && c.TypeLine[:10] == "Basic Land"
}

func keptHandOff() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CleanupPricesKeptHand = false
	return heuristic.NewWithConfig(c)
}

func TestTheCleanupDiscardKeepsLandsTowardTheCap(t *testing.T) {
	v, hand := upheavalWindow()
	owed := len(hand) - 7
	if got := landsDiscarded(t, keptHandOff(), v, hand, owed); got != 8 {
		t.Fatalf("switch off: %d of 8 lands in the cheapest %d, want all 8: the test shows nothing", got, owed)
	}
	// Four sources and RampWantCap seven: the kept hand holds lands toward
	// the cap. Two of them, by the scale a castable spell is kept at
	// beside a land's DiscardLandFloor.
	if got := landsDiscarded(t, heuristic.New(), v, hand, owed); got > 6 {
		t.Errorf("switch on: %d of 8 lands discarded at four sources, want at most 6 (2 kept toward the cap)", got)
	}
}

// The subset that keeps lands outscores the one that throws them all
// away, so the choice agrees with the order.
func TestTheCleanupSubsetPricesTheKeptHand(t *testing.T) {
	v, hand := upheavalWindow()
	var allLands, keepThree []string
	for i := range hand {
		allLands = append(allLands, hand[i].InstanceID)
	}
	// All eight lands and nine spells, keeping seven spells.
	allLands = allLands[:17]
	// Five lands and twelve spells, keeping three lands and four spells
	// (the two- and three-drops among them).
	keepThree = append(keepThree, cardID(1), cardID(2), cardID(3), cardID(4), cardID(5))
	for i := 0; i < 16 && len(keepThree) < 17; i++ {
		switch i {
		case 2, 5, 10, 14:
			continue
		}
		keepThree = append(keepThree, cardID(20+i))
	}
	for _, tc := range []struct {
		name string
		p    *heuristic.Policy
		want string
	}{{"on", heuristic.New(), "keep three lands"}, {"off", keptHandOff(), "discard every land"}} {
		in := input(0, v,
			discardMove(t, 0, "discard every land", allLands...),
			discardMove(t, 0, "keep three lands", keepThree...),
		)
		if got := chose(t, in, decide(t, tc.p, in)); got != tc.want {
			t.Errorf("switch %s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestBaselineLeavesCleanupPricesKeptHandOff(t *testing.T) {
	if heuristic.BaselineConfig().CleanupPricesKeptHand {
		t.Error("BaselineConfig prices the cleanup against the kept hand; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().CleanupPricesKeptHand {
		t.Error("DefaultConfig prices the cleanup against the kept hand (#8314)")
	}
}
