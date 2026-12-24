package game

import "testing"

// autotap_x_best_test.go — AutoTapLargestX (#7578), the X picker's
// opening number: the largest X the auto-tapper pays for, read off the
// planner rather than a count of untapped permanents.

const (
	testXBestForest  = "test-xbest-forest"
	testXBestIsland  = "test-xbest-island"
	testXBestSolRing = "test-xbest-sol-ring"
	testXBestRosheen = "test-xbest-rosheen"
)

func xBestTable(t *testing.T) (*Game, *Player) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testXBestForest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testXBestIsland:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		case testXBestSolRing:
			return []ManaAbilityShape{{TapCost: true, Produced: "{C}{C}", Label: "Add {C}{C}"}}
		case testXBestRosheen:
			return []ManaAbilityShape{{
				TapCost: true, Produced: "{C}{C}{C}{C}", Label: "Add {C}{C}{C}{C}",
				Restrictions: []string{ManaRestrictXCost},
			}}
		}
		return nil
	})
	g := newActiveGame(t)
	advanceTo(t, g, StepPrecombatMain)
	p := g.Seats[0]
	p.Hand.Cards = nil
	return g, p
}

func xBestFor(t *testing.T, g *Game, p *Player, cost string, ceiling int) (int, bool) {
	t.Helper()
	spend := ManaSpendForCast(Card{ManaCost: cost, TypeLine: "Sorcery"}).PaidBy(p.ID)
	return g.AutoTapLargestX(p.ID, costFor(t, cost), spend, nil, 0, ceiling)
}

// Three Forests, two Islands and a Sol Ring are seven mana. The
// client's old opening number was 5 for every one of these costs (six
// permanents, minus one).
func TestAutoTapLargestXReadsTheCostAndTheSources(t *testing.T) {
	g, p := xBestTable(t)
	for i := 0; i < 3; i++ {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testXBestForest)
	}
	for i := 0; i < 2; i++ {
		pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testXBestIsland)
	}
	pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testXBestSolRing)

	for _, tc := range []struct {
		cost string
		want int
	}{
		{"{X}", 7},             // Stonecoil Serpent: every mana is X
		{"{X}{G}{U}", 5},       // Hydroid Krasis: two pips come off
		{"{X}{G}{G}{G}", 4},    // Genesis Wave
		{"{X}{X}", 3},          // Walking Ballista: seven mana is X = 3
		{"{X}{X}{X}{U}{U}", 1}, // three slots and two pips
		{"{X}{U}{U}{U}", -1},   // two Islands: not even X = 0
	} {
		got, ok := xBestFor(t, g, p, tc.cost, -1)
		if tc.want < 0 {
			if ok {
				t.Errorf("%s: largest X = %d, want none (only two blue sources)", tc.cost, got)
			}
			continue
		}
		if !ok || got != tc.want {
			t.Errorf("%s: largest X = %d (%v), want %d", tc.cost, got, ok, tc.want)
		}
	}
	// The scan is read-only: nothing was tapped.
	for _, c := range g.Battlefield.Cards {
		if c.Tapped {
			t.Fatalf("%s was tapped by a read-only scan", c.Name)
		}
	}
}

// X-only mana (Rosheen Meanderer) counts toward an {X} cost, and a
// printed ceiling stops the scan.
func TestAutoTapLargestXCountsXOnlyManaAndStopsAtTheCeiling(t *testing.T) {
	g, p := xBestTable(t)
	for i := 0; i < 2; i++ {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testXBestForest)
	}
	pushBattlefieldForTest(g, p.ID, "Rosheen Meanderer", "Legendary Creature — Giant Shaman", testXBestRosheen)

	if got, ok := xBestFor(t, g, p, "{X}{G}", -1); !ok || got != 5 {
		t.Errorf("{X}{G}: largest X = %d (%v), want 5 (Rosheen's four and a Forest)", got, ok)
	}
	if got, ok := xBestFor(t, g, p, "{X}{G}", 3); !ok || got != 3 {
		t.Errorf("{X}{G} under a ceiling of 3: largest X = %d (%v), want 3", got, ok)
	}
	if _, ok := g.AutoTapLargestX(p.ID, costFor(t, "{2}{G}"), ManaSpendForCast(Card{ManaCost: "{2}{G}", TypeLine: "Sorcery"}), nil, 0, -1); ok {
		t.Error("a cost with no {X} reported a largest X")
	}
}

// The number is the one the cast pays: an auto-tapped cast at the
// largest X goes through, and one more is refused.
func TestAutoTapLargestXIsWhatTheCastPays(t *testing.T) {
	for _, cost := range []string{"{X}{G}{U}", "{X}{X}", "{X}"} {
		for _, extra := range []int{0, 1} {
			g, p := xBestTable(t)
			for i := 0; i < 3; i++ {
				pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testXBestForest)
			}
			pushBattlefieldForTest(g, p.ID, "Island", "Basic Land — Island", testXBestIsland)
			pushBattlefieldForTest(g, p.ID, "Sol Ring", "Artifact", testXBestSolRing)
			best, ok := xBestFor(t, g, p, cost, -1)
			if !ok {
				t.Fatalf("%s: no largest X", cost)
			}
			id := pushTypedCardToHandWithCost(p, "X spell", "Sorcery", cost)
			err := g.CastSpell(p.ID, id, CastSpellParams{Strict: true, AutoTap: true, XValue: best + extra})
			if extra == 0 && err != nil {
				t.Errorf("%s at its largest X %d: %v", cost, best, err)
			}
			if extra == 1 && err == nil {
				t.Errorf("%s at X %d, one past the largest: the cast paid", cost, best+1)
			}
		}
	}
}
