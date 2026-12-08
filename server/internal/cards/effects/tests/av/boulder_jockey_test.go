package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// boulder_jockey_test.go — S10-15 (#6479): Boulder Jockey's {D}, a land
// drop given up, in its mana cost and in its attack trigger's "you may
// pay {D}".

const boulderJockeyOracleForTest = "e8b11347-69ea-4703-9625-c998b45a198a"

func boulderJockeyCast(t *testing.T, g *game.Game) error {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: "Boulder Jockey", TypeLine: "Creature — Goblin", ManaCost: "{2}{R}{D}",
		Colors: []string{"R"}, Power: 4, Toughness: 4, OracleID: boulderJockeyOracleForTest, Owner: me.ID, Controller: me.ID,
	})
	effectstest.AdvanceToMain(t, g)
	effectstest.AddPool(t, g, me.ID, "{C}{C}{R}")
	return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
}

func boulderJockeyPlayedALand(g *game.Game, player uuid.UUID) {
	g.WithWriteLock(func() {
		if g.LandsPlayedThisTurn == nil {
			g.LandsPlayedThisTurn = map[uuid.UUID]int{}
		}
		g.LandsPlayedThisTurn[player]++
	})
}

func boulderJockeyBoulders(g *game.Game, controller uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Boulder" && c.Controller == controller {
			out = append(out, c)
		}
	}
	return out
}

// The cast gives up the caster's land drop, and is refused once it is gone.
func TestBoulderJockeyCastGivesUpALandDrop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if err := boulderJockeyCast(t, g); err != nil {
		t.Fatalf("CastSpell with a land drop left: %v", err)
	}
	if n := g.LandDropsRemainingFor(me.ID); n != 0 {
		t.Fatalf("land drops left %d, want 0 after paying {D}", n)
	}
	if n := g.LandsPlayedThisTurnFor(me.ID); n != 0 {
		t.Errorf("giving up a land drop counted as a land played (%d)", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := boulderJockeyCast(t, g); err == nil {
		t.Fatal("a second Boulder Jockey was cast with no land drop left to give up")
	}
}

// A land already played leaves no drop to give up.
func TestBoulderJockeyCastRefusedAfterTheLandDrop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	boulderJockeyPlayedALand(g, me.ID)
	if err := boulderJockeyCast(t, g); err == nil {
		t.Fatal("Boulder Jockey was cast after the turn's land drop was used")
	}
	if effectstest.PoolSize(g, me.ID) != 3 {
		t.Errorf("the refused cast spent mana: %d left, want 3", effectstest.PoolSize(g, me.ID))
	}
}

// Paying {D} on attack makes a tapped and attacking 3/3 Boulder, which is
// sacrificed at the beginning of the next end step.
func TestBoulderJockeyAttackPaysForABoulder(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	jockey := effectstest.B12Push(g, me.ID, "Boulder Jockey", "Creature — Goblin", boulderJockeyOracleForTest, 4, 4)
	effectstest.DeclareAttack(t, g, opp.ID, jockey)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("no {D} prompt with a land drop left")
	}
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	// Four seats: its controller names what it attacks, the Jockey's
	// defender offered first.
	effectstest.AnswerAttackSplit(t, g, me, 0)
	b := boulderJockeyBoulders(g, me.ID)
	if len(b) != 1 {
		t.Fatalf("boulders %+v, want one", b)
	}
	if !b[0].Tapped || b[0].AttackingTarget != opp.ID || b[0].Power != 3 || b[0].Toughness != 3 {
		t.Errorf("the Boulder is %+v, want a tapped 3/3 attacking %s", b[0], opp.Name)
	}
	if n := g.LandDropsRemainingFor(me.ID); n != 0 {
		t.Errorf("land drops left %d, want 0", n)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if b := boulderJockeyBoulders(g, me.ID); len(b) != 0 {
		t.Errorf("the Boulder was not sacrificed at the end step: %+v", b)
	}
}

// With no land drop left there is nothing to pay {D} with, so nobody is
// asked and no Boulder is made; declining makes none either.
func TestBoulderJockeyAttackWithoutALandDrop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	jockey := effectstest.B12Push(g, me.ID, "Boulder Jockey", "Creature — Goblin", boulderJockeyOracleForTest, 4, 4)
	effectstest.AdvanceToMain(t, g)
	boulderJockeyPlayedALand(g, me.ID)
	effectstest.DeclareAttack(t, g, opp.ID, jockey)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("a {D} prompt with no land drop left")
	}
	if b := boulderJockeyBoulders(g, me.ID); len(b) != 0 {
		t.Fatalf("a Boulder without paying {D}: %+v", b)
	}

	g2 := effectstest.NewCatalogGame(t)
	me = g2.Seats[g2.Turn.ActiveSeat]
	opp = g2.Seats[(g2.Turn.ActiveSeat+1)%len(g2.Seats)]
	jockey = effectstest.B12Push(g2, me.ID, "Boulder Jockey", "Creature — Goblin", boulderJockeyOracleForTest, 4, 4)
	effectstest.DeclareAttack(t, g2, opp.ID, jockey)
	effectstest.PassPriorityAroundTable(t, g2)
	effectstest.AnswerPayUnless(t, g2, me.ID, false)
	if b := boulderJockeyBoulders(g2, me.ID); len(b) != 0 {
		t.Fatalf("a Boulder after declining: %+v", b)
	}
	if n := g2.LandDropsRemainingFor(me.ID); n != 1 {
		t.Errorf("declining gave up a land drop: %d left", n)
	}
}
