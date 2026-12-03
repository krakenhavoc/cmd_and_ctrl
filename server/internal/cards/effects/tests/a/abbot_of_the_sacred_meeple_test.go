package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
)

const abbotOfTheSacredMeepleOracle = "9f318608-da70-438c-823a-a03b89d8c4ac"

// A game of Magic has no Monk Track and no production phases, so the Abbot
// is a 2/2 Human Monk that does nothing else, through a whole turn cycle.
func TestAbbotOfTheSacredMeepleIsATwoTwoThatNeverDoesAnythingElse(t *testing.T) {
	spec, ok := effects.Lookup(abbotOfTheSacredMeepleOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Abbot of the Sacred Meeple: %+v", spec)
	}
	if len(spec.Triggered) != 0 || len(spec.Activated) != 0 || len(spec.Static) != 0 || len(spec.Replacements) != 0 {
		t.Fatal("a board-game ability was declared as a Magic ability")
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	effectstest.B06AddMana(me, "W", "W")
	id := effectstest.CastAndResolveCreature(t, g, "Abbot of the Sacred Meeple", "Creature — Human Monk", abbotOfTheSacredMeepleOracle)
	c, on := effectstest.BattlefieldCard(g, id)
	if !on || !c.IsCreature() || !c.HasSubtype("Monk") {
		t.Fatalf("the Abbot is not a Monk creature on the battlefield (on %v)", on)
	}
	effectstest.PassTurnsTo(t, g, 1)
	effectstest.PassTurnsTo(t, g, 0)
	if g.Stack.Size() != 0 {
		t.Errorf("something went on the stack over a turn cycle: %d items", g.Stack.Size())
	}
	if _, on := effectstest.BattlefieldCard(g, id); !on {
		t.Error("the Abbot left the battlefield")
	}
}
