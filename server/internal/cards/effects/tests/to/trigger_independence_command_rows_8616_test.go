package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_command_rows_8616_test.go — #8616: Salinae's copy
// of The Noble Serpent asked beside Arixmethes' slumber counter, because
// the copy's first-upkeep row triggers from the command zone, which the
// trigger-order check refused as a row it couldn't read. A token is never
// in the command zone, so the row can't trigger for the copy.

// t8616SettleLegends is t8616Settle that also answers the legend rule,
// keeping the first permanent offered.
func t8616SettleLegends(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			case game.PendingChoicePickTarget:
				err = g.ResolvePickTargets(c.ID, c.Chooser, nil)
			case game.PendingChoiceLegendRule:
				err = g.ResolveLegendRule(c.ID, c.Chooser, c.PickTargetCards[0])
			default:
				t.Fatalf("a %q prompt this test cannot answer", c.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

const t8616NobleSerpentOracle = "71112e61-a9af-47a9-9798-5bace5b2886c"

func TestSalinaesCopyOfACommandZoneRowBesideArixmethesDoesNotAsk(t *testing.T) {
	g, _, arix := t8616SalinaeAndArixmethes(t, 4)
	t61CastCreature(t, g, "The Noble Serpent", "Legendary Creature — Serpent Noble", t8616NobleSerpentOracle)
	if ch := t8616SettleLegends(t, g); ch != nil {
		t.Fatalf("Salinae's copy of The Noble Serpent beside Arixmethes asked: %q", ch.TriggerOrderWhy)
	}
	// The copy and the card are both legendary: one of them is kept.
	if cards, tokens := t8616Named(g, "The Noble Serpent"); cards+tokens != 1 {
		t.Errorf("%d The Noble Serpent and %d copies, want one of them after the legend rule", cards, tokens)
	}
	if got := effectstest.CardByID(g, arix).Counters["slumber"]; got != 3 {
		t.Errorf("%d slumber counters, want 3", got)
	}
}
