package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// second_city_test.go — S82 seam S9-01 (#6479): Second City's coloured
// mana pays only for its controller's second spell of the turn, and
// spending it makes a self-defined Deep Dish Pizza.

const secondCityOracle = "ee164c25-aab0-4568-9be7-1c26fb401ccd"

func secondCityBear(t *testing.T, g *game.Game, p *game.Player) uuid.UUID {
	t.Helper()
	id := uuid.New()
	effectstest.D5681Spell(g, p, id, "Bear", "Creature — Bear", "{G}", "")
	return id
}

func TestSecondCityManaPaysOnlyForYourSecondSpellAndMakesAPizza(t *testing.T) {
	spec, ok := effects.Lookup(secondCityOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	city := effectstest.PushCatalogPermanent(g, me.ID, "Second City", "Land — Town", secondCityOracle, false)
	effectstest.ActivateManaFor(t, g, me.ID, city, 1, game.ManaAbilityParams{Colors: []string{"G"}})

	first := secondCityBear(t, g, me)
	if err := g.CastSpell(me.ID, first, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("Second City's mana paid for the first spell of the turn")
	}
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{G}"); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, first, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("first spell with ordinary mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := me.ManaPool.Total(); n != 1 {
		t.Fatalf("pool %d after the first spell, want Second City's 1 left", n)
	}

	second := secondCityBear(t, g, me)
	if err := g.CastSpell(me.ID, second, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("second spell with Second City's mana: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var pizza game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Deep Dish Pizza" && c.IsToken() {
			pizza = c
		}
	}
	if pizza.InstanceID == uuid.Nil || pizza.Controller != me.ID || !pizza.IsArtifact() || !pizza.HasSubtype("Food") || len(pizza.Colors) != 0 {
		t.Fatalf("the Pizza is %+v", pizza)
	}

	life, hand := me.Life, effectstest.HandSize(me)
	effectstest.FillPool(me, 3)
	if err := g.ActivateCatalogAbility(me.ID, pizza.InstanceID, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("Pizza: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 || effectstest.HandSize(me) != hand+1 {
		t.Errorf("after the Pizza: life %d (was %d), hand %d (was %d); want +3 and +1", me.Life, life, effectstest.HandSize(me), hand)
	}
}

func TestSecondCityManaCantPayForTheThirdSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	city := effectstest.PushCatalogPermanent(g, me.ID, "Second City", "Land — Town", secondCityOracle, false)
	for i := 0; i < 2; i++ {
		if err := g.AddManaForEffect(me.ID, uuid.Nil, "{G}"); err != nil {
			t.Fatal(err)
		}
		id := secondCityBear(t, g, me)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true}); err != nil {
			t.Fatalf("spell %d: %v", i+1, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	effectstest.ActivateManaFor(t, g, me.ID, city, 1, game.ManaAbilityParams{Colors: []string{"G"}})
	third := secondCityBear(t, g, me)
	if err := g.CastSpell(me.ID, third, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("Second City's mana paid for the third spell of the turn")
	}
}
