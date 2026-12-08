package testscm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// commander_ninjutsu_monet_test.go — S82 seam S9-01 (#6479): Monet's
// four self-defined Turtles with training; cast, they enter untapped and
// not attacking; ninjutsu'd, they enter tapped and attacking.

const monetOracle = "29690252-2136-4990-af75-8393eaff72cb"

func monetTurtles(g *game.Game, who uuid.UUID) []game.Card {
	var out []game.Card
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Turtle" && c.IsToken() && c.Controller == who {
			out = append(out, c)
		}
	}
	return out
}

func monetCard(owner uuid.UUID) game.Card {
	return game.Card{InstanceID: uuid.New(), Name: "Monet, Sensei of the Sewers", TypeLine: "Legendary Creature — Rat Ninja Mutant",
		ManaCost: "{5}{B}{G}", OracleID: monetOracle, Power: 4, Toughness: 4, Owner: owner, Controller: owner}
}

func TestMonetCastMakesFourUntappedTurtlesWithTraining(t *testing.T) {
	spec, ok := effects.Lookup(monetOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Monet, Sensei of the Sewers", "Legendary Creature — Rat Ninja Mutant", monetOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	turtles := monetTurtles(g, me.ID)
	if len(turtles) != 4 {
		t.Fatalf("%d Turtles, want 4", len(turtles))
	}
	for _, c := range turtles {
		if c.Tapped || c.AttackingTarget != uuid.Nil || c.Power != 1 || c.Toughness != 1 || !c.HasColor("G") || len(c.Colors) != 1 ||
			!c.HasSubtype("Turtle") || !effectstest.HasEffectiveKeyword(t, g, c.InstanceID, "training") {
			t.Errorf("a Turtle is %+v", c)
		}
	}
}

func TestMonetNinjutsudMakesTurtlesTappedAndAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.B12Creature(g, me.ID, "Sneaky Rat", "Creature — Rat", 1, 1)
	card := monetCard(me.ID)
	me.Hand.PushTop(card)
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{B}{G}"); err != nil {
		t.Fatalf("AddManaForEffect: %v", err)
	}
	if err := g.ActivateCatalogAbility(me.ID, card.InstanceID, 0, game.ActivateAbilityParams{
		ReturnIDs: []uuid.UUID{attacker},
	}); err != nil {
		t.Fatalf("fixed commander ninjutsu from the hand: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassAndSettleAttackSplit(t, g, me.ID)
	monet, ok := g.LookupCardForEffect(card.InstanceID)
	if !ok || monet.AttackingTarget != opp.ID {
		t.Fatalf("Monet is not attacking the opponent (%v)", ok)
	}
	turtles := monetTurtles(g, me.ID)
	if len(turtles) != 4 {
		t.Fatalf("%d Turtles, want 4", len(turtles))
	}
	for _, c := range turtles {
		if !c.Tapped || c.AttackingTarget == uuid.Nil {
			t.Errorf("a Turtle is tapped %v attacking %v, want tapped and attacking", c.Tapped, c.AttackingTarget)
		}
		if c.AttackingTarget != opp.ID {
			t.Errorf("a Turtle attacks %v; the settle sends them all at what Monet attacks (%v)", c.AttackingTarget, opp.ID)
		}
	}
}

func TestMonetPutOntoTheBattlefieldOtherwiseIsNotNinjutsud(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.EnterFromHand(t, g, me.ID, "Monet, Sensei of the Sewers", "Legendary Creature — Rat Ninja Mutant", monetOracle)
	effectstest.PassPriorityAroundTable(t, g)
	turtles := monetTurtles(g, me.ID)
	if len(turtles) != 4 {
		t.Fatalf("%d Turtles, want 4", len(turtles))
	}
	for _, c := range turtles {
		if c.Tapped || c.AttackingTarget != uuid.Nil {
			t.Errorf("a Turtle entered tapped %v attacking %v without ninjutsu", c.Tapped, c.AttackingTarget)
		}
	}
}
