package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

// luminous_broodmoth_zero_toughness_10142_test.go — #10142: in arena
// seed 13810102 Luminous Broodmoth returned a 0/0 Hangarback Walker
// forever. A 0/0 that comes back with the flying counter dies with
// flying, so CR 603.10a's look-back stops the Broodmoth after one return.
// The arena game was different: an opponent's Archetype of Imagination
// ("Creatures your opponents control lose flying and can't have or gain
// flying") took the counter's flying away, so the Walker died without
// flying and the Broodmoth rightly triggered again. That is a mandatory
// loop, which CR 104.4b makes a draw; the last test pins it.

const (
	lbBroodmothOracle  = "28c7c816-07e7-42fb-923c-bf149ba28b38"
	lbHangarbackOracle = "dde55256-5259-44e7-a267-fca45a7f0d04"
)

func TestLuminousBroodmothReturnsAZeroToughnessCreatureOnlyOnce10142(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Luminous Broodmoth", "Creature — Insect", lbBroodmothOracle, 3, 4)
	zero := effectstest.TdCreature(g, me.ID, "Zero", 0, 0)
	effectstest.KillCreature(t, g, me.ID, zero)
	// Before the fix the return loops and this fails after 32 passes.
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(zero) {
		t.Fatal("the 0/0 is still on the battlefield")
	}
	if !me.Graveyard.Contains(zero) {
		t.Error("the 0/0 is not in its owner's graveyard")
	}
}

func TestLuminousBroodmothReturnsAnXZeroHangarbackWalkerOnlyOnce10142(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "Luminous Broodmoth", "Creature — Insect", lbBroodmothOracle, 3, 4)
	walker := effectstest.B12Push(g, me.ID, "Hangarback Walker", "Artifact Creature — Construct", lbHangarbackOracle, 0, 0)
	effectstest.KillCreature(t, g, me.ID, walker)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(walker) {
		t.Fatal("the 0/0 Walker is still on the battlefield")
	}
	if !me.Graveyard.Contains(walker) {
		t.Error("the Walker is not in its owner's graveyard")
	}
}

const lbArchetypeOracle = "a5458de0-0f61-49a3-a013-d90f92559809"

// An opponent's Archetype of Imagination: the creature cannot have
// flying, so it dies without flying every time and the Broodmoth keeps
// returning it (CR 603.10a). Nobody can stop it, so the loop breaker
// ends the game as a draw (CR 104.4b) instead of letting it run.
func TestLuminousBroodmothLoopUnderAnOpponentsArchetypeIsADraw10142(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Luminous Broodmoth", "Creature — Insect", lbBroodmothOracle, 3, 4)
	effectstest.B12Push(g, opp.ID, "Archetype of Imagination", "Enchantment Creature — Human Wizard", lbArchetypeOracle, 3, 2)
	zero := effectstest.TdCreature(g, me.ID, "Zero", 0, 0)
	effectstest.KillCreature(t, g, me.ID, zero)
	for i := 0; i < 400 && g.State == game.StateActive && !effectstest.StackFullyEmpty(g); i++ {
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	if g.State == game.StateActive {
		t.Fatal("the loop was still running after 400 passes")
	}
	if g.Outcome == nil || g.Outcome.Kind != game.OutcomeDraw || g.Outcome.Cause != game.OutcomeCauseMandatoryLoop {
		t.Fatalf("outcome = %+v, want a mandatory-loop draw", g.Outcome)
	}
}
