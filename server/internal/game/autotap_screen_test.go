package game

import (
	"math/rand/v2"
	"testing"
)

// autotap_screen_test.go — #6780: planCannotExist answers "no plan" only
// when the planner has none, and answers it on the boards where the
// search used to spend its whole budget.

const testScreenFive = "test-6780-five-colors"

func withScreenCatalog(t *testing.T) {
	t.Helper()
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		if oracleID != testScreenFive {
			return nil
		}
		var out []ManaAbilityShape
		for _, c := range []string{"W", "U", "B", "R", "G"} {
			out = append(out, ManaAbilityShape{TapCost: true, Produced: "{" + c + "}", Label: "Add {" + c + "}"})
		}
		return out
	})
}

// Sixty lands with five mana abilities each cannot pay a {C}: the screen
// says so, and the planner refuses it. Before the screen the coloured
// pass tried every booking of the ten coloured symbols first.
func TestAutoTapScreenRefusesWhatNoSourceCanPay(t *testing.T) {
	withScreenCatalog(t)
	g := newActiveGame(t)
	p := g.Seats[0]
	for range 60 {
		pushBattlefieldForTest(g, p.ID, "Prismatic Land", "Land", testScreenFive)
	}
	for _, tc := range []struct {
		cost   string
		refuse bool
	}{
		{"{W}{W}{U}{U}{B}{B}{R}{R}{G}{G}{C}", true},
		{"{C}{W}{U}{B}{R}{G}", true},
		{"{61}", true},
		{"{55}{W}{U}{B}{R}{G}", false},
		{"{W}{W}{U}{U}{B}{B}{R}{R}{G}{G}", false},
	} {
		cost := costFor(t, tc.cost)
		var screened, ok bool
		g.ReadSnapshot(func() {
			screened = planCannotExist(gatherWishedSources(g, p.ID, nil, &autoTapWish{}), cost, 0, true)
			ok = g.AutoTapTopUpForEffectExcluding(p.ID, cost, 0, ManaSpendContext{}, nil)
		})
		if screened != tc.refuse || ok == tc.refuse {
			t.Errorf("%s: screened %v, payable %v; want screened %v", tc.cost, screened, ok, tc.refuse)
		}
	}
}

// The relaxation: on random boards of basics, duals, five-colour lands,
// Sol Rings and Wastes, whenever the planner finds a plan the screen has
// not refused it.
func TestAutoTapScreenNeverRefusesAPayableCost(t *testing.T) {
	withScreenCatalog(t)
	rng := rand.New(rand.NewPCG(6780, 1))
	kinds := []struct{ name, typeLine, oracle string }{
		{"Plains", "Basic Land — Plains", ""},
		{"Island", "Basic Land — Island", ""},
		{"Swamp", "Basic Land — Swamp", ""},
		{"Mountain", "Basic Land — Mountain", ""},
		{"Forest", "Basic Land — Forest", ""},
		{"Tundra", "Land — Plains Island", ""},
		{"Badlands", "Land — Swamp Mountain", ""},
		{"Prismatic Land", "Land", testScreenFive},
	}
	symbols := []string{"{W}", "{U}", "{B}", "{R}", "{G}", "{W/U}", "{B/G}", "{2/R}", "{1}", "{2}"}
	payable := 0
	for trial := range 400 {
		g := newActiveGame(t)
		p := g.Seats[0]
		for range 1 + rng.IntN(7) {
			k := kinds[rng.IntN(len(kinds))]
			pushBattlefieldForTest(g, p.ID, k.name, k.typeLine, k.oracle)
		}
		spec := ""
		for range 1 + rng.IntN(5) {
			spec += symbols[rng.IntN(len(symbols))]
		}
		cost := costFor(t, spec)
		var screened, ok bool
		g.ReadSnapshot(func() {
			screened = planCannotExist(gatherWishedSources(g, p.ID, nil, &autoTapWish{}), cost, 0, true)
			_, ok = g.autoTapLocked(p.ID, cost, 0, nil)
		})
		if ok {
			payable++
			if screened {
				t.Fatalf("trial %d: %s is payable but the screen refused it", trial, spec)
			}
		}
	}
	if payable < 100 {
		t.Fatalf("only %d of 400 random costs were payable; the test is not exercising the screen", payable)
	}
}
