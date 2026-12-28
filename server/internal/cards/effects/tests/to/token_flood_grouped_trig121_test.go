package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// token_flood_grouped_trig121_test.go — #9309 (trig121). The flood's
// prompt was suggested in harvest order (Warden, Tremors, Crusade,
// Raptor, Warden, …), so the grouped order list showed one row per
// trigger. The suggestion now keeps each kind's copies together.

func TestTokenFloodSuggestionIsOneRunPerKindAndResolvesEachOnce(t *testing.T) {
	const tokens = 12
	g, me := trig119Flood(t, trig119Raptor, tokens)
	asked := 0
	for i := 0; i < 4000; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			if c.Kind != game.PendingChoiceTriggerOrder {
				t.Fatalf("a %q prompt", c.Kind)
			}
			asked++
			v := protocol.ViewOfGameFor(g, c.Chooser.String())
			var ch *protocol.PendingChoiceView
			for j := range v.PendingChoices {
				if v.PendingChoices[j].ID == c.ID.String() {
					ch = &v.PendingChoices[j]
				}
			}
			if ch == nil {
				t.Fatal("the prompt is not in its chooser's view")
			}
			kind := map[string]string{}
			for _, o := range ch.TriggerOptions {
				kind[o.ID] = o.SourceCardID + "\x00" + o.Label
			}
			runs := 0
			for j, id := range ch.TriggerOrderSuggested {
				if j == 0 || kind[ch.TriggerOrderSuggested[j-1]] != kind[id] {
					runs++
				}
			}
			if runs != 4 {
				t.Fatalf("the %d-place suggestion is %d runs, want one per kind (4)", len(ch.TriggerOrderSuggested), runs)
			}
			// Accept it, as Auto-order and a "never ask" seat do.
			order := protocol.SuggestedTriggerOrder(g, c.ID)
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, order); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	if asked != 1 {
		t.Fatalf("asked %d times, want once", asked)
	}
	// Each trigger resolved once (CR 603.3b): Soul Warden's life and
	// Impact Tremors' damage.
	if me.Life != 40+tokens {
		t.Errorf("I am at %d, want %d", me.Life, 40+tokens)
	}
	for _, p := range g.Seats {
		if p.ID != me.ID && p.Life != 40-tokens {
			t.Errorf("an opponent is at %d, want %d", p.Life, 40-tokens)
		}
	}
	// Whether the Soldiers survive Marauding Raptor is #9100's
	// (feat/bot-r11-trig116-1), not this order's: grouping moves no
	// trigger past one a rule orders against it.
}
