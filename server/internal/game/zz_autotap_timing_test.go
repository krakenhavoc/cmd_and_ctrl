package game

import (
	"testing"
	"time"
)

const testFiveColorLand = "test-timing-five"
const testCLand = "test-timing-c"

func TestZZPlannerTiming(t *testing.T) {
	withCatalogHook(t, func(o string) []ManaAbilityShape {
		switch o {
		case testFiveColorLand:
			var out []ManaAbilityShape
			for _, c := range []string{"W", "U", "B", "R", "G"} {
				out = append(out, ManaAbilityShape{TapCost: true, Produced: "{" + c + "}", Label: "Add {" + c + "}"})
			}
			return out
		}
		return nil
	})
	for _, n := range []int{10, 20, 40, 60} {
		g := newActiveGame(t)
		p := g.Seats[0]
		for range n {
			pushBattlefieldForTest(g, p.ID, "Five", "Land", testFiveColorLand)
		}
		for _, cost := range []string{"{W}{U}{B}{R}{G}{5}", "{W}{W}{U}{U}{B}{B}{R}{R}{G}{G}{C}", "{C}{W}{W}{U}{U}{B}{B}{R}{R}{G}{G}", "{20}{W}{U}{B}{R}{G}{C}"} {
			c := costFor(t, cost)
			t0 := time.Now()
			var ok bool
			g.ReadSnapshot(func() { ok = g.AutoTapTopUpForEffectExcluding(p.ID, c, 0, ManaSpendContext{}, nil) })
			t.Logf("n=%d cost=%s ok=%v %v", n, cost, ok, time.Since(t0))
		}
	}
}

func BenchmarkZZPlanner60(b *testing.B) {
	t := &testing.T{}
	_ = t
	prev := CatalogManaAbilities
	CatalogManaAbilities = func(o string) []ManaAbilityShape {
		if o == testFiveColorLand {
			var out []ManaAbilityShape
			for _, c := range []string{"W", "U", "B", "R", "G"} {
				out = append(out, ManaAbilityShape{TapCost: true, Produced: "{" + c + "}", Label: "Add {" + c + "}"})
			}
			return out
		}
		return prev(o)
	}
	defer func() { CatalogManaAbilities = prev }()
	g := newActiveGameWithSeats(b, 4)
	p := g.Seats[0]
	for range 60 {
		pushBattlefieldForTest(g, p.ID, "Five", "Land", testFiveColorLand)
	}
	for _, cost := range []string{"{W}{U}{B}{R}{G}{5}", "{W}{W}{U}{U}{B}{B}{R}{R}{G}{G}{C}"} {
		c, _ := ParseCost(cost)
		b.Run(cost, func(b *testing.B) {
			for b.Loop() {
				g.ReadSnapshot(func() { g.AutoTapTopUpForEffectExcluding(p.ID, c, 0, ManaSpendContext{}, nil) })
			}
		})
	}
}
