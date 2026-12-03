package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// madlands_test.go — #5465: madness on a land.

const oracleMadlands = "f6521057-432a-4ff7-a400-3bb8d3275c27"

// madlandsDiscard puts Madlands in `p`'s hand, makes them discard it to an
// effect, and resolves the madness trigger up to its question.
func madlandsDiscard(t *testing.T, g *game.Game, p *game.Player) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: "Madlands", TypeLine: "Land", OracleID: oracleMadlands, Owner: p.ID, Controller: p.ID})
		g.QueueDiscardChoiceForEffect(game.DiscardPrompt{Player: p.ID, N: 1})
	})
	effectstest.AnswerDiscard(t, g, p.ID, id)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func madlandsWhere(g *game.Game, p *game.Player, id uuid.UUID) string {
	switch {
	case effectstest.FindBattlefieldCardByID(g, id) != nil:
		return "battlefield"
	case p.Graveyard.Contains(id):
		return "graveyard"
	case g.Exile.Contains(id):
		return "exile"
	case p.Hand.Contains(id):
		return "hand"
	}
	return "?"
}

// TestMadlandsPlayedThroughMadness — on its owner's turn with a land play
// left, accepting plays it: tapped, and the land play is spent.
func TestMadlandsPlayedThroughMadness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	drops := g.LandDropsRemainingFor(me.ID)
	id := madlandsDiscard(t, g, me)
	if where := madlandsWhere(g, me, id); where != "exile" {
		t.Fatalf("Madlands is in %s before the answer, want exile", where)
	}
	effectstest.AnswerMayCastPrompt(t, g, me.ID, true)
	c := effectstest.FindBattlefieldCardByID(g, id)
	if c == nil {
		t.Fatalf("Madlands is in %s, want the battlefield", madlandsWhere(g, me, id))
	}
	if !c.Tapped {
		t.Error("Madlands entered untapped")
	}
	if got := g.LandDropsRemainingFor(me.ID); got != drops-1 {
		t.Errorf("land plays left %d, want %d: the madness play is a land play", got, drops-1)
	}
}

// TestMadlandsDeclinedGoesToTheGraveyard — "or put it into your
// graveyard".
func TestMadlandsDeclinedGoesToTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := madlandsDiscard(t, g, me)
	effectstest.AnswerMayCastPrompt(t, g, me.ID, false)
	if where := madlandsWhere(g, me, id); where != "graveyard" {
		t.Fatalf("declined, Madlands is in %s, want the graveyard", where)
	}
}

// TestMadlandsWithNoLandPlayOrNotYourTurnGoesToTheGraveyard — with no land
// play left, or on another player's turn, it can't be played and goes to
// the graveyard without a question.
func TestMadlandsWithNoLandPlayOrNotYourTurnGoesToTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	for g.LandDropsRemainingFor(me.ID) > 0 {
		land := uuid.New()
		me.Hand.PushTop(game.Card{InstanceID: land, Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID})
		if err := g.CastSpell(me.ID, land, game.CastSpellParams{}); err != nil {
			t.Fatalf("play a Forest: %v", err)
		}
	}
	id := madlandsDiscard(t, g, me)
	if effectstest.CountMayCastPrompts(g) != 0 {
		t.Fatal("asked to play a land with no land play left")
	}
	if where := madlandsWhere(g, me, id); where != "graveyard" {
		t.Fatalf("with no land play, Madlands is in %s, want the graveyard", where)
	}

	g2 := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g2)
	opp := g2.Seats[(g2.Turn.ActiveSeat+1)%len(g2.Seats)]
	id2 := madlandsDiscard(t, g2, opp)
	if effectstest.CountMayCastPrompts(g2) != 0 {
		t.Fatal("asked to play a land on another player's turn")
	}
	if where := madlandsWhere(g2, opp, id2); where != "graveyard" {
		t.Fatalf("on another turn, Madlands is in %s, want the graveyard", where)
	}
}
