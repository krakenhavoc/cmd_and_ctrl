package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_moraug_8721_test.go — #8721: Moraug, Fury of Akoum's
// landfall adds a combat after this main phase with an untap bound to
// it. It had no footprint (effects.AddPhases declared none), so it asked
// beside every other landfall trigger.

// t8721Landfall plays a Forest beside the named cards in my main phase,
// settles the stack, and returns the first order prompt, with the
// turn plan's length and the delayed-trigger count before the land.
func t8721Landfall(t *testing.T, names ...string) (g *game.Game, ch *game.PendingChoice, plan, delayed int) {
	t.Helper()
	g, _, _ = t8709Board(t, names...)
	plan, delayed = len(g.TurnPlan), len(g.DelayedTriggers)
	effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", effectstest.OracleByName("Forest"))
	return g, t8721Settle(t, g), plan, delayed
}

// t8721Settle is t8709Settle that also answers a mana colour pick (Lotus
// Cobra's "one mana of any color") with green.
func t8721Settle(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 16; i++ {
		for len(g.PendingChoices) > 0 && g.PendingChoices[0].Kind == game.PendingChoiceMana {
			c := g.PendingChoices[0]
			if err := g.ResolveManaChoice(c.ID, c.Chooser, "G"); err != nil {
				t.Fatalf("picking a colour: %v", err)
			}
		}
		if len(g.PendingChoices) > 0 && g.PendingChoices[0].Kind == game.PendingChoiceTriggerOrder && first == nil {
			cp := *g.PendingChoices[0]
			first = &cp
		}
		if len(g.PendingChoices) == 0 && effectstest.StackFullyEmpty(g) {
			return first
		}
		if len(g.PendingChoices) > 0 && g.PendingChoices[0].Kind != game.PendingChoiceMana {
			if ch := t8709Settle(t, g); first == nil {
				first = ch
			}
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

func TestMoraugBesideOtherLandfallDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, other := range []string{"Tireless Tracker", "Lotus Cobra", "Tatyova, Benthic Druid", "Moraug, Fury of Akoum"} {
		t.Run(other, func(t *testing.T) {
			g, ch, plan, delayed := t8721Landfall(t, "Moraug, Fury of Akoum", other)
			if ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			moraugs := 1
			if other == "Moraug, Fury of Akoum" {
				moraugs = 2
			}
			// Each Moraug trigger adds a combat (beginning, declare
			// attackers, declare blockers, damage, end) and an untap
			// bound to it.
			if got := len(g.DelayedTriggers) - delayed; got != moraugs {
				t.Errorf("%d delayed triggers queued, want %d untaps", got, moraugs)
			}
			for _, dt := range g.DelayedTriggers[delayed:] {
				if dt.OnPhaseID == 0 {
					t.Errorf("the untap %q is bound to no added combat", dt.Label)
				}
			}
			if len(g.TurnPlan) <= plan {
				t.Errorf("the turn plan has %d steps, %d before: no combat was added", len(g.TurnPlan), plan)
			}
		})
	}
}
