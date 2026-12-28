package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_finality_8508_test.go — #8508's replay found
// batches that asked because "something in play watches cards changing
// zones": CR 122.1h's finality-counter replacement, read as watching
// every zone move while any permanent had a finality counter (Winter,
// Cynical Opportunist puts one on what it returns). It applies only to
// such a permanent being put into a graveyard, so a batch that touches
// none of them goes on without asking. Uro's sacrifice is the zone move.

func finalityBystander(name, typeLine string) func(g *game.Game, me *game.Player) {
	return func(g *game.Game, me *game.Player) {
		id := effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, "", false)
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
				c.Counters = map[string]int{game.CounterFinality: 1}
			}
		}
	}
}

func TestAFinalityCounterNoItemTouchesDoesNotAsk(t *testing.T) {
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	board := finalityBystander("Bystander", "Creature — Human")
	a, b := uroOrdersAgree(t, "Forest", forest, nil, board)
	if a != b {
		t.Fatalf("the order shows:\n%s\n%s", a, b)
	}
	asked, got := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, board)
	if asked != 0 {
		t.Errorf("Uro's pair beside a finality counter on another permanent asked %d times", asked)
	}
	if got != a {
		t.Errorf("the unasked game differs:\n%s\n%s", got, a)
	}
}

// A legendary permanent with a finality counter could go to the legend
// rule when something enters (CR 704.5j), and Uro's land enters.
func TestALegendaryFinalityCounterStillAsksWhileSomethingEnters(t *testing.T) {
	forest := []t8572Land{{"Forest", "Basic Land — Forest"}}
	asked, _ := t8572Uro(t, game.TriggerOrderWhenItMatters, false, "Forest", forest, nil, finalityBystander("A Legend", "Legendary Creature — Human"))
	if asked != 1 {
		t.Errorf("asked %d times, want 1", asked)
	}
}
