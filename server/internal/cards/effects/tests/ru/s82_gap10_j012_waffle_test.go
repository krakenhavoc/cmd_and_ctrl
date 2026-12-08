package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap10_j012_waffle_test.go — S82 GAP10 batch j012 (seam S10-11, owner
// answer Q24 (a)): The Waffle Restaurant in play. Its deck rule is tested in
// internal/deck (TestWaffleRestaurantDeckRule).

const j012Waffle = "a9b72adf-61a4-41ea-85b3-b92f243ca545"

func TestJ012WaffleRestaurantIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(j012Waffle)
	if !ok {
		t.Fatal("The Waffle Restaurant is not in the catalog")
	}
	if spec.Name != "The Waffle Restaurant" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 || !spec.LandCommander {
		t.Errorf("name %q, completeness %v, caveats %v, land commander %v", spec.Name, spec.Completeness, spec.Caveats, spec.LandCommander)
	}
}

func j012Seed(t *testing.T, foods int) (*game.Game, *game.Player, *game.Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	waffle := effectstest.SeedPermanentWithOracle(g, me.ID, "The Waffle Restaurant", "Legendary Land", j012Waffle)
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for range foods {
			before := map[uuid.UUID]bool{}
			for _, c := range g.Battlefield.Cards {
				before[c.InstanceID] = true
			}
			if err := g.CreateTokenForEffect(me.ID, effects.FoodToken(), 1); err != nil {
				t.Fatalf("create Food: %v", err)
			}
			for _, c := range g.Battlefield.Cards {
				if !before[c.InstanceID] {
					ids = append(ids, c.InstanceID)
				}
			}
		}
	})
	effectstest.SeedLibrary(me, "A", "B", "C", "D")
	return g, me, opp, waffle, ids
}

func j012Controller(g *game.Game, id uuid.UUID) uuid.UUID {
	c, _ := g.LookupCardForEffect(id)
	return c.Controller
}

// "{3}, {T}: Target opponent gains control of any number of Foods you
// control. You draw that many cards and create that many Treasure tokens."
func TestJ012WaffleRestaurantGivesChosenFoodsAndDrawsAndMakesTreasuresForEach(t *testing.T) {
	g, me, opp, waffle, foods := j012Seed(t, 3)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	hand := effectstest.HandSize(me)
	if err := g.ActivateCatalogAbility(me.ID, waffle, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityUntilChoice(t, g)
	prompt := effectstest.ChooseCardsPrompt(t, g)
	if prompt.Chooser != me.ID || len(prompt.ChooseCards) != 3 {
		t.Fatalf("prompt for %v over %d cards, want me over my 3 Foods", prompt.Chooser, len(prompt.ChooseCards))
	}
	if err := g.ResolveChooseCards(prompt.ID, me.ID, foods[:2]); err != nil {
		t.Fatalf("choose: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if j012Controller(g, foods[0]) != opp.ID || j012Controller(g, foods[1]) != opp.ID || j012Controller(g, foods[2]) != me.ID {
		t.Error("control of the Foods: want the two chosen given, the third kept")
	}
	if got := effectstest.HandSize(me) - hand; got != 2 {
		t.Errorf("drew %d cards, want 2", got)
	}
	if n := effectstest.CountTreasuresControlledBy(g, me.ID); n != 2 {
		t.Errorf("%d Treasures, want 2", n)
	}
	// For good: still the opponent's on a later turn.
	effectstest.AdvanceToUpkeepOfSeat(t, g, (me.Seat+1)%len(g.Seats))
	if j012Controller(g, foods[0]) != opp.ID {
		t.Error("the Food came back")
	}
}

func TestJ012WaffleRestaurantChoosingNoFoodsDoesNothing(t *testing.T) {
	g, me, opp, waffle, _ := j012Seed(t, 1)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	hand := effectstest.HandSize(me)
	if err := g.ActivateCatalogAbility(me.ID, waffle, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityUntilChoice(t, g)
	prompt := effectstest.ChooseCardsPrompt(t, g)
	if err := g.ResolveChooseCards(prompt.ID, me.ID, nil); err != nil {
		t.Fatalf("choose none: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HandSize(me) != hand || effectstest.CountTreasuresControlledBy(g, me.ID) != 0 {
		t.Error("choosing no Foods drew or made Treasures")
	}
}

func TestJ012WaffleRestaurantRefusesWithoutThreeManaOrAnOpponentTarget(t *testing.T) {
	g, me, opp, waffle, _ := j012Seed(t, 1)
	if err := g.ActivateCatalogAbility(me.ID, waffle, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err == nil {
		t.Error("activated with no mana")
	}
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.ActivateCatalogAbility(me.ID, waffle, 0, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Error("activated targeting its controller")
	}
}
