package testsp

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// planes_seam5_d_dining_car_test.go — The Dining Car (Doctor Who, #5473,
// S82 GAP5 seams group D).

var seam5DiningCar = effectstest.PlaneFixture{Oracle: "7099883d-0a4b-47ae-bff8-a96efa7a3a9a", Name: "The Dining Car", TypeLine: "Plane — Spacecraft"}

func TestSeam5DiningCarIsRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, seam5DiningCar)
}

func seam5FoodOf(t *testing.T, g *game.Game, p uuid.UUID) uuid.UUID {
	t.Helper()
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p && c.IsToken() && c.Name == "Food" {
			return c.InstanceID
		}
	}
	t.Fatalf("player %v has no Food", p)
	return uuid.Nil
}

func TestSeam5DiningCarGivesEachPlayerAFoodWhenYouPlaneswalkToIt(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5DiningCar)
	effectstest.AdvanceToMain(t, g)
	planeswalkToPlane(t, g, seam5DiningCar.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if n, _ := effectstest.CountTokensNamed(g, p.ID, "Food"); n != 1 {
			t.Errorf("seat %d has %d Foods, want 1", p.Seat, n)
		}
	}
}

// seam5AnswerOwnPick answers the open "choose your own permanents" prompt
// of `chooser` with `pick`, after checking the candidates are `want`.
func seam5AnswerOwnPick(t *testing.T, g *game.Game, chooser uuid.UUID, want []uuid.UUID, pick uuid.UUID) {
	t.Helper()
	var c *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, pc := range g.PendingChoices {
			if pc != nil && pc.Kind == game.PendingChoiceOwnPermanents && pc.Chooser == chooser {
				c = pc
			}
		}
	})
	if c == nil {
		t.Fatal("no sacrifice prompt")
	}
	got := slices.Clone(c.ChooseCards)
	slices.SortFunc(got, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	want = slices.Clone(want)
	slices.SortFunc(want, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	if !slices.Equal(got, want) {
		t.Errorf("sacrifice candidates %v, want %v (the least toughness only)", got, want)
	}
	if err := g.ResolveOwnPermanents(c.ID, chooser, []uuid.UUID{pick}); err != nil {
		t.Fatalf("ResolveOwnPermanents: %v", err)
	}
}

func TestSeam5DiningCarSixtySixSecondsSacrificesTheLeastToughnessThenInvestigates(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5DiningCar)
	effectstest.AdvanceToMain(t, g)
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	small := effectstest.B12Creature(g, next.ID, "Small", "Creature — Bear", 3, 1)
	tied := effectstest.B12Creature(g, next.ID, "Tied", "Creature — Bear", 1, 1)
	big := effectstest.B12Creature(g, next.ID, "Big", "Creature — Bear", 1, 4)
	if up := effectstest.ToNextUpkeep(t, g); up.ID != next.ID {
		t.Fatalf("the upkeep is %v's, want the next player's", up.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	seam5AnswerOwnPick(t, g, next.ID, []uuid.UUID{small, tied}, small)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(small) {
		t.Error("the chosen creature was not sacrificed")
	}
	if !g.Battlefield.Contains(tied) || !g.Battlefield.Contains(big) {
		t.Error("a creature that was not chosen left the battlefield")
	}
	if n, _ := effectstest.CountTokensNamed(g, next.ID, "Clue"); n != 1 {
		t.Errorf("%d Clues, want 1", n)
	}
}

func TestSeam5DiningCarSixtySixSecondsInvestigatesWithNoCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5DiningCar)
	effectstest.AdvanceToMain(t, g)
	next := effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if n, _ := effectstest.CountTokensNamed(g, next.ID, "Clue"); n != 1 {
		t.Errorf("%d Clues with no creature to sacrifice, want 1", n)
	}
}

func TestSeam5DiningCarChaosMakesYourArtifactTokensAbilitiesCostTwoLess(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, seam5DiningCar)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	planeswalkToPlane(t, g, seam5DiningCar.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	food := seam5FoodOf(t, g, me.ID)
	theirFood := seam5FoodOf(t, g, opp.ID)

	if err := g.ActivateCatalogAbility(me.ID, food, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a Food's ability was activated with no mana before chaos")
	}
	rollBlank(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(me.ID, food, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a Food's ability was activated with no mana after a blank")
	}
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, food, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("the Food's {2} should be gone after chaos: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d", me.Life, life+3)
	}
	// Only "you": an opponent's Food still costs {2}.
	if err := g.ActivateCatalogAbility(opp.ID, theirFood, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("an opponent's Food was discounted too")
	}
	// A token made later this turn is discounted too, even with the plane
	// planeswalked away from.
	g.WithWriteLock(func() {
		if err := g.PlaneswalkForEffect(me.ID); err != nil {
			t.Fatalf("PlaneswalkForEffect: %v", err)
		}
		if err := g.InvestigateForEffect(me.ID, uuid.Nil, 1); err != nil {
			t.Fatalf("InvestigateForEffect: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	var clue uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Clue" {
			clue = c.InstanceID
		}
	}
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, clue, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("the Clue's {2} should be gone this turn: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}

	// Next turn the discount is over.
	effectstest.ToNextUpkeep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(opp.ID, theirFood, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("a Food was activated free on a later turn")
	}
}
