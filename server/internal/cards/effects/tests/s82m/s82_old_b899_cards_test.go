package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b899_cards_test.go — Limited Edition Alpha, batch 899 (S82 OLD,
// #5642): activated abilities. Every test plays the real catalog entry.

const (
	oldB899Conservator = "1940e56d-0972-4ca4-946c-bbd42dde1dcb"
	oldB899LivingWall  = "4844312c-3c9d-4ca1-986d-4ad35e68454e"
	oldB899Hive        = "87a77482-f286-4fb1-b179-85b2095bb768"
	oldB899Wisp        = "8b60fcfe-fb90-4a00-a708-25b59bfc9b5a"
	oldB899Statue      = "96162b22-41e7-4559-aa1b-c18f42abcb52"
	oldB899Druid       = "a4ae41c7-9631-407d-8fd3-04f403d940a8"
	oldB899Troll       = "d6329dcc-b450-482a-8ee3-45449f7a4b3d"
	oldB899Prism       = "eb228a6c-bceb-45c3-a258-3f209682e1c6"
	oldB899Brambles    = "f8d82a00-c10e-4b9e-9642-d05706900a97"
)

func TestOldB899EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldB899Conservator: "Conservator", oldB899LivingWall: "Living Wall", oldB899Hive: "The Hive",
		oldB899Wisp: "Will-o'-the-Wisp", oldB899Statue: "Jade Statue", oldB899Druid: "Ley Druid",
		oldB899Troll: "Uthden Troll", oldB899Prism: "Celestial Prism", oldB899Brambles: "Wall of Brambles",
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

// oldB899Perm puts a ready (not summoning sick) catalog permanent of seat 0 in
// a main phase.
func oldB899Perm(t *testing.T, g *game.Game, name, typeLine, oracle string, power, toughness int) uuid.UUID {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	id := effectstest.SeedPermanentWithOracle(g, g.Seats[0].ID, name, typeLine, oracle)
	effectstest.UntapForTest(g, id)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].SummonedThisTurn = false
				g.Battlefield.Cards[i].Power, g.Battlefield.Cards[i].Toughness = power, toughness
			}
		}
	})
	return id
}

func oldB899Activate(t *testing.T, g *game.Game, src uuid.UUID, mana string, params game.ActivateAbilityParams) error {
	t.Helper()
	if mana != "" {
		effectstest.FloatMana(t, g, g.Seats[0], mana)
	}
	params.Strict = true
	return g.ActivateCatalogAbility(g.Seats[0].ID, src, 0, params)
}

func TestOldB899ConservatorPreventsTheNextTwoDamageToYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cons := oldB899Perm(t, g, "Conservator", "Artifact", oldB899Conservator, 0, 0)
	if err := oldB899Activate(t, g, cons, "{C}{C}", game.ActivateAbilityParams{}); err == nil {
		t.Fatal("Conservator was activated without {3}")
	}
	if err := oldB899Activate(t, g, cons, "{C}{C}{C}", game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(opp.ID, me.ID, 5) })
	if me.Life != life-3 {
		t.Errorf("life %d -> %d, want -3 after preventing 2 of 5", life, me.Life)
	}
	if !effectstest.IsTapped(g, cons) {
		t.Error("Conservator did not tap")
	}
}

