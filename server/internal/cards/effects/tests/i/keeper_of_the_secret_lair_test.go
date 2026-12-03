package testsi

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const keeperOfTheSecretLairOracle = "feae9fea-4a4b-4441-bcee-cdea20e98e1a"

func keeperHandCard(me *game.Player, name, typeLine, cost, setName string) uuid.UUID {
	id := uuid.New()
	var printed *game.PrintedFacts
	if setName != "" {
		printed = &game.PrintedFacts{SetCode: "x", SetName: setName}
	}
	me.Hand.PushTop(game.Card{
		InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Colors: []string{"U"},
		Owner: me.ID, Controller: me.ID, Printed: printed,
	})
	return id
}

// "You may cast Secret Lair spells as though they had flash" and "Secret
// Lair spells you cast cost {1} less": a Secret Lair sorcery costing
// {2}{U} is cast in the upkeep for {U}{U}; the same card from another
// printing is refused there, and a card with no printing is never a
// Secret Lair spell.
func TestKeeperOfTheSecretLairFlashesAndDiscountsSecretLairSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B7Put(g, me.ID, "Keeper of the Secret Lair", "Legendary Creature — Merfolk Rogue", keeperOfTheSecretLairOracle, 2, 1)
	effectstest.AdvanceTo(t, g, game.StepUpkeep)

	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}{U}"); err != nil {
		t.Fatal(err)
	}
	lair := keeperHandCard(me, "Lair Sorcery", "Sorcery", "{2}{U}", "Secret Lair Drop")
	if err := g.CastSpell(me.ID, lair, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a Secret Lair sorcery for {U}{U} in the upkeep was refused: %v", err)
	}
	if !g.Stack.Contains(lair) {
		t.Fatal("the Secret Lair sorcery is not on the stack")
	}
	effectstest.PassPriorityAroundTable(t, g)

	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}{U}{U}"); err != nil {
		t.Fatal(err)
	}
	plain := keeperHandCard(me, "Plain Sorcery", "Sorcery", "{1}{U}", "Unfinity")
	if err := g.CastSpell(me.ID, plain, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a sorcery from another printing was cast in the upkeep")
	}
	bare := keeperHandCard(me, "Bare Sorcery", "Sorcery", "{1}{U}", "")
	if err := g.CastSpell(me.ID, bare, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a card with no printing was cast in the upkeep as a Secret Lair spell")
	}
}

// The discount is for Secret Lair spells only: in the main phase, with
// {U}{U}, a {2}{U} Secret Lair creature is cast and a {2}{U} creature
// from another printing is not.
func TestKeeperOfTheSecretLairDiscountsOnlySecretLairSpells(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B7Put(g, me.ID, "Keeper of the Secret Lair", "Legendary Creature — Merfolk Rogue", keeperOfTheSecretLairOracle, 2, 1)
	effectstest.AdvanceToMain(t, g)

	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}{U}"); err != nil {
		t.Fatal(err)
	}
	plain := keeperHandCard(me, "Plain Bear", "Creature — Bear", "{2}{U}", "Unfinity")
	if err := g.CastSpell(me.ID, plain, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a {2}{U} creature from another printing was cast with {U}{U}")
	}
	lair := keeperHandCard(me, "Lair Bear", "Creature — Bear", "{2}{U}", "Secret Lair Drop")
	if err := g.CastSpell(me.ID, lair, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("a {2}{U} Secret Lair creature with {U}{U}: %v", err)
	}
}

// Without the Keeper, a Secret Lair spell is an ordinary spell: refused
// in the upkeep.
func TestSecretLairSpellsWithoutTheKeeperAreOrdinary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{U}{U}{U}"); err != nil {
		t.Fatal(err)
	}
	lair := keeperHandCard(me, "Lair Sorcery", "Sorcery", "{2}{U}", "Secret Lair Drop")
	if err := g.CastSpell(me.ID, lair, game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a Secret Lair sorcery was cast in the upkeep with no Keeper")
	}
}
