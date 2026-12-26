package teststo

import (
	"github.com/google/uuid"

	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_exalted_trig60_test.go — trig60, ADR 0018's
// thirty-ninth amendment: exalted's "that creature gets +1/+1 until end
// of turn" declares a footprint (FootprintPumpObject), so a lone attack
// beside another attack trigger the check can read goes on with no
// prompt. Before, every such batch asked "The game can't yet compare
// Akrasan Squire's trigger with the others".

const (
	trig60AkrasanSquire = "2b8ef83b-1a1d-4299-ab69-e9e296bb224d"
	trig60Krenko        = "e8065e1d-e937-4b56-8011-78f0d07328a0"
)

func TestExaltedDeclaresAPumpOfItsAttacker(t *testing.T) {
	if fp := game.KeyedBodyFootprint("exalted/pump"); len(fp) != 1 || fp[0].Kind != game.FootprintPumpObject || fp[0].N != 1 {
		t.Fatalf("exalted's body declares %+v, want one +1/+1 on the attacker", fp)
	}
}

// A Bear attacks alone under two Akrasan Squires and Hellrider: two
// exalted pumps on the Bear and Hellrider's ping of the defender, the
// same in every order.
func TestExaltedBesideHellriderDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B21Push(g, me.ID, "Akrasan Squire", "Creature — Human Soldier", trig60AkrasanSquire, 1, 1)
	effectstest.B21Push(g, me.ID, "Akrasan Squire", "Creature — Human Soldier", trig60AkrasanSquire, 1, 1)
	effectstest.B21Push(g, me.ID, "Hellrider", "Creature — Devil", i7754Hellrider, 3, 3)
	bear := effectstest.B21Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	theirLife := opp.Life
	declareAt(t, g, map[uuid.UUID]uuid.UUID{bear: opp.ID})
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("a trigger-order prompt opened: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if opp.Life != theirLife-1 {
		t.Errorf("the defender is at %d, want %d", opp.Life, theirLife-1)
	}
	if p := effectstest.EffectivePower(t, g, bear); p != 4 {
		t.Errorf("the Bear has power %d, want 4 with two exalted", p)
	}
}

// Where the order shows, it still asks: Krenko attacking alone counts
// his power, which exalted raises.
func TestExaltedBesideKrenkoStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B21Push(g, me.ID, "Akrasan Squire", "Creature — Human Soldier", trig60AkrasanSquire, 1, 1)
	krenko := effectstest.B21Push(g, me.ID, "Krenko, Tin Street Kingpin", "Legendary Creature — Goblin Warrior", trig60Krenko, 1, 2)
	declareAt(t, g, map[uuid.UUID]uuid.UUID{krenko: opp.ID})
	if c := effectstest.TriggerOrderPrompt(g); c == nil {
		t.Fatal("exalted beside Krenko's count of his power must ask")
	}
}
