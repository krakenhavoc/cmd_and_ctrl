package testsex

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// footprint_conformance_dies_returns_8284_test.go — #8284: undying's,
// persist's and oildying's return declare their footprint in the
// engine's keyed-body table (game/trigger_independence.go). Each body's
// real item, made by the engine as the creature dies, is resolved on a
// board beside an opponent's creature, and the test fails on anything it
// changes or emits outside what the trigger-order check reads off the
// declaration.

func TestDiesReturnFootprintsDoOnlyWhatTheyDeclare(t *testing.T) {
	for _, c := range []struct {
		keyword, body, counter string
	}{
		{game.KeywordUndying, "undying/return", game.CounterPlusOne},
		{game.KeywordPersist, "persist/return", game.CounterMinusOne},
		{game.KeywordOildying, "oildying/return", "oil"},
	} {
		t.Run(c.keyword, func(t *testing.T) {
			steps := game.KeyedBodyFootprint(c.body)
			if len(steps) == 0 {
				t.Fatalf("%q declares no footprint", c.body)
			}
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			id := effectstest.PushDiesKeywordCreature(g, me.ID, "Returner", 3, 3, c.keyword)
			effectstest.PushVanillaCreature(g, opp.ID, "Bystander", 2, 2)
			effectstest.KillCreature(t, g, me.ID, id)
			var item *game.StackItem
			for _, it := range g.StackMeta {
				if it != nil && it.Body == c.body {
					item = it
				}
			}
			if item == nil {
				t.Fatalf("no %q item on the stack", c.body)
			}
			resolveWithinDeclaration(t, g, item, steps)
			back, ok := effectstest.BattlefieldCard(g, id)
			if !ok || back.Counters[c.counter] != 1 {
				t.Fatalf("the card is not back with one %s counter: %+v (on battlefield %v)", c.counter, back.Counters, ok)
			}
		})
	}
}
