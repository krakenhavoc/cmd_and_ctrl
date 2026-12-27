package game

import (
	"testing"

	"github.com/google/uuid"
)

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
	return g.AutoTapLargestX(p.ID, costFor(t, cost), spend, nil, 0, ceiling, 0)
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
	if _, ok := g.AutoTapLargestX(p.ID, costFor(t, "{2}{G}"), ManaSpendForCast(Card{ManaCost: "{2}{G}", TypeLine: "Sorcery"}), nil, 0, -1, 0); ok {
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

// foldedXTable is five Forests and three 2/2s, with the payments that fold
// {X} into the generic before the preview's cost is final (#8888): convoke
// on "test-xbest-chord", delve on "test-xbest-knot", an {X} waterbend cost
// on "test-xbest-bend" and a flat one on "test-xbest-flat".
func foldedXTable(t *testing.T) (*Game, *Player, []uuid.UUID) {
	t.Helper()
	prevTap, prevDelve := CatalogTapPermanentsCost, CatalogDelve
	CatalogTapPermanentsCost = func(key string) *TapPermanentsCost {
		switch key {
		case "test-xbest-chord":
			return convokeForTest()
		case "test-xbest-bend":
			return waterbendForTest("{X}")
		case "test-xbest-flat":
			return waterbendForTest("{2}")
		}
		return nil
	}
	CatalogDelve = func(key string) bool { return key == "test-xbest-knot" }
	t.Cleanup(func() { CatalogTapPermanentsCost, CatalogDelve = prevTap, prevDelve })

	g, p := xBestTable(t)
	for i := 0; i < 5; i++ {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testXBestForest)
	}
	var bears []uuid.UUID
	for i := 0; i < 3; i++ {
		id := pushBattlefieldForTest(g, p.ID, "Bear", "Creature — Bear", "")
		findBattlefieldCard(g, id).Colors = []string{"G"}
		bears = append(bears, id)
	}
	return g, p, bears
}

// Every answer is also put to CastSpell: the cast at the reported X is
// legal and one more X is not, so the number is the real ceiling.
func TestAutoTapLargestCastXPricesTheFoldedX(t *testing.T) {
	for _, tc := range []struct {
		name, oracle, cost string
		taps, delve        int
		want               int
		found              bool
	}{
		{"convoke, nothing tapped", "test-xbest-chord", "{X}{G}{G}{G}", 0, 0, 2, true},
		{"convoke, two creatures", "test-xbest-chord", "{X}{G}{G}{G}", 2, 0, 4, true},
		{"convoke, {X} twice", "test-xbest-chord", "{X}{X}{G}", 3, 0, 3, true},
		{"convoke, X = 0 out of reach", "test-xbest-chord", "{X}{U}", 1, 0, 0, false},
		{"delve, nothing exiled", "test-xbest-knot", "{X}{G}{G}", 0, 0, 3, true},
		{"delve, three exiled", "test-xbest-knot", "{X}{G}{G}", 0, 3, 6, true},
		{"waterbend {X}, two creatures", "test-xbest-bend", "{G}", 2, 0, 6, true},
		{"waterbend with no {X}", "test-xbest-flat", "{G}", 2, 0, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, p, bears := foldedXTable(t)
			card := optBestCard(t, g, p, tc.name, "Sorcery", tc.oracle, tc.cost)
			params := CastSpellParams{TapIDs: bears[:tc.taps]}
			for i := 0; i < tc.delve; i++ {
				dead := Card{InstanceID: uuid.New(), Name: "Dead", TypeLine: "Instant", Owner: p.ID, Controller: p.ID}
				p.Graveyard.PushTop(dead)
				params.DelveIDs = append(params.DelveIDs, dead.InstanceID)
			}

			got, found := g.AutoTapLargestCastX(p.ID, card, params, nil, 0, -1)
			if got != tc.want || found != tc.found {
				t.Fatalf("best = %d, %v; want %d, %v", got, found, tc.want, tc.found)
			}
			if !found {
				return
			}
			if capped, _ := g.AutoTapLargestCastX(p.ID, card, params, nil, 0, 1); capped != 1 {
				t.Errorf("with the card's X capped at 1: best = %d, want 1", capped)
			}
			params.Strict, params.AutoTap = true, true
			params.XValue = got + 1
			if err := g.CastSpell(p.ID, card.InstanceID, params); err == nil {
				t.Errorf("X = %d was cast; the preview said %d is the most", got+1, got)
			}
			params.XValue = got
			if err := g.CastSpell(p.ID, card.InstanceID, params); err != nil {
				t.Errorf("X = %d, the reported best, was refused: %v", got, err)
			}
		})
	}
}

// An activation's waterbend keeps {X} in the cost it hands over and takes
// the taps off per X, since a tap past the generic at a small X pays
// nothing there and {1} at a larger one.
func TestAutoTapLargestXTakesWaterbendTapsOffAtEachX(t *testing.T) {
	g, p := xBestTable(t)
	for i := 0; i < 4; i++ {
		pushBattlefieldForTest(g, p.ID, "Forest", "Basic Land — Forest", testXBestForest)
	}
	got, found := g.AutoTapLargestX(p.ID, costFor(t, "{X}"), ManaSpendContext{}, nil, 0, -1, 2)
	if !found || got != 6 {
		t.Errorf("{X} from four Forests and two waterbend taps: best = %d, %v; want 6", got, found)
	}
}
