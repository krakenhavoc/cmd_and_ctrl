package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #6530: Agent of Treachery under Panharmonicon triggers twice, and
// each instance chooses its own target as it is put on the stack
// (CR 603.3d), so the controller is asked twice and may steal two
// different permanents.
//
// Yarok, the Desecrated doubles the same ETB trigger through the same
// CR 603.2d path, so it is checked the same way.
func TestDoubledAgentOfTreacheryAsksForEachInstancesTarget(t *testing.T) {
	for _, d := range []struct{ name, typeLine, oracle string }{
		{"Panharmonicon", "Artifact", "76678885-3674-443d-b9a2-2a460cf6aac0"},
		{"Yarok, the Desecrated", "Legendary Creature — Elemental Horror", "95b53836-18aa-451a-992d-2a111deeeab2"},
	} {
		t.Run(d.name, func(t *testing.T) {
			testDoubledAgentOfTreachery(t, d.name, d.typeLine, d.oracle)
		})
	}
}

func testDoubledAgentOfTreachery(t *testing.T, name, typeLine, oracle string) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, oracle, false)
	a := effectstest.B12Creature(g, opp.ID, "first steal", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, opp.ID, "second steal", "Creature — Bear", 3, 3)
	agent := effectstest.CastCatalogSpell(t, g, "Agent of Treachery", "Creature — Human Rogue", "4cd82c7a-86df-4d29-b578-c009208c0d4b", nil)
	effectstest.PassPriorityAroundTable(t, g)
	answered := 0
	for _, want := range []uuid.UUID{a, b} {
		var prompt *game.PendingChoice
		for _, ch := range g.PendingChoices {
			if ch.Kind == game.PendingChoicePickTarget && ch.Source == agent {
				prompt = ch
				break
			}
		}
		if prompt == nil {
			var kinds []game.PendingChoiceKind
			for _, ch := range g.PendingChoices {
				kinds = append(kinds, ch.Kind)
			}
			t.Fatalf("after %d answers: no target prompt for the next Agent instance (pending %v)", answered, kinds)
		}
		if err := g.ResolvePickTargets(prompt.ID, me.ID, []game.TargetRef{{Kind: game.TargetCard, ID: want}}); err != nil {
			t.Fatal(err)
		}
		answered++
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{a, b} {
		if effectstest.ControllerOf(t, g, id) != me.ID {
			t.Fatalf("permanent %v not stolen", id)
		}
	}
}
