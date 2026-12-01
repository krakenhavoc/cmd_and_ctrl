package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_b878_cards_test.go — Legends creatures, S82 OLD batch 878 (#5639),
// played through the real catalog entries.

const (
	o878Wretched   = "27af77e5-6680-43d3-9202-40be9b5d14a0"
	o878Abomin     = "2c57c4e9-0a46-45d6-92db-9203fb722b60"
	o878Medusa     = "2cf5ce1f-d5f6-44cd-96e5-87d990d7e770"
	o878Halfdane   = "2ee13155-a3b8-4cad-8e68-5d2c5aba3bb4"
	o878Leprechaun = "5456f00c-0bef-4c14-902f-f5c14475f284"
	o878Amrou      = "79644192-8f99-4d04-b151-6f74a4dbda0a"
	o878Akron      = "c5f50a78-9dc4-4f3c-aa11-b41c8278bc16"
	o878Being      = "c98b725e-ca16-4576-bf53-653d4028d861"
)

func TestS82OldB878CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		o878Wretched: "The Wretched", o878Abomin: "Abomination", o878Medusa: "Infernal Medusa", o878Halfdane: "Halfdane",
		o878Leprechaun: "Aisling Leprechaun", o878Amrou: "Amrou Kithkin", o878Akron: "Akron Legionnaire", o878Being: "Enchanted Being",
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

// o878Combat has seat 0's attacker attacked seat 1, who blocks with blocker (if
// it is not Nil), then plays combat damage and the end of combat step out.
func o878Combat(t *testing.T, g *game.Game, attacker, blocker uuid.UUID) {
	t.Helper()
	effectstest.Pr7bAttack(t, g, g.Seats[1].ID, attacker)
	if blocker != uuid.Nil {
		effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{blocker: attacker})
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestS82OldB878AbominationDestroysGreenAndWhiteBlockersAtEndOfCombat(t *testing.T) {
	for _, tc := range []struct {
		color string
		dies  bool
	}{{"G", true}, {"W", true}, {"R", false}} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		abom := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Abomination", TypeLine: "Creature — Horror",
			OracleID: o878Abomin, Power: 2, Toughness: 6, Owner: me.ID, Controller: me.ID})
		foe := effectstest.B16Creature(g, opp.ID, "Foe", "Creature — Bear", 1, 9, tc.color)
		o878Combat(t, g, abom, foe)
		if got := !g.Battlefield.Contains(foe); got != tc.dies {
			t.Errorf("%s blocker destroyed = %v, want %v", tc.color, got, tc.dies)
		}
	}
	// As the blocker: it destroys a green attacker it blocks.
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B16Creature(g, me.ID, "Green Attacker", "Creature — Bear", 1, 9, "G")
	abom := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Abomination", TypeLine: "Creature — Horror",
		OracleID: o878Abomin, Power: 2, Toughness: 6, Owner: opp.ID, Controller: opp.ID})
	o878Combat(t, g, attacker, abom)
	if g.Battlefield.Contains(attacker) {
		t.Error("the green creature the Abomination blocked survived")
	}
}

func TestS82OldB878InfernalMedusaDestroysWhatItBlocksAndNonWallsThatBlockIt(t *testing.T) {
	medusa := func(g *game.Game, owner uuid.UUID) uuid.UUID {
		return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Infernal Medusa", TypeLine: "Creature — Gorgon",
			OracleID: o878Medusa, Power: 2, Toughness: 9, Owner: owner, Controller: owner})
	}
	for _, tc := range []struct {
		name, typeLine string
		dies           bool
	}{{"Bear", "Creature — Bear", true}, {"Wall", "Creature — Wall", false}} {
		// Becomes blocked.
		g := effectstest.NewCatalogGame(t)
		m := medusa(g, g.Seats[0].ID)
		foe := effectstest.B12Creature(g, g.Seats[1].ID, tc.name, tc.typeLine, 0, 9)
		o878Combat(t, g, m, foe)
		if got := !g.Battlefield.Contains(foe); got != tc.dies {
			t.Errorf("blocked by a %s: destroyed = %v, want %v", tc.name, got, tc.dies)
		}
		// Blocks: any creature, a Wall included.
		g = effectstest.NewCatalogGame(t)
		attacker := effectstest.B12Creature(g, g.Seats[0].ID, tc.name, tc.typeLine, 0, 9)
		m = medusa(g, g.Seats[1].ID)
		o878Combat(t, g, attacker, m)
		if g.Battlefield.Contains(attacker) {
			t.Errorf("the %s the Medusa blocked survived", tc.name)
		}
	}
}

