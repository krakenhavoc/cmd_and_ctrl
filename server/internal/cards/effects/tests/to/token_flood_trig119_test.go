package teststo

import (
	"fmt"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// token_flood_trig119_test.go — trig119's audit of many tokens entering
// at once beside several "whenever a creature enters" permanents. Before
// it, putting a batch of 200 triggers that need no order on the stack
// took 176 ms (400: 1.7 s), a view of a 320-trigger order prompt 410 ms,
// and the bot's answer to that prompt 16 s.

// trig119Independent are payoffs whose triggers no order changes: every
// token is on the battlefield before the first resolves.
var trig119Independent = []string{"Soul Warden", "Impact Tremors", "Cathars' Crusade", "Corpse Knight", "Essence Warden"}

// trig119Raptor adds Marauding Raptor's 2 damage to each token, which
// Cathars' Crusade's counters can save, so the batch asks.
var trig119Raptor = []string{"Soul Warden", "Impact Tremors", "Cathars' Crusade", "Marauding Raptor"}

func trig119Flood(tb *testing.T, payoffs []string, tokens int) (*game.Game, *game.Player) {
	tb.Helper()
	g := effectstest.NewCatalogGame(tb)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		effectstest.AuraSeedLibrary(p, 10)
	}
	me := g.Seats[g.Turn.ActiveSeat]
	for _, name := range payoffs {
		o := effectstest.OracleByName(name)
		if o == "" {
			tb.Fatalf("no catalog row for %s", name)
		}
		effectstest.PushCatalogPermanent(g, me.ID, name, "Creature — Human", o, false)
	}
	effectstest.ToMain(tb, g)
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1}, tokens); err != nil {
			tb.Fatal(err)
		}
	})
	return g, me
}

// trig119Settle resolves the stack, taking every order as offered, and
// returns the first order prompt's view for its chooser.
func trig119Settle(t *testing.T, g *game.Game) *protocol.PendingChoiceView {
	t.Helper()
	var first *protocol.PendingChoiceView
	for i := 0; i < 4000; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			if c.Kind != game.PendingChoiceTriggerOrder {
				t.Fatalf("a %q prompt this test cannot answer", c.Kind)
			}
			if first == nil {
				v := protocol.ViewOfGameFor(g, c.Chooser.String())
				for j := range v.PendingChoices {
					if v.PendingChoices[j].Kind == "trigger_order" {
						first = &v.PendingChoices[j]
					}
				}
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatal(err)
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

// Twelve tokens beside five independent payoffs: sixty triggers, no
// prompt, and each resolves once.
func TestTokenFloodIndependentPayoffsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	g, me := trig119Flood(t, trig119Independent, 12)
	if ch := trig119Settle(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	// Impact Tremors and Corpse Knight: 1 each per token.
	if opp.Life != 40-24 {
		t.Errorf("the next seat is at %d, want %d", opp.Life, 40-24)
	}
	// Soul Warden and Essence Warden: 1 each per token.
	if me.Life != 40+24 {
		t.Errorf("I am at %d, want %d", me.Life, 40+24)
	}
	// Twelve Crusade counters reach every creature: the tokens are all
	// there before the first resolves.
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Soldier" && c.Counters[game.CounterPlusOne] != 12 {
			t.Fatalf("a Soldier has %d +1/+1 counters, want 12", c.Counters[game.CounterPlusOne])
		}
	}
}

// Twelve tokens with Marauding Raptor: one prompt, its 48 options of
// four kinds, one suggested place each.
func TestTokenFloodWithRaptorAsksOnce(t *testing.T) {
	parallelUnlessRace(t)
	g, _ := trig119Flood(t, trig119Raptor, 12)
	ch := trig119Settle(t, g)
	if ch == nil {
		t.Fatal("never asked")
	}
	if len(ch.TriggerOptions) != 48 || len(ch.TriggerOrderSuggested) != 48 {
		t.Fatalf("%d options and %d suggested places, want 48 each", len(ch.TriggerOptions), len(ch.TriggerOrderSuggested))
	}
	kinds := map[string]bool{}
	for _, o := range ch.TriggerOptions {
		kinds[fmt.Sprint(o.Row, o.SourceCardID, o.Label)] = true
	}
	if len(kinds) != 4 {
		t.Errorf("%d kinds of trigger, want 4: %v", len(kinds), kinds)
	}
}
