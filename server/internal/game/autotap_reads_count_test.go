package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_reads_count_test.go — #7330: how much of a read colour the
// spell can use. The held-cards judge never takes a plan that taps fewer
// of the sources a colour reader asks for, and counted every such source,
// so a second Island was tapped for Vantress Paladin's adamant (three
// blue) on a board that had only two.

const (
	testReadsAdamant = "test-7330-adamant-u"
	testReadsOneBlue = "test-7330-one-u"
	testReadsEvery   = "test-7330-every-u"
	testReadsTwo     = "test-7330-r-and-g"
	testReadsDynamo  = "test-7330-thran-dynamo"
	testReadsIsland  = "test-7330-island"
	testReadsDual    = "test-7330-taiga"
)

func readsTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	g, p := fallbackTable(t)
	prevColors, prevCount := CatalogWantsColors, CatalogWantsColorCount
	CatalogWantsColors = func(key string) []string {
		switch key {
		case testReadsAdamant, testReadsOneBlue, testReadsEvery:
			return []string{"U"}
		case testReadsTwo:
			return []string{"R", "G"}
		}
		return nil
	}
	CatalogWantsColorCount = func(key string) int {
		switch key {
		case testReadsAdamant:
			return 3
		case testReadsEvery:
			return WantsEveryColoredMana
		}
		return 0
	}
	t.Cleanup(func() { CatalogWantsColors, CatalogWantsColorCount = prevColors, prevCount })
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testReadsDynamo:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}{C}", Label: "Add {C}{C}{C}"}}
		case testReadsIsland:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testReadsDual:
			return []ManaAbilityShape{{TapCost: true, Produced: "{R|G}", Label: "Add {R} or {G}"}}
		}
		return nil
	})
	return g, p
}

func readsIslands(g *Game, p *Player, n int) []uuid.UUID {
	out := make([]uuid.UUID, n)
	for i := range out {
		out[i] = pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testReadsIsland)
	}
	return out
}

func readsTapped(g *Game, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if tappedForTest(g, id) {
			n++
		}
	}
	return n
}

// Seed 82402 round 5: Vantress Paladin {3}{U} from two Islands and Thran
// Dynamo. Adamant is out of reach, so one Island and the Dynamo pay it.
func TestAutoTapLeavesAnIslandWhenAdamantIsOutOfReach(t *testing.T) {
	g, p := readsTable(t)
	islands := readsIslands(g, p, 2)
	dynamo := pushBattlefieldForTest(g, p.ID, "Thran Dynamo", "Artifact", testReadsDynamo)
	pushTypedCardToHandWithCost(p, "Coveted Jewel", "Artifact", "{6}")
	pushTypedCardToHandWithCost(p, "Whir of Invention", "Instant", "{X}{U}{U}{U}")
	autoCast(t, g, p, "Vantress Paladin", "Creature — Human Knight", "{3}{U}", testReadsAdamant)
	keepCostedTapped(t, g, map[string]uuid.UUID{"Thran Dynamo": dynamo}, nil)
	if n := readsTapped(g, islands); n != 1 {
		t.Errorf("%d Islands tapped, want 1: two blue mana turn on nothing", n)
	}
}

// With three Islands adamant is in reach, and the overshoot is worth it.
func TestAutoTapStillSpendsThreeBlueOnAdamant(t *testing.T) {
	g, p := readsTable(t)
	readsIslands(g, p, 3)
	pushBattlefieldForTest(g, p.ID, "Thran Dynamo", "Artifact", testReadsDynamo)
	item := autoCast(t, g, p, "Vantress Paladin", "Creature — Human Knight", "{3}{U}", testReadsAdamant)
	if got := item.Paid.SpentOfColor("U"); got < 3 {
		t.Errorf("%d blue mana spent, want 3 for adamant", got)
	}
}

// The floating pool counts toward adamant: {U}{U} floating and one Island
// are three blue, which is what that Island buys.
func TestReadsUsedCountsTheFloatingPool(t *testing.T) {
	g, p := readsTable(t)
	paid := NewCard("Vantress Paladin", p.ID)
	paid.OracleID = testReadsAdamant
	wish := g.autoTapWishFor(p.ID, ManaSpendForCast(paid), 0)
	island := []tapSource{{Slots: []ProducedManaEntry{{Options: []string{"U"}}}, ReadsColor: true}}
	if got := wish.readsUsed(g, p.ID, island); got != 0 {
		t.Errorf("one blue source alone: %d reads used, want 0", got)
	}
	p.ManaPool.AddMana(ManaToken{Color: "U", Count: 2})
	if got := wish.readsUsed(g, p.ID, island); got != 3 {
		t.Errorf("one blue source and {U}{U} floating: %d reads used, want 3", got)
	}
}

// "If {U} was spent" wants one blue mana: the second Island is left.
func TestAutoTapSpendsOneBlueOnAOneBlueReader(t *testing.T) {
	g, p := readsTable(t)
	islands := readsIslands(g, p, 2)
	dynamo := pushBattlefieldForTest(g, p.ID, "Thran Dynamo", "Artifact", testReadsDynamo)
	item := autoCast(t, g, p, "One Blue", "Creature — Human", "{4}", testReadsOneBlue)
	keepCostedTapped(t, g, map[string]uuid.UUID{"Thran Dynamo": dynamo}, nil)
	if n := readsTapped(g, islands); n != 1 {
		t.Errorf("%d Islands tapped, want 1", n)
	}
	if item.Paid.SpentOfColor("U") != 1 {
		t.Errorf("%d blue mana spent, want 1", item.Paid.SpentOfColor("U"))
	}
}

// A card that counts every blue mana still counts every blue source, a
// slot that makes either read colour serves only one of them, and a card
// that reads two colours wants one of each.
func TestReadsUsedByDeclaration(t *testing.T) {
	g, p := readsTable(t)
	src := func(options ...string) tapSource {
		return tapSource{Slots: []ProducedManaEntry{{Options: options}}, ReadsColor: true}
	}
	for _, tc := range []struct {
		name, key string
		read      []tapSource
		want      int
	}{
		{"every mana, three sources", testReadsEvery, []tapSource{src("U"), src("U"), src("U")}, 3},
		{"adamant, four sources", testReadsAdamant, []tapSource{src("U"), src("U"), src("U"), src("U")}, 3},
		{"one blue, no source", testReadsOneBlue, nil, 0},
		{"two colours, two Mountains", testReadsTwo, []tapSource{src("R"), src("R")}, 1},
		{"two colours, one dual", testReadsTwo, []tapSource{src("R", "G")}, 1},
		{"two colours, a dual and a Mountain", testReadsTwo, []tapSource{src("R", "G"), src("R")}, 2},
	} {
		paid := NewCard(tc.name, p.ID)
		paid.OracleID = tc.key
		wish := g.autoTapWishFor(p.ID, ManaSpendForCast(paid), 0)
		if got := wish.readsUsed(g, p.ID, tc.read); got != tc.want {
			t.Errorf("%s: %d reads used, want %d", tc.name, got, tc.want)
		}
	}
}