func TestS82OldB878AislingLeprechaunMakesWhatItFightsGreenForGood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	lep := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Aisling Leprechaun", TypeLine: "Creature — Faerie",
		OracleID: o878Leprechaun, Colors: []string{"G"}, Power: 1, Toughness: 9, Owner: me.ID, Controller: me.ID})
	foe := effectstest.B16Creature(g, opp.ID, "Red Foe", "Creature — Goblin", 1, 9, "R")
	effectstest.Pr7bAttack(t, g, opp.ID, lep)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{foe: lep})
	effectstest.PassPriorityAroundTable(t, g)
	c, _ := g.LookupCardForEffect(foe)
	if !c.HasColor("G") || c.HasColor("R") {
		t.Fatalf("the blocker did not become only green")
	}
	effectstest.AdvanceTo(t, g, game.StepCleanup)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if c, _ := g.LookupCardForEffect(foe); !c.HasColor("G") || c.HasColor("R") {
		t.Error("the colour change did not outlast the turn")
	}
}

func TestS82OldB878AmrouKithkinCantBeBlockedByPowerThreeOrMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	k := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Amrou Kithkin", TypeLine: "Creature — Kithkin",
		OracleID: o878Amrou, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	big := effectstest.B16Creature(g, opp.ID, "Big", "Creature — Ogre", 3, 3, "R")
	small := effectstest.B16Creature(g, opp.ID, "Small", "Creature — Bear", 2, 2, "G")
	effectstest.DeclareAttack(t, g, opp.ID, k)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(big, k); err == nil {
		t.Error("a power 3 creature blocked the Kithkin")
	}
	if err := g.DeclareBlocker(small, k); err != nil {
		t.Errorf("a power 2 creature could not block the Kithkin: %v", err)
	}
}

func TestS82OldB878AkronLegionnaireOnlyLetsArtifactsAndLegionnairesAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	akron := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Akron Legionnaire", TypeLine: "Creature — Giant Soldier",
		OracleID: o878Akron, Power: 8, Toughness: 4, Owner: me.ID, Controller: me.ID})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	golem := effectstest.B12Creature(g, me.ID, "Golem", "Artifact Creature — Golem", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err == nil {
		t.Error("a plain creature attacked under Akron Legionnaire")
	}
	for _, id := range []uuid.UUID{akron, golem} {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Errorf("the Legionnaire or an artifact creature could not attack: %v", err)
		}
	}
	_ = theirs
	// The opponent's creatures are not bound by it.
	g2 := effectstest.NewCatalogGame(t)
	effectstest.PushBattlefieldCardWithTimestamp(g2, game.Card{InstanceID: uuid.New(), Name: "Akron Legionnaire", TypeLine: "Creature — Giant Soldier",
		OracleID: o878Akron, Power: 8, Toughness: 4, Owner: g2.Seats[1].ID, Controller: g2.Seats[1].ID})
	mine := effectstest.B12Creature(g2, g2.Seats[0].ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceTo(t, g2, game.StepDeclareAttackers)
	if err := g2.DeclareAttacker(mine, g2.Seats[1].ID); err != nil {
		t.Errorf("a creature its opponent's Legionnaire does not bind could not attack: %v", err)
	}
}

