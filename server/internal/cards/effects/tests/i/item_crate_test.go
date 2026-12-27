package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// item_crate_test.go — S82 seam S8-36 (#6479): Item Crate's four tokens,
// defined only by its own text, each made tapped at random and each with
// its one ability working.

const itemCrateOracle = "9c56d72a-b9aa-4b9f-86e9-2d32c60add5e"

func TestItemCrateMakesEachOfItsFourTokensAndEachWorks(t *testing.T) {
	spec, ok := effects.Lookup(itemCrateOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	for _, n := range []string{"Banana", "Shell", "Star", "Best Shell"} {
		if effects.SelfDefinedTokens[n] != itemCrateOracle {
			t.Errorf("%s is not recorded as defined by Item Crate", n)
		}
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]

	made := map[string]uuid.UUID{}
	for i := 0; i < 200 && len(made) < 4; i++ {
		crate := effectstest.PushCatalogPermanent(g, me.ID, "Item Crate", "Artifact", itemCrateOracle, false)
		effectstest.FillPool(me, 1)
		if err := g.ActivateCatalogAbility(me.ID, crate, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		for _, c := range g.Battlefield.Cards {
			if c.IsToken() && c.Controller == me.ID {
				if _, seen := made[c.Name]; !seen {
					if !c.Tapped || len(c.Colors) != 0 {
						t.Errorf("%s entered untapped or coloured: %+v", c.Name, c)
					}
					made[c.Name] = c.InstanceID
				}
			}
		}
	}
	if len(made) != 4 {
		t.Fatalf("made %v after 200 crates, want all four", made)
	}
	untap := func(id uuid.UUID) {
		g.WithWriteLock(func() {
			if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil {
				c.Tapped = false
			}
		})
	}

	// Banana: {R} or {G}, and 2 life.
	untap(made["Banana"])
	life := effectstest.LifeOf(g, me.ID)
	effectstest.ActivateManaFor(t, g, me.ID, made["Banana"], 0, game.ManaAbilityParams{Colors: []string{"G"}})
	if effectstest.PoolCount(me, "G") < 1 || effectstest.LifeOf(g, me.ID) != life+2 || effects.OnBattlefield(g, made["Banana"]) {
		t.Errorf("Banana: G=%d life %d (was %d), on battlefield %v", effectstest.PoolCount(me, "G"), effectstest.LifeOf(g, me.ID), life, effects.OnBattlefield(g, made["Banana"]))
	}

	// Shell: 2 damage to any target.
	untap(made["Shell"])
	oppLife := effectstest.LifeOf(g, opp.ID)
	if err := g.ActivateCatalogAbility(me.ID, made["Shell"], 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("Shell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := oppLife - effectstest.LifeOf(g, opp.ID); got != 2 {
		t.Errorf("Shell dealt %d, want 2", got)
	}

	// Star: deathtouch and indestructible.
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	big := effectstest.PushVanillaCreature(g, opp.ID, "Big", 5, 5)
	untap(made["Star"])
	if err := g.ActivateCatalogAbility(me.ID, made["Star"], 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("Star: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, bear, "deathtouch") || !effectstest.HasEffectiveKeyword(t, g, bear, "indestructible") {
		t.Error("Star's creature lacks deathtouch or indestructible")
	}

	// Best Shell: only the creature with the greatest power is a target.
	untap(made["Best Shell"])
	if err := g.ActivateCatalogAbility(me.ID, made["Best Shell"], 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Fatal("Best Shell targeted a creature without the greatest power")
	}
	if err := g.ActivateCatalogAbility(me.ID, made["Best Shell"], 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: big}}}); err != nil {
		t.Fatalf("Best Shell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, big) {
		t.Error("Best Shell did not destroy the creature with the greatest power")
	}
}
