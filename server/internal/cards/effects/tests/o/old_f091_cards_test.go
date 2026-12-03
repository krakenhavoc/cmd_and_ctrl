package testso

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// old_f091_cards_test.go — gap7 batch f091 (Astral and promo cards): Gleemox,
// Prismatic Dragon, Ashuza's Breath, Camato Scout, Rainbow Knights and
// Necropolis of Azar.

const (
	f091GleemoxOracle  = "645f7a40-304d-4a7c-ab22-5043f5904716"
	f091DragonOracle   = "0499a59d-5bb1-4907-874e-e89ee5e4b992"
	f091BreathOracle   = "9ccbc379-05bc-4359-b1f6-3a022ae37a1e"
	f091ScoutOracle    = "2f05cfc0-6029-4618-8d79-39cd0a6a3b5f"
	f091KnightsOracle  = "5ae62bf3-ab1e-4968-ad7d-6f06a7254cfa"
	f091NecropolisOrcl = "1c67d3cd-59db-422b-a242-2a6ca51d543d"
)

func TestOldF091CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f091GleemoxOracle:  "Gleemox",
		f091DragonOracle:   "Prismatic Dragon",
		f091BreathOracle:   "Ashuza's Breath",
		f091ScoutOracle:    "Camato Scout",
		f091KnightsOracle:  "Rainbow Knights",
		f091NecropolisOrcl: "Necropolis of Azar",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestOldF091GleemoxTapsForOneManaOfAnyColour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	mox := effectstest.B12Push(g, me.ID, "Gleemox", "Artifact", f091GleemoxOracle, 0, 0)
	effectstest.AdvanceToMain(t, g)
	if got := effectstest.ManaAbilityProduced(t, g, mox); len(got) != 1 {
		t.Fatalf("Gleemox offers %v, want one mana ability", got)
	}
	if err := g.ActivateManaAbility(me.ID, mox, 0, game.ManaAbilityParams{Colors: []string{"U"}}); err != nil {
		t.Fatalf("tap for blue: %v", err)
	}
	if colors := effectstest.PoolColors(me); len(colors) != 1 || colors[0] != "U" {
		t.Errorf("pool %v, want one blue mana", colors)
	}
}

func TestOldF091PrismaticDragonBecomesARandomColourPermanently(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	dragon := effectstest.B12Push(g, me.ID, "Prismatic Dragon", "Creature — Dragon", f091DragonOracle, 2, 3)
	effectstest.AdvanceToMain(t, g)
	seen := map[string]bool{}
	for i := 0; i < 12; i++ {
		effectstest.FillPoolColored(me, "W", 2)
		if err := g.ActivateCatalogAbility(me.ID, dragon, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		colors := effectstest.EffectiveColors(t, g, dragon)
		if len(colors) != 1 || !slices.Contains(effects.OldF091RandomColors, colors[0]) {
			t.Fatalf("colours %v, want exactly one of the five", colors)
		}
		seen[colors[0]] = true
	}
	if len(seen) < 2 {
		t.Errorf("twelve draws gave only %v", seen)
	}
}

func TestOldF091PrismaticDragonDrawsAtYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	dragon := effectstest.B12Push(g, me.ID, "Prismatic Dragon", "Creature — Dragon", f091DragonOracle, 2, 3)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if colors := effectstest.EffectiveColors(t, g, dragon); len(colors) != 1 {
		t.Errorf("colours %v after your upkeep, want exactly one", colors)
	}
}

func TestOldF091AshuzasBreathDealsZeroOneOrTwoToEachCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	var ids []uuid.UUID
	for i := 0; i < 20; i++ {
		owner := me
		if i%2 == 1 {
			owner = opp
		}
		ids = append(ids, effectstest.B12Creature(g, owner.ID, "Wall", "Creature — Wall", 0, 9))
	}
	effectstest.CastCatalogSpell(t, g, "Ashuza's Breath", "Sorcery", f091BreathOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	seen := map[int]bool{}
	for _, id := range ids {
		c, ok := effectstest.BattlefieldCard(g, id)
		if !ok {
			t.Fatal("a 0/9 wall died")
		}
		if c.DamageMarked < 0 || c.DamageMarked > 2 {
			t.Errorf("a creature has %d damage, want 0 to 2", c.DamageMarked)
		}
		seen[c.DamageMarked] = true
	}
	if len(seen) < 2 {
		t.Errorf("twenty creatures all took the same damage %v", seen)
	}
}

