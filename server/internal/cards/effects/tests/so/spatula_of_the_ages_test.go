package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const spatulaOfTheAgesOracle = "6cb8a17e-3707-48ec-ae0c-d66cf912b9cd"

func spatulaHandCard(me *game.Player, name, typeLine string, printed *game.PrintedFacts) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{7}",
		Power: 7, Toughness: 7, Owner: me.ID, Controller: me.ID, Printed: printed,
	})
	return id
}

// "{4}, {T}, Sacrifice this artifact: You may put a silver-bordered or
// acorn permanent card from your hand onto the battlefield." The prompt
// offers the silver-bordered and the acorn permanent cards only: not a
// black-bordered one, not a card with no printing, not a silver-bordered
// instant. The Spatula is sacrificed as a cost.
func TestSpatulaOfTheAgesPutsASilverBorderedOrAcornPermanent(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	spatula := effectstest.PushCatalogPermanent(g, me.ID, "Spatula of the Ages", "Artifact", spatulaOfTheAgesOracle, false)
	silver := spatulaHandCard(me, "Silver Wurm", "Creature — Wurm", &game.PrintedFacts{BorderColor: "silver"})
	acorn := spatulaHandCard(me, "Acorn Shrine", "Enchantment", &game.PrintedFacts{BorderColor: "black", SecurityStamp: "acorn"})
	black := spatulaHandCard(me, "Black Wurm", "Creature — Wurm", &game.PrintedFacts{BorderColor: "black", SecurityStamp: "oval"})
	bare := spatulaHandCard(me, "Bare Wurm", "Creature — Wurm", nil)
	silverInstant := spatulaHandCard(me, "Silver Bolt", "Instant", &game.PrintedFacts{BorderColor: "silver"})

	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C", "C", "C", "C")
	effectstest.B16Activate(t, g, me.ID, spatula, 0, game.ActivateAbilityParams{})
	if g.Battlefield.Contains(spatula) {
		t.Error("the Spatula is sacrificed as a cost")
	}
	c := effectstest.LatestChooseCardsFor(g, me.ID)
	if c == nil {
		t.Fatal("the put-from-hand prompt opens")
	}
	if !effectstest.HasID(c.ChooseCards, silver) || !effectstest.HasID(c.ChooseCards, acorn) {
		t.Error("the silver-bordered and the acorn permanent cards are offered")
	}
	for _, id := range []uuid.UUID{black, bare, silverInstant} {
		if effectstest.HasID(c.ChooseCards, id) {
			t.Errorf("%v is offered; only silver-bordered or acorn permanent cards are", id)
		}
	}
	if c.ChooseMin != 0 {
		t.Error("\"you may put\": declining is a legal answer")
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{acorn}); err != nil {
		t.Fatalf("ResolveChooseCards: %v", err)
	}
	if !g.Battlefield.Contains(acorn) || me.Hand.Contains(acorn) {
		t.Error("the acorn card arrives on the battlefield")
	}
	if !me.Hand.Contains(silver) {
		t.Error("only the one chosen card is put")
	}
}

// The ability costs {4}: three mana cannot activate it.
func TestSpatulaOfTheAgesNeedsFourMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	spatula := effectstest.PushCatalogPermanent(g, me.ID, "Spatula of the Ages", "Artifact", spatulaOfTheAgesOracle, false)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, spatula, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the Spatula was activated with three mana")
	}
	if !g.Battlefield.Contains(spatula) {
		t.Error("a refused activation sacrificed the Spatula")
	}
}
