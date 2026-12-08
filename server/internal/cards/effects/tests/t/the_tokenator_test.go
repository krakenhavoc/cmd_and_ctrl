package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_tokenator_test.go — S82 seam S9-01 (#6479): The Tokenator's attack
// gives two token counters, then a creature token whose colours, creature
// type and power/toughness split of those counters are chosen as it is
// created.

const tokenatorOracle = "d862b479-49a2-4b5e-96b8-f3c514b22b0b"

func TestTheTokenatorMakesAChosenTokenSizedByTokenCounters(t *testing.T) {
	spec, ok := effects.Lookup(tokenatorOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	tok := effectstest.PushCatalogPermanent(g, me.ID, "The Tokenator", "Legendary Creature — Human Advisor", tokenatorOracle, false)
	effectstest.DeclareAttack(t, g, opp.ID, tok)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Counters["token"]; got != 2 {
		t.Fatalf("%d token counters, want 2", got)
	}
	effectstest.AnswerColor(t, g, me.ID, "WU")
	effectstest.AnswerCreatureType(t, g, me.ID, "Bird")
	c := effectstest.PayAmountPrompt(g, me.ID)
	if c == nil {
		t.Fatal("no power prompt")
	}
	if err := g.ResolvePayAmount(c.ID, me.ID, 3); err == nil {
		t.Fatal("a power of 3 was taken with two token counters")
	}
	if err := g.ResolvePayAmount(c.ID, me.ID, 1); err != nil {
		t.Fatalf("power 1: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	var made []game.Card
	for _, card := range g.Battlefield.Cards {
		if card.IsToken() && card.Controller == me.ID && card.Name == "Bird" {
			made = append(made, card)
		}
	}
	if len(made) != 1 {
		t.Fatalf("%d Bird tokens, want 1", len(made))
	}
	b := made[0]
	if p, tough := effectstest.PtOf(t, g, b.InstanceID); p != 1 || tough != 1 {
		t.Errorf("the token is %d/%d, want 1/1", p, tough)
	}
	if !b.IsCreature() || !b.HasSubtype("Bird") || !b.HasColor("W") || !b.HasColor("U") || len(b.Colors) != 2 {
		t.Errorf("the token is %+v, want a white and blue Bird creature", b)
	}
	// The other players got nothing.
	if got := opp.Counters["token"]; got != 0 {
		t.Errorf("the opponent has %d token counters", got)
	}
}