func TestOldF091CamatoScoutHasLandwalkOfARandomBasicType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	scout := effectstest.CastAndResolveCreature(t, g, "Camato Scout", "Creature — Merfolk", f091ScoutOracle)
	var option string
	g.ReadSnapshot(func() { option = g.ChosenOptionOf(scout) })
	if !slices.Contains(game.BasicLandTypes, option) {
		t.Fatalf("chosen option %q, want a basic land type", option)
	}
	if !effectstest.HasKeywordOf(g, scout, game.LandwalkToken(option)) {
		t.Errorf("Scout has no %s", game.LandwalkToken(option))
	}
	for _, other := range game.BasicLandTypes {
		if other != option && effectstest.HasKeywordOf(g, scout, game.LandwalkToken(other)) {
			t.Errorf("Scout also has %s", game.LandwalkToken(other))
		}
	}
}

func TestOldF091RainbowKnightsGainsRandomProtectionAndPumps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	knights := effectstest.CastAndResolveCreature(t, g, "Rainbow Knights", "Creature — Knights", f091KnightsOracle)
	effectstest.PassPriorityAroundTable(t, g)
	got := 0
	for _, c := range effects.OldF091RandomColors {
		if effectstest.HasKeywordOf(g, knights, game.ProtectionFromColor(c)) {
			got++
		}
	}
	if got != 1 {
		t.Fatalf("Rainbow Knights has protection from %d colours, want 1", got)
	}
	effectstest.FillPoolColored(me, "W", 2)
	if err := g.ActivateCatalogAbility(me.ID, knights, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("first strike: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasKeywordOf(g, knights, "first strike") {
		t.Error("no first strike")
	}
	seen := map[int]bool{}
	for i := 0; i < 12; i++ {
		effectstest.FillPoolColored(me, "W", 2)
		before, _ := effectstest.EffectivePTOf(t, g, knights)
		if err := g.ActivateCatalogAbility(me.ID, knights, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("pump: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		after, _ := effectstest.EffectivePTOf(t, g, knights)
		if d := after - before; d < 0 || d > 2 {
			t.Fatalf("pump of %d, want 0 to 2", d)
		} else {
			seen[d] = true
		}
	}
	if len(seen) < 2 {
		t.Errorf("twelve pumps gave only %v", seen)
	}
}

func TestOldF091NecropolisOfAzarCountsNonblackDeathsAndMakesRandomSpawn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	nec := effectstest.B12Push(g, me.ID, "Necropolis of Azar", "Enchantment", f091NecropolisOrcl, 0, 0)
	black := effectstest.B12Creature(g, me.ID, "Black Bear", "Creature — Bear", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == black {
				g.Battlefield.Cards[i].Colors = []string{"B"}
			}
		}
	})
	green := effectstest.B12Creature(g, me.ID, "Green Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, black)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldCountersOf(g, nec, "husk"); n != 0 {
		t.Fatalf("%d husk counters after a black creature died, want 0", n)
	}
	effectstest.KillCreature(t, g, me.ID, green)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldCountersOf(g, nec, "husk"); n != 1 {
		t.Fatalf("%d husk counters after a nonblack creature died, want 1", n)
	}
	effectstest.FillPoolColored(me, "B", 5)
	if err := g.ActivateCatalogAbility(me.ID, nec, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.BattlefieldCountersOf(g, nec, "husk"); n != 0 {
		t.Errorf("%d husk counters left, want 0", n)
	}
	spawn := effectstest.BattlefieldTokenNamed(t, g, "Spawn of Azar")
	if spawn.Power < 1 || spawn.Power > 3 || spawn.Toughness < 1 || spawn.Toughness > 3 {
		t.Errorf("Spawn of Azar is %d/%d, want each from 1 to 3", spawn.Power, spawn.Toughness)
	}
	if !effectstest.HasKeywordOf(g, spawn.InstanceID, "swampwalk") {
		t.Error("the Spawn has no swampwalk")
	}
	if cols := effectstest.EffectiveColors(t, g, spawn.InstanceID); len(cols) != 1 || cols[0] != "B" {
		t.Errorf("the Spawn's colours are %v, want black", cols)
	}
}
