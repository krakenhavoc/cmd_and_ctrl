package testst

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_value_knight_test.go — S82 seam S10-18 (#6479): The Value Knight makes
// Syr Acha as it enters; the token's ability gains 3 life and doubles its
// controller's draws until end of turn after the token is gone; every card
// drawn puts a +1/+1 counter on the Knight.

const valueKnightOracle = "30e1cddd-686a-437d-96ac-1bcb8f22f74c"

func valueKnightSyrAcha(t *testing.T, g *game.Game) game.Card {
	t.Helper()
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Syr Acha" && c.IsToken() {
			return c
		}
	}
	t.Fatal("no Syr Acha token")
	return game.Card{}
}

func TestTheValueKnightSyrAchaDoublesDrawsUntilEndOfTurn(t *testing.T) {
	spec, ok := effects.Lookup(valueKnightOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec: %+v", spec)
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.StockLibraryFor(g, me, 20)
	effectstest.StockLibraryFor(g, opp, 20)
	knight := effectstest.CastCatalogSpell(t, g, "The Value Knight", "Legendary Creature — Human Knight", valueKnightOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	acha := valueKnightSyrAcha(t, g)
	if acha.Controller != me.ID || acha.Power != 1 || acha.Toughness != 1 || !acha.HasColor("R") || len(acha.Colors) != 1 ||
		!acha.IsArtifact() || !acha.IsCreature() || !acha.HasSubtype("Food") || !acha.HasSubtype("Knight") || !acha.HasSupertype("Legendary") {
		t.Fatalf("Syr Acha is %+v, want a 1/1 legendary red artifact creature Food Knight token", acha)
	}
	// Tapping is a cost: Syr Acha must not be summoning sick to activate.
	effectstest.Unsick(g, acha.InstanceID)
	if err := g.ActivateCatalogAbility(me.ID, acha.InstanceID, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("Syr Acha's ability was activated without {2}")
	}
	effectstest.Acrb1AddMana(t, g, me.ID, "{C}{C}")
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, acha.InstanceID, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("Syr Acha: %v", err)
	}
	if g.Battlefield.Contains(acha.InstanceID) {
		t.Fatal("Syr Acha was not sacrificed as a cost")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d → %d, want +3", life, me.Life)
	}
	hand, theirs := me.Hand.Size(), opp.Hand.Size()
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 1) })
	g.WithWriteLock(func() { _ = g.DrawNForEffect(opp.ID, 1) })
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("a draw drew %d, want 2", got)
	}
	if got := opp.Hand.Size() - theirs; got != 1 {
		t.Errorf("an opponent's draw drew %d, want 1", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOf(t, g, knight); got != 2 {
		t.Errorf("The Value Knight has %d +1/+1 counters, want 2 (one per card drawn)", got)
	}
}

// The Knight's counter is per card: drawing three puts three on it, and an
// opponent's draw puts none.
func TestTheValueKnightCountsEachCardYouDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.StockLibraryFor(g, me, 10)
	effectstest.StockLibraryFor(g, opp, 10)
	knight := effectstest.PushCatalogPermanent(g, me.ID, "The Value Knight", "Legendary Creature — Human Knight", valueKnightOracle, false)
	g.WithWriteLock(func() { _ = g.DrawNForEffect(opp.ID, 1) })
	g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 3) })
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOf(t, g, knight); got != 3 {
		t.Errorf("The Value Knight has %d +1/+1 counters, want 3", got)
	}
}
