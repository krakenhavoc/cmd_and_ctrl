package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_dies_tokens_8743_test.go — #8743, the first shape of
// the trig105 audit: a death trigger that makes tokens counted from the
// dying creature's last power or last +1/+1 counters (Hangarback Walker,
// Chasm Skulker, Nested Shambler, Goldvein Hydra) was a closure, so every
// sweeper batch it sat in asked "The game can't yet compare X's trigger
// with the others". The count is fixed by the time the batch exists (CR
// 603.10a), frozen on the item, and the rows are declared token steps
// (CreateTokensForItemAmount).

var deathTokens8743 = []struct {
	name, typeLine, oracle string
	power, counters        int
	token                  string
	want                   int
}{
	{"Hangarback Walker", "Artifact Creature — Construct", "dde55256-5259-44e7-a267-fca45a7f0d04", 0, 2, "Thopter", 2},
	{"Chasm Skulker", "Creature — Squid Horror", "69facbc7-3859-4716-b627-5199571fb3cf", 1, 1, "Squid", 1},
	{"Nested Shambler", "Creature — Squirrel Horror", "bfa882ee-de18-4ef8-8957-3e04ed6e3c1e", 2, 0, "Squirrel", 2},
	{"Goldvein Hydra", "Creature — Hydra", "2b62543f-a475-457a-a96b-b5d070383d3c", 0, 3, "Treasure", 3},
}

func TestDeathTokenRowsDeclareATokenStep(t *testing.T) {
	for _, c := range deathTokens8743 {
		found := false
		for _, r := range game.CatalogTriggers(c.oracle) {
			if len(r.Footprint) == 1 && r.Footprint[0].Kind == game.FootprintCreateToken && r.Footprint[0].AmountFromItem {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no row declares a token step counted off the item", c.name)
		}
	}
}

// deathTokenBoard8743 puts each named row on the active seat's side at its
// power and counters, Blood Artist beside them, and a Bear on each side.
func deathTokenBoard8743(t *testing.T, names ...string) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	for _, n := range names {
		for _, c := range deathTokens8743 {
			if c.name != n {
				continue
			}
			id := effectstest.B21Push(g, me.ID, c.name, c.typeLine, c.oracle, c.power, 1)
			if c.counters > 0 {
				g.WithWriteLock(func() {
					if err := g.AddCounterForEffect(id, game.CounterPlusOne, c.counters); err != nil {
						t.Fatal(err)
					}
				})
			}
		}
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	effectstest.ToMain(t, g)
	return g, me
}

// The four rows die together beside Blood Artist's drains: tokens counted
// from fixed numbers, and drains that read no permanent. No prompt, and
// each row makes its count.
func TestASweeperOverTheDeathTokenRowsDoesNotAsk(t *testing.T) {
	names := make([]string, 0, len(deathTokens8743))
	for _, c := range deathTokens8743 {
		names = append(names, c.name)
	}
	g, me := deathTokenBoard8743(t, names...)
	if ch := wrath(t, g); ch != nil {
		t.Fatalf("the death token rows asked: %q", ch.TriggerOrderWhy)
	}
	for _, c := range deathTokens8743 {
		if n, _ := effectstest.CountTokensNamed(g, me.ID, c.token); n != c.want {
			t.Errorf("%s: %d %s tokens, want %d", c.name, n, c.token, c.want)
		}
	}
}

// Each row alone beside Blood Artist, one pair at a time: no prompt.
func TestEachDeathTokenRowBesideBloodArtistDoesNotAsk(t *testing.T) {
	for _, c := range deathTokens8743 {
		t.Run(c.name, func(t *testing.T) {
			g, me := deathTokenBoard8743(t, c.name)
			if ch := wrath(t, g); ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			if n, _ := effectstest.CountTokensNamed(g, me.ID, c.token); n != c.want {
				t.Errorf("%d %s tokens, want %d", n, c.token, c.want)
			}
		})
	}
}

// An item saved on a stack before the rows froze their count carries none:
// Hangarback Walker's and Chasm Skulker's read the counters the source had
// as it last existed, as the rows did before.
func TestDeathTokenRowsReadLastCountersOnAnItemWithoutACount(t *testing.T) {
	for _, c := range deathTokens8743[:2] {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			id := effectstest.B21Push(g, me.ID, c.name, c.typeLine, c.oracle, c.power, 1)
			g.WithWriteLock(func() {
				if err := g.AddCounterForEffect(id, game.CounterPlusOne, c.counters); err != nil {
					t.Fatal(err)
				}
			})
			effectstest.ToMain(t, g)
			g.WithWriteLock(func() {
				if err := g.DestroyPermanentForEffect(id); err != nil {
					t.Fatal(err)
				}
			})
			// Zero the frozen count, as an item saved before #8743 had it.
			for _, it := range g.PendingTriggers {
				if it != nil && it.SourceCardID == id {
					it.Params.Amount = 0
				}
			}
			for _, it := range g.StackMeta {
				if it != nil && it.SourceCardID == id {
					it.Params.Amount = 0
				}
			}
			effectstest.SettleWithoutPrompts(t, g)
			if n, _ := effectstest.CountTokensNamed(g, me.ID, c.token); n != c.want {
				t.Errorf("%d %s tokens, want %d", n, c.token, c.want)
			}
		})
	}
}
