package testsru

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	gap7F076Cuisine = "af36a560-e573-457c-9f6d-857e8b2c0b51"
	gap7F076Dragon  = "4bfaa867-ed9b-477d-9787-0ff884fb906b"
)

func TestGap7F076EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap7F076Cuisine: "The Master of Cuisine",
		gap7F076Dragon:  "The Powerful Dragon",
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

func TestGap7F076CuisineMakesAFoodWhenItAttacks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	chef := effectstest.PushCatalogPermanent(g, me.ID, "The Master of Cuisine", "Legendary Creature — Human Chef", gap7F076Cuisine, false)
	effectstest.Pr7bAttack(t, g, opp.ID, chef)
	if got := effectstest.B27CountNamed(g, me.ID, "Food"); got != 1 {
		t.Fatalf("%d Foods after attacking, want 1", got)
	}
}

// gap7F076SacrificeAFood sacrifices a Food under me and answers the mode.
func gap7F076SacrificeAFood(t *testing.T, g *game.Game, me *game.Player, mode int) {
	t.Helper()
	food := effectstest.PushCatalogPermanent(g, me.ID, "Food", "Token Artifact — Food", "", false)
	g.WithWriteLock(func() {
		if err := g.SacrificePermanentForEffect(food); err != nil {
			t.Fatalf("sacrifice: %v", err)
		}
	})
	g.RunStateChecksForTest()
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceModePick, me.ID)
	if pick == nil {
		t.Fatalf("no mode prompt: %+v", g.PendingChoices)
	}
	if err := g.ResolveModePick(pick.ID, me.ID, []int{mode}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
}

func TestGap7F076CuisineGelatoGivesHasteAndTrample(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "The Master of Cuisine", "Legendary Creature — Human Chef", gap7F076Cuisine, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	gap7F076SacrificeAFood(t, g, me, 0)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		effectstest.PickCard(t, g, me.ID, bear)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, kw := range []string{"haste", "trample"} {
		if !effectstest.EffectiveAbilitiesContain(t, g, bear, kw) {
			t.Errorf("the target has no %s", kw)
		}
	}
}

func TestGap7F076CuisinePizzaTapsAndPastaScries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "The Master of Cuisine", "Legendary Creature — Human Chef", gap7F076Cuisine, false)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	gap7F076SacrificeAFood(t, g, me, 2)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		effectstest.PickCard(t, g, me.ID, theirs)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AssertTapped(t, g, true, theirs)

	// Pasta: scry 1 prompts the controller about the top card.
	effectstest.SeedCheapLibrary(g, me, 3)
	gap7F076SacrificeAFood(t, g, me, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceScry, me.ID) == nil {
		t.Errorf("no scry prompt after Pasta: %+v", g.PendingChoices)
	}
}

func TestGap7F076DragonExilesTheTopCardWhenCountersArePutOnYourCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushCatalogPermanent(g, me.ID, "The Powerful Dragon", "Legendary Creature — Dragon", gap7F076Dragon, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.SeedCheapLibrary(g, me, 4)
	// A counter on an opponent's creature does nothing.
	effectstest.PutCounters(t, g, theirs, game.CounterPlusOne, 1)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.Exile.Size(); got != 0 {
		t.Fatalf("%d cards exiled for a counter on their creature, want 0", got)
	}
	effectstest.PutCounters(t, g, bear, game.CounterPlusOne, 2)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := g.Exile.Size(); got != 1 {
		t.Fatalf("%d cards exiled after counters on my creature, want 1", got)
	}
	if got := me.Library.Size(); got != 3 {
		t.Errorf("library %d, want 3", got)
	}
}