func TestS82OldB878EnchantedBeingPreventsCombatDamageFromEnchantedCreaturesOnly(t *testing.T) {
	for _, enchanted := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		being := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Enchanted Being", TypeLine: "Creature — Human",
			OracleID: o878Being, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID})
		atk := effectstest.B16Creature(g, me.ID, "Attacker", "Creature — Bear", 3, 3, "G")
		if enchanted {
			aura := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Test Aura", TypeLine: "Enchantment — Aura",
				Owner: me.ID, Controller: me.ID})
			effectstest.BrAttach(t, g, aura, atk)
		}
		effectstest.Pr7bAttack(t, g, opp.ID, atk)
		effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{being: atk})
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.Pr7bDamageStep(t, g)
		effectstest.PassPriorityAroundTable(t, g)
		if got := g.Battlefield.Contains(being); got != enchanted {
			t.Errorf("enchanted attacker=%v: the Being survived = %v, want %v", enchanted, got, enchanted)
		}
	}
}

func TestS82OldB878TheWretchedStealsItsBlockersAtEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	w := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "The Wretched", TypeLine: "Creature — Demon",
		OracleID: o878Wretched, Power: 0, Toughness: 9, Owner: me.ID, Controller: me.ID})
	a := effectstest.B12Creature(g, opp.ID, "Blocker A", "Creature — Bear", 1, 9)
	b := effectstest.B12Creature(g, opp.ID, "Blocker B", "Creature — Bear", 1, 9)
	other := effectstest.B12Creature(g, opp.ID, "Bystander", "Creature — Bear", 1, 9)
	effectstest.Pr7bAttack(t, g, opp.ID, w)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{a: w, b: w})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	owner := func(id uuid.UUID) uuid.UUID { c, _ := g.LookupCardForEffect(id); return c.Controller }
	if owner(a) != me.ID || owner(b) != me.ID {
		t.Errorf("the blockers are controlled by %v and %v, want the Wretched's controller", owner(a), owner(b))
	}
	if owner(other) != opp.ID {
		t.Error("a creature that did not block was taken")
	}
	// They go home once the Wretched leaves.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(w); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(w) {
		t.Fatal("the Wretched is still on the battlefield")
	}
	g.RunStateChecksForTest()
	if owner(a) != opp.ID || owner(b) != opp.ID {
		t.Error("the creatures did not return when the Wretched left")
	}
}

func TestS82OldB878HalfdaneTakesAnotherCreaturesBaseStatsUntilTheEndOfItsNextUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	half := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Halfdane", TypeLine: "Legendary Creature — Shapeshifter",
		OracleID: o878Halfdane, Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	big := effectstest.B12Creature(g, me.ID, "Big", "Creature — Ogre", 6, 7)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PendingChoices) > 0 {
		effectstest.AnswerFirstPickTarget(t, g)
		effectstest.PassPriorityAroundTable(t, g)
	}
	if pw, tg := effectstest.PtOf(t, g, half); pw != 6 || tg != 7 {
		t.Fatalf("Halfdane is %d/%d in the upkeep, want 6/7", pw, tg)
	}
	// The other creature dies, so the next upkeep has no target.
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(big); err != nil {
			t.Fatalf("destroy: %v", err)
		}
	})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	if pw, tg := effectstest.PtOf(t, g, half); pw != 6 || tg != 7 {
		t.Errorf("Halfdane is %d/%d in the main phase, want 6/7 (the base stays)", pw, tg)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if pw, tg := effectstest.PtOf(t, g, half); pw != 6 || tg != 7 {
		t.Errorf("Halfdane is %d/%d during the next upkeep, want 6/7", pw, tg)
	}
	effectstest.AdvanceTo(t, g, game.StepDraw)
	if pw, tg := effectstest.PtOf(t, g, half); pw != 3 || tg != 3 {
		t.Errorf("Halfdane is %d/%d after the next upkeep, want 3/3", pw, tg)
	}
}