func TestOldB899RegeneratingCreaturesGetAShieldForTheirCost(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, oracle, mana string
		kw                           string
	}{
		{"Living Wall", "Artifact Creature — Wall", oldB899LivingWall, "{C}", "defender"},
		{"Will-o'-the-Wisp", "Creature — Spirit", oldB899Wisp, "{B}", "flying"},
		{"Uthden Troll", "Creature — Troll", oldB899Troll, "{R}", ""},
		{"Wall of Brambles", "Creature — Plant Wall", oldB899Brambles, "{G}", "defender"},
	} {
		g := effectstest.NewCatalogGame(t)
		id := oldB899Perm(t, g, tc.name, tc.typeLine, tc.oracle, 2, 2)
		if tc.kw != "" && !effectstest.HasEffectiveKeyword(t, g, id, tc.kw) {
			t.Errorf("%s lacks %s", tc.name, tc.kw)
		}
		if err := oldB899Activate(t, g, id, "", game.ActivateAbilityParams{}); err == nil {
			t.Errorf("%s regenerated for free", tc.name)
		}
		if err := oldB899Activate(t, g, id, tc.mana, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("%s: activate: %v", tc.name, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := effectstest.RegenShieldsOn(t, g, id); got != 1 {
			t.Errorf("%s has %d regeneration shields, want 1", tc.name, got)
		}
	}
}

func TestOldB899TheHiveMakesAWasp(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	hive := oldB899Perm(t, g, "The Hive", "Artifact", oldB899Hive, 0, 0)
	if err := oldB899Activate(t, g, hive, "{C}{C}{C}{C}", game.ActivateAbilityParams{}); err == nil {
		t.Fatal("The Hive was activated for {4}")
	}
	if err := oldB899Activate(t, g, hive, "{C}{C}{C}{C}{C}", game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var wasps int
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Wasp" && c.IsCreature() && c.IsArtifact() && c.HasSubtype("Insect") && c.Power == 1 && c.Toughness == 1 &&
				game.HasKeyword(&c, "flying") && len(c.Colors) == 0 && c.Controller == g.Seats[0].ID {
				wasps++
			}
		}
	})
	if wasps != 1 {
		t.Errorf("%d 1/1 colorless flying Wasp artifact Insects, want 1", wasps)
	}
}

func TestOldB899JadeStatueIsAGolemOnlyDuringCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	statue := oldB899Perm(t, g, "Jade Statue", "Artifact", oldB899Statue, 0, 0)
	if err := oldB899Activate(t, g, statue, "{C}{C}", game.ActivateAbilityParams{}); err == nil {
		t.Fatal("Jade Statue animated in a main phase")
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := oldB899Activate(t, g, statue, "{C}{C}", game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate in combat: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsCreatureNow(g, statue) {
		t.Fatal("the statue is not a creature during combat")
	}
	if p, tough := effectstest.PtOf(t, g, statue); p != 3 || tough != 6 {
		t.Errorf("the statue is %d/%d, want 3/6", p, tough)
	}
	if !effectstest.LayeredCard(t, g, statue).HasSubtype("Golem") {
		t.Error("the statue is not a Golem")
	}
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if effectstest.IsCreatureNow(g, statue) {
		t.Error("the statue is still a creature after combat")
	}
}

func TestOldB899LeyDruidUntapsATargetLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	druid := oldB899Perm(t, g, "Ley Druid", "Creature — Human Druid", oldB899Druid, 1, 1)
	land := effectstest.PushLandFor(g, me.ID, "Forest", "Basic Land — Forest")
	effectstest.TapForTest(t, g, land)
	if err := oldB899Activate(t, g, druid, "", game.ActivateAbilityParams{Targets: effectstest.CardTarget(druid)}); err == nil {
		t.Fatal("Ley Druid targeted a creature that is not a land")
	}
	if err := oldB899Activate(t, g, druid, "", game.ActivateAbilityParams{Targets: effectstest.CardTarget(land)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, land) {
		t.Error("the land is still tapped")
	}
	if !effectstest.IsTapped(g, druid) {
		t.Error("Ley Druid did not tap for its own cost")
	}
}

func TestOldB899CelestialPrismMakesOneManaOfAnyColorForTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	prism := oldB899Perm(t, g, "Celestial Prism", "Artifact", oldB899Prism, 0, 0)
	g.WithWriteLock(func() { me.ManaPool.EmptyPool() })
	if err := g.ActivateManaAbility(me.ID, prism, 0, game.ManaAbilityParams{}); err == nil {
		t.Fatal("Celestial Prism made mana without paying {2}")
	}
	effectstest.DcMana(t, g, me.ID, "{C}{C}")
	if err := g.ActivateManaAbility(me.ID, prism, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	for _, ch := range g.PendingChoices {
		if ch != nil && ch.Kind == game.PendingChoiceMana && ch.Chooser == me.ID {
			if err := g.ResolveManaChoice(ch.ID, me.ID, "G"); err != nil {
				t.Fatalf("choose: %v", err)
			}
		}
	}
	if got := effectstest.Batch01PoolColors(me); len(got) != 1 || got[0] != "G" {
		t.Errorf("pool %v, want exactly one green mana (the {C}{C} paid the {2})", got)
	}
}
