package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 seam while-source-tapped-hold (#5458) — Giant Oyster: a hold for as
// long as it remains tapped, a -1/-1 counter at each of its controller's
// draw steps for as long, and "when this creature leaves the battlefield
// or becomes untapped, remove all -1/-1 counters from the creature"
// (CR 611.2b, CR 603.7a, CR 603.7b, CR 400.7).

const giantOysterOracle = "062b4d84-5ba3-417b-b8e1-65afce7b05e3"

func TestGiantOysterIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(giantOysterOracle)
	if !ok {
		t.Fatal("Giant Oyster is not registered")
	}
	if spec.Name != "Giant Oyster" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func giantOysterMinus(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	return effectstest.LayeredCard(t, g, id).Counters[game.CounterMinusOne]
}

// giantOysterSetUp puts an untapped Oyster under seat 0 and a tapped 4/4
// under seat 1, and resolves the ability on it in seat 0's main phase.
func giantOysterSetUp(t *testing.T) (g *game.Game, oyster, bear uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	oyster = effectstest.PushCatalogPermanent(g, me.ID, "Giant Oyster", "Creature — Oyster", giantOysterOracle, false)
	bear = effectstest.B16Creature(g, opp.ID, "Bear", "Creature — Bear", 4, 4, "G")
	effectstest.TapForTest(t, g, bear)
	effectstest.AdvanceToMain(t, g)
	effectstest.B16Activate(t, g, me.ID, oyster, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)})
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.TappedForTest(t, g, oyster) || effectstest.HoldCount(t, g, bear) != 1 {
		t.Fatalf("after the ability: oyster tapped %v, holds on the bear %d", effectstest.TappedForTest(t, g, oyster), effectstest.HoldCount(t, g, bear))
	}
	return g, oyster, bear
}

// Kept tapped, the Oyster holds the creature and shrinks it once at its
// controller's draw step (not at the other players'); untapped, it removes
// every -1/-1 counter, the counters stop and the creature untaps again.
func TestGiantOysterShrinksWhileTappedAndCleansUpWhenItUntaps(t *testing.T) {
	g, oyster, bear := giantOysterSetUp(t)
	me := g.Seats[0]

	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if !effectstest.TappedForTest(t, g, bear) {
		t.Fatal("the creature untapped while the Oyster stayed tapped")
	}
	choice := effectstest.AdvanceToUntapChoiceOf(t, g, 0)
	if err := g.ResolveUntapChoice(choice.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDraw)
	effectstest.PassPriorityAroundTable(t, g)
	if got := giantOysterMinus(t, g, bear); got != 1 {
		t.Fatalf("after one of your draw steps: %d -1/-1 counters, want 1", got)
	}

	// A second round kept tapped: a second counter, and the other
	// players' draw steps added none.
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	choice = effectstest.AdvanceToUntapChoiceOf(t, g, 0)
	if err := g.ResolveUntapChoice(choice.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDraw)
	effectstest.PassPriorityAroundTable(t, g)
	if got := giantOysterMinus(t, g, bear); got != 2 {
		t.Fatalf("after two of your draw steps: %d -1/-1 counters, want 2", got)
	}

	// Untap the Oyster: the counters come off, none is added at the draw
	// step, and the creature untaps at its controller's next untap step.
	choice = effectstest.AdvanceToUntapChoiceOf(t, g, 0)
	if err := g.ResolveUntapChoice(choice.ID, me.ID, []uuid.UUID{oyster}); err != nil {
		t.Fatalf("accept: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	if got := giantOysterMinus(t, g, bear); got != 0 {
		t.Fatalf("after the Oyster untapped: %d -1/-1 counters, want 0", got)
	}
	effectstest.AdvanceTo(t, g, game.StepDraw)
	effectstest.PassPriorityAroundTable(t, g)
	if got := giantOysterMinus(t, g, bear); got != 0 {
		t.Fatalf("a counter was added after the Oyster untapped: %d", got)
	}
	// Tapping the Oyster again does not revive the draw-step trigger
	// (CR 611.2b).
	effectstest.TapForTest(t, g, oyster)
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if effectstest.TappedForTest(t, g, bear) {
		t.Error("the creature stayed tapped after the Oyster untapped")
	}
	choice = effectstest.AdvanceToUntapChoiceOf(t, g, 0)
	if err := g.ResolveUntapChoice(choice.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.AdvanceTo(t, g, game.StepDraw)
	effectstest.PassPriorityAroundTable(t, g)
	if got := giantOysterMinus(t, g, bear); got != 0 {
		t.Errorf("a re-tapped Oyster revived the counters: %d", got)
	}
}

// The Oyster leaving removes every -1/-1 counter on the creature, one from
// another source included, and ends the hold.
func TestGiantOysterLeavingRemovesAllMinusCounters(t *testing.T) {
	g, oyster, bear := giantOysterSetUp(t)
	me := g.Seats[0]
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardByID(g, bear)
		if c.Counters == nil {
			c.Counters = map[string]int{}
		}
		c.Counters[game.CounterMinusOne] = 1
	})
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, oyster); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := giantOysterMinus(t, g, bear); got != 0 {
		t.Fatalf("after the Oyster left: %d -1/-1 counters, want 0", got)
	}
	effectstest.AdvanceToUpkeepOf(t, g, 1)
	if effectstest.TappedForTest(t, g, bear) {
		t.Error("the creature stayed held after the Oyster left")
	}
}

// "Target tapped creature": an untapped creature is refused.
func TestGiantOysterRefusesAnUntappedTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	oyster := effectstest.PushCatalogPermanent(g, me.ID, "Giant Oyster", "Creature — Oyster", giantOysterOracle, false)
	bear := effectstest.B16Creature(g, opp.ID, "Bear", "Creature — Bear", 4, 4, "G")
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, oyster, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("Giant Oyster targeted an untapped creature")
	}
}
