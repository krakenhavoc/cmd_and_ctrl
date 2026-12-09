package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap10_wrath_of_sod_test.go — S82 GAP10 seam S10-13, owner answer Q27
// (a): Wrath of Sod's manabond counter, a counter that drives layered
// effects.

const sodOracle = "69909846-94f9-4b2c-918f-274ba2aa4279"

func TestWrathOfSodCarriesTheQ27Caveat(t *testing.T) {
	spec, ok := effects.Lookup(sodOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading || len(spec.Caveats) != 1 {
		t.Fatalf("registered %v, completeness %v, caveats %v", ok, spec.Completeness, spec.Caveats)
	}
}

func sodCreature(g *game.Game, owner uuid.UUID, name, typeLine string, colors []string, keywords ...string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, Owner: owner, Controller: owner,
		Power: 2, Toughness: 2, Colors: colors, Keywords: keywords,
	})
}

func sodEffective(t *testing.T, g *game.Game, id uuid.UUID) game.Card {
	t.Helper()
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

// Every creature becomes a land with only the counter's mana ability; a
// noncreature permanent gets no counter.
func TestWrathOfSodMakesEveryCreatureALandThatTapsForItsColor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	bird := sodCreature(g, opp.ID, "Test Bird", "Creature — Bird", []string{"G"}, "flying")
	golem := sodCreature(g, me.ID, "Test Golem", "Artifact Creature — Golem", nil)
	sphinx := sodCreature(g, me.ID, "Test Sphinx", "Legendary Creature — Sphinx", []string{"W", "U"})
	relic := effectstest.B12Permanent(g, me.ID, "Test Relic", "Artifact")
	effectstest.CastCatalogSpell(t, g, "Wrath of Sod", "Sorcery", sodOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	for _, id := range []uuid.UUID{bird, golem, sphinx} {
		c := sodEffective(t, g, id)
		if c.Counters[effects.CounterManabond] != 1 {
			t.Fatalf("%s has %d manabond counters", c.Name, c.Counters[effects.CounterManabond])
		}
		eff := c.Effective()
		if c.IsCreature() || !c.IsLand() || len(eff.Subtypes) != 0 || slices.Contains(eff.Types, "Artifact") {
			t.Errorf("%s: types %v subtypes %v, want a land and nothing else", c.Name, eff.Types, eff.Subtypes)
		}
		if game.HasKeyword(&c, "flying") {
			t.Errorf("%s kept flying", c.Name)
		}
		if n := len(game.ManaAbilitiesForCard(c)); n != 1 {
			t.Errorf("%s has %d mana abilities, want the counter's one", c.Name, n)
		}
	}
	if c := sodEffective(t, g, sphinx); !slices.Contains(c.Effective().Supertypes, "Legendary") {
		t.Errorf("the legendary sphinx lost its supertype: %v", c.Effective().Supertypes)
	}
	if c := sodEffective(t, g, relic); c.Counters[effects.CounterManabond] != 0 {
		t.Error("a noncreature artifact got a manabond counter")
	}

	// A mono-coloured land adds its colour, a colourless one {C}.
	if err := g.ActivateManaAbility(opp.ID, bird, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the bird: %v", err)
	}
	if got := effectstest.PoolColors(opp); !slices.Equal(got, []string{"G"}) {
		t.Errorf("the green bird added %v, want G", got)
	}
	if err := g.ActivateManaAbility(me.ID, golem, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the golem: %v", err)
	}
	if got := effectstest.PoolColors(me); !slices.Equal(got, []string{"C"}) {
		t.Errorf("the colourless golem added %v, want C", got)
	}
	// A two-colour land adds one mana of either colour (Q27 (a)).
	if err := g.ActivateManaAbility(me.ID, sphinx, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap the sphinx: %v", err)
	}
	c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceMana)
	if c == nil || !slices.Equal(c.ColorOptions, []string{"W", "U"}) {
		t.Fatalf("the sphinx's choice %+v, want W or U", c)
	}
	if err := g.ResolveManaChoice(c.ID, me.ID, "U"); err != nil {
		t.Fatalf("choose U: %v", err)
	}
	if got := effectstest.SortedPool(me); !slices.Equal(got, []string{"C", "U"}) {
		t.Errorf("pool %v, want C and U", got)
	}
}

// The effect belongs to the counter: it lasts while the counter stays, and
// ends when it is removed. A loses-all-abilities effect does not end it.
func TestManabondLastsAsLongAsTheCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := sodCreature(g, me.ID, "Test Bear", "Creature — Bear", []string{"G"}, "trample")
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(bear, effects.CounterManabond, 1); err != nil {
			t.Fatalf("add: %v", err)
		}
	})
	if c := sodEffective(t, g, bear); c.IsCreature() || !c.IsLand() {
		t.Fatal("the bear with a manabond counter is not a land")
	}
	g.WithWriteLock(func() {
		g.RegisterScopedEffectForEffect(bear, g.PinnedObjectsLocked(bear), []game.Mod{game.LoseAllAbilitiesMod()}, game.IndefiniteDuration(), "test — loses all abilities")
	})
	if c := sodEffective(t, g, bear); c.IsCreature() {
		t.Error("losing all abilities ended the counter's effect")
	}
	g.WithWriteLock(func() {
		if err := g.AddCounterForEffect(bear, effects.CounterManabond, -1); err != nil {
			t.Fatalf("remove: %v", err)
		}
	})
	if c := sodEffective(t, g, bear); !c.IsCreature() || c.IsLand() {
		t.Errorf("with the counter gone it is creature %v, land %v; want the bear back", c.IsCreature(), c.IsLand())
	}
}
