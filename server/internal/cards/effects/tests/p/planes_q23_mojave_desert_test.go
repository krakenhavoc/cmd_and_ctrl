package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

var q23Mojave = effectstest.PlaneFixture{Oracle: "8c30e40a-6224-49a3-842c-662036d88e87", Name: "Mojave Desert", TypeLine: "Plane — Las Vegas"}

func q23Land(g *game.Game, owner uuid.UUID, name, typeLine string) uuid.UUID {
	id := uuid.New()
	g.Battlefield.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: owner, Controller: owner})
	return id
}

func q23Snakes(g *game.Game, controller uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.Name == "Snake" {
			n++
		}
	}
	return n
}

// Planeswalking here: each player searches. The planar controller takes a
// Desert and a Forest (both enter tapped) and gets a Snake; a player who
// takes nothing gets none.
func TestMojaveDesertSearchesAndADesertMakesASnake(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, q23Mojave)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	desert := effectstest.PushLibraryCard(me, game.Card{InstanceID: uuid.New(), Name: "Sandy Flat", TypeLine: "Land — Desert", Owner: me.ID, Controller: me.ID})
	forest := effectstest.PushLibraryCard(me, game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
	planeswalkToPlane(t, g, q23Mojave.Oracle)
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		if p.ID == me.ID {
			effectstest.AnswerSearchByID(t, g, p.ID, desert, forest)
		} else {
			effectstest.AnswerSearchFailToFind(t, g, p.ID)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{desert, forest} {
		if !g.Battlefield.Contains(id) || !effectstest.TappedOnBattlefield(t, g, id) {
			t.Fatalf("%v enters the battlefield tapped", id)
		}
	}
	if n := q23Snakes(g, me.ID); n != 1 {
		t.Errorf("%d Snakes for the player who found a Desert, want 1", n)
	}
	for _, p := range g.Seats {
		if p.ID != me.ID && q23Snakes(g, p.ID) != 0 {
			t.Errorf("a player who found no Desert got a Snake")
		}
	}
}

// Chaos: X is 1 plus the nonbasic land types among the lands of the player
// for whom chaos ensues. My roll with a Desert, a Gate and a Forest makes
// three Snakes; chaos an opponent's effect made, with their one Cave,
// makes two, both for the planar controller.
func TestMojaveDesertChaosCountsThatPlayersNonbasicLandTypes(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, q23Mojave)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if _, ok := effectstest.FaceUpPlane(g, q23Mojave.Oracle); !ok {
		planeswalkToPlane(t, g, q23Mojave.Oracle)
		effectstest.PassPriorityAroundTable(t, g)
		for _, p := range g.Seats {
			effectstest.AnswerSearchFailToFind(t, g, p.ID)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	before := q23Snakes(g, me.ID)
	q23Land(g, me.ID, "Sandy Flat", "Land — Desert")
	q23Land(g, me.ID, "Big Gate", "Land — Gate")
	q23Land(g, me.ID, "Forest", "Basic Land — Forest")
	q23Land(g, opp.ID, "Dark Cave", "Land — Cave")
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := q23Snakes(g, me.ID) - before; got != 3 {
		t.Fatalf("my chaos made %d Snakes, want 1+2", got)
	}
	before = q23Snakes(g, me.ID)
	g.WithWriteLock(func() { g.ChaosEnsuesForEffect(opp.ID, uuid.Nil) })
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := q23Snakes(g, me.ID) - before; got != 2 {
		t.Fatalf("the opponent's chaos made %d Snakes, want 1+1 for the planar controller", got)
	}
	if q23Snakes(g, opp.ID) != 0 {
		t.Error("the Snakes are the planar controller's")
	}
}
