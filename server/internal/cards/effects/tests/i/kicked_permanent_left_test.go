package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 400.7d, 608.2h: an enters trigger that asks whether its creature was
// kicked or bargained gets the same answer when the creature is destroyed with
// the trigger on the stack.

const (
	kickLeftStormcaller = "675de007-a71e-4036-8204-140c67871b7f"
	kickLeftThroneguard = "f46f8959-6c99-4801-87a7-ec18d391e802"
	kickLeftRevivalist  = "77c58418-f08d-4324-87dd-4c4c86f32a03"
)

// kickLeftEnterThenDie casts the creature with its optional costs, lets it
// enter, answers its trigger's target if there is one, and destroys it with
// the trigger still on the stack.
func kickLeftEnterThenDie(t *testing.T, g *game.Game, name, oracle string, optional []int, sacrifice []uuid.UUID, target uuid.UUID) {
	t.Helper()
	id, err := effectstest.CastWithOptionalCosts(t, g, name, "Creature — Elemental", oracle, nil, optional, sacrifice)
	if err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	for i := 0; i < 8 && !g.Battlefield.Contains(id); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	me := g.Seats[g.Turn.ActiveSeat]
	if target != uuid.Nil {
		effectstest.AnswerTriggerTargets(t, g, me.ID, target)
	}
	if len(g.StackMeta) != 1 {
		t.Fatalf("%d objects on the stack, want the enters trigger", len(g.StackMeta))
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(id); err != nil {
			t.Fatalf("destroy %s: %v", name, err)
		}
	})
	if g.Battlefield.Contains(id) {
		t.Fatalf("%s is still on the battlefield", name)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestWolfbriarElementalMakesItsWolvesAfterItDied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	kickLeftEnterThenDie(t, g, "Wolfbriar Elemental", effectstest.WolfbriarOracle, []int{0, 0}, nil, uuid.Nil)
	wolves := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Wolf" {
			wolves++
		}
	}
	if wolves != 2 {
		t.Errorf("%d Wolves, want 2: it was kicked twice", wolves)
	}
}

func TestSeaGateStormcallerKickedStillCopiesTwiceAfterItDied(t *testing.T) {
	for _, tc := range []struct {
		kicks []int
		want  int
	}{{nil, 2}, {[]int{0}, 3}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		kickLeftEnterThenDie(t, g, "Sea Gate Stormcaller", kickLeftStormcaller, tc.kicks, nil, uuid.Nil)
		id := effectstest.HandCardFull(me, "Small Spell", "Instant", "{U}", "", []string{"U"})
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast the small spell: %v", err)
		}
		most := 0
		for i := 0; i < 24 && !effectstest.StackFullyEmpty(g); i++ {
			n := 0
			for _, c := range g.Stack.Cards {
				if c.Name == "Small Spell" {
					n++
				}
			}
			most = max(most, n)
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
		if most != tc.want {
			t.Errorf("kicked %v: %d Small Spells on the stack, want %d with the original", tc.kicks, most, tc.want)
		}
	}
}

func TestTalionsThroneguardBargainedStillTaxesTheCardAfterItDied(t *testing.T) {
	for _, bargained := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		ogre := effectstest.B27Push(g, opp.ID, "Ogre", "Creature — Ogre", "", "{3}{R}", 3, 3, "R")
		var costs []int
		var fodder []uuid.UUID
		if bargained {
			costs, fodder = []int{0}, []uuid.UUID{effectstest.B12Permanent(g, me.ID, "Treasure", "Token Artifact — Treasure")}
		}
		kickLeftEnterThenDie(t, g, "Talion's Throneguard", kickLeftThroneguard, costs, fodder, ogre)
		if !opp.Hand.Contains(ogre) {
			t.Fatal("the Ogre was not returned to its owner's hand")
		}
		c, _ := g.LookupCardForEffect(ogre)
		if taxed := len(game.SelfCostModifiersFor(c)) == 1; taxed != bargained {
			t.Errorf("bargained=%v: the Ogre costs more = %v", bargained, taxed)
		}
	}
}

func TestDunbarrowRevivalistBargainedStillReturnsACreatureCardAfterItDied(t *testing.T) {
	for _, bargained := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		var costs []int
		var fodder []uuid.UUID
		if bargained {
			costs, fodder = []int{0}, []uuid.UUID{effectstest.B12Permanent(g, me.ID, "Food", "Token Artifact — Food")}
		}
		kickLeftEnterThenDie(t, g, "Dunbarrow Revivalist", kickLeftRevivalist, costs, fodder, uuid.Nil)
		if asked := effectstest.LatestChooseCardsFor(g, me.ID) != nil; asked != bargained {
			t.Errorf("bargained=%v: asked for a creature card to return = %v", bargained, asked)
		}
	}
}
