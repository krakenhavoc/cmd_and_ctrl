package testss82v

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam8_09_grand_goatnapper_test.go — The Grand Goatnapper (S82 seam S8-09,
// #6479).

const s809GoatnapperOracle = "267608ee-13d4-42cd-9ad3-670b51faa6bd"

func TestS809GrandGoatnapperGivesYourSpellsAffinityForGoats(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.PushCatalogPermanent(g, me.ID, "The Grand Goatnapper", "Legendary Creature — Goblin Rogue", s809GoatnapperOracle, false)
	effectstest.B12Creature(g, me.ID, "Goat A", "Creature — Goat", 0, 1)
	effectstest.B12Creature(g, me.ID, "Goat B", "Creature — Goat", 0, 1)
	effectstest.B12Creature(g, opp.ID, "Their Goat", "Creature — Goat", 0, 1)
	rock := effectstest.AvB1Hand(me, game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{3}"})
	effectstest.FloatMana(t, g, me, "{C}")
	if err := g.CastSpell(me.ID, rock, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("{3} less two for your two Goats: %v", err)
	}
	if len(me.ManaPool) != 0 {
		t.Errorf("pool %+v after the cast: an opponent's Goat counted", me.ManaPool)
	}
}

func TestS809GrandGoatnapperMakesAGoatAndConjuresGoatnap(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	gn := effectstest.PushCatalogPermanent(g, me.ID, "The Grand Goatnapper", "Legendary Creature — Goblin Rogue", s809GoatnapperOracle, false)
	goat := effectstest.B12Creature(g, opp.ID, "Their Goat", "Creature — Goat", 0, 1)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	ref := func(id ...game.TargetRef) []game.TargetRef { return id }
	if err := g.ActivateCatalogAbility(me.ID, gn, 0, game.ActivateAbilityParams{Strict: true, Targets: ref(game.TargetRef{Kind: game.TargetCard, ID: goat})}); err == nil {
		t.Fatal("targeted a Goat")
	}
	if err := g.ActivateCatalogAbility(me.ID, gn, 0, game.ActivateAbilityParams{Strict: true, Targets: ref(game.TargetRef{Kind: game.TargetCard, ID: gn})}); err == nil {
		t.Fatal("targeted itself")
	}
	hand := me.Hand.Size()
	if err := g.ActivateCatalogAbility(me.ID, gn, 0, game.ActivateAbilityParams{Strict: true, Targets: ref(game.TargetRef{Kind: game.TargetCard, ID: bear})}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.B21SettleStack(t, g)
	if c := effectstest.LayeredCard(t, g, bear); !c.HasSubtype("Goat") || !c.HasSubtype("Bear") {
		t.Errorf("the creature's types are %q, want a Bear and a Goat", c.TypeLine)
	}
	if me.Hand.Size() != hand+1 {
		t.Fatalf("hand %d, want %d (Goatnap conjured)", me.Hand.Size(), hand+1)
	}
	if top, _ := me.Hand.Top(); top.Name != "Goatnap" {
		t.Errorf("conjured %q, want Goatnap", top.Name)
	}
}

func TestS809GrandGoatnapperActivatesOnlyAsASorcery(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	gn := effectstest.PushCatalogPermanent(g, me.ID, "The Grand Goatnapper", "Legendary Creature — Goblin Rogue", s809GoatnapperOracle, false)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AvB1Hand(me, game.Card{Name: "Rock", TypeLine: "Artifact", ManaCost: "{0}"})
	effectstest.AdvanceToStepInTurn(t, g, game.StepEnd)
	if err := g.ActivateCatalogAbility(me.ID, gn, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Error("activated outside a main phase")
	}
}
