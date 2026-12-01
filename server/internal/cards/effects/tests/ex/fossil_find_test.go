package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// fossil_find_test.go — Fossil Find (#5591, S82 #5458): "Return a card at
// random from your graveyard to your hand, then reorder your graveyard as
// you choose."

const fossilFindOracle = "97b97728-bfe6-483a-a323-c758f41ff9dc"

func TestFossilFindIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(fossilFindOracle)
	if !ok {
		t.Fatal("Fossil Find is not registered")
	}
	if spec.Name != "Fossil Find" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %v, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func fossilFindPile(p *game.Player, n int) []uuid.UUID {
	var ids []uuid.UUID
	for i := 0; i < n; i++ {
		c := game.Card{InstanceID: uuid.New(), Name: "Old Card", TypeLine: "Creature — Bear", Owner: p.ID, Controller: p.ID}
		p.Graveyard.PushTop(c)
		ids = append(ids, c.InstanceID)
	}
	return ids
}

func graveyardOrderChoiceFor(g *game.Game, who uuid.UUID) *game.PendingChoice {
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceGraveyardOrder && c.Chooser == who {
			return c
		}
	}
	return nil
}

func TestFossilFindReturnsOneAtRandomThenAsksForTheOrder(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pile := fossilFindPile(me, 4)
	spell := effectstest.CastCatalogSpell(t, g, "Fossil Find", "Sorcery", fossilFindOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)

	returned := 0
	var left []uuid.UUID
	for _, id := range pile {
		if me.Hand.Contains(id) {
			returned++
		} else {
			left = append(left, id)
		}
	}
	if returned != 1 {
		t.Fatalf("%d graveyard cards returned to hand, want exactly 1", returned)
	}
	c := graveyardOrderChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no graveyard_order prompt")
	}
	if len(c.ScryCards) != 3 {
		t.Fatalf("prompt over %d cards, want the 3 left", len(c.ScryCards))
	}
	for _, id := range c.ScryCards {
		if id == spell {
			t.Error("Fossil Find itself is in the pile it orders (it is still resolving)")
		}
	}
	// Put the old bottom card on top.
	answer := []uuid.UUID{left[0], left[2], left[1]}
	if err := g.ResolveGraveyardOrder(c.ID, me.ID, answer); err != nil {
		t.Fatalf("ResolveGraveyardOrder: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	gy := me.Graveyard.Cards
	// Fossil Find lands on top once it has finished resolving (CR 608.2n).
	if gy[len(gy)-1].InstanceID != spell {
		t.Error("Fossil Find is not the top card after resolving")
	}
	if gy[len(gy)-2].InstanceID != left[0] || gy[len(gy)-3].InstanceID != left[2] || gy[len(gy)-4].InstanceID != left[1] {
		t.Error("the graveyard is not in the chosen order")
	}
}

func TestFossilFindRefusesAnOrderThatDropsACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	fossilFindPile(me, 3)
	effectstest.CastCatalogSpell(t, g, "Fossil Find", "Sorcery", fossilFindOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := graveyardOrderChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no graveyard_order prompt")
	}
	if err := g.ResolveGraveyardOrder(c.ID, me.ID, c.ScryCards[:1]); err == nil {
		t.Fatal("an order naming one of two cards was accepted")
	}
	if graveyardOrderChoiceFor(g, me.ID) == nil {
		t.Error("the refused answer consumed the prompt")
	}
}

func TestFossilFindWithAnEmptyGraveyardDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	hand := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Fossil Find", "Sorcery", fossilFindOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if graveyardOrderChoiceFor(g, me.ID) != nil {
		t.Error("asked to order an empty graveyard")
	}
	if me.Hand.Size() != hand {
		t.Errorf("hand %d, want %d (Fossil Find cast, nothing returned)", me.Hand.Size(), hand)
	}
}
