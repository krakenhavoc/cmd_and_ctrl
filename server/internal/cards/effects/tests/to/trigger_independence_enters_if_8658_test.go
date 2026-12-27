package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_enters_if_8658_test.go — #8658 (trig93, seed
// 9300102 T14): a "When this enters, if …" row is its own object's entry
// alone, so it declares Enters (effects.WhenThisEntersIf), and a permanent
// already in play with one doesn't read as watching the Treasure a batch
// makes.

const (
	i8658WakeningSunsAvatar = "3c2aec69-ffd9-4a34-888c-58adbbb99bb5"
	i8658BeastbondOutcaster = "19a32e29-45ec-433e-9cb4-b2c32cac8f80"
)

// Wakening Sun's Avatar ("When this creature enters, if you cast it from
// your hand, destroy all non-Dinosaur creatures") and Beastbond Outcaster
// ("When this creature enters, if you control a creature with power 4 or
// greater, draw a card") in play: a death beside Zulaport and Pitiless
// Plunderer drains and makes a Treasure with no prompt.
func TestWhenThisEntersIfInPlayIsNotAReactor(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"Wakening Sun's Avatar", "Creature — Dinosaur Avatar", i8658WakeningSunsAvatar},
		{"Beastbond Outcaster", "Creature — Human Druid", i8658BeastbondOutcaster},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		bear := aristocratsBoard(g, me)
		effectstest.PushCatalogPermanent(g, me.ID, w.name, w.typeLine, w.oracle, false)
		treasures := treasuresOf(g, me.ID)
		wipe(g, bear)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("%s in play: asked for an order: %q", w.name, ch.TriggerOrderWhy)
		}
		effectstest.SettleWithoutPrompts(t, g)
		if got := treasuresOf(g, me.ID) - treasures; got != 1 {
			t.Errorf("%s: %d Treasures, want 1", w.name, got)
		}
	}
}

// The rows the issue names declare Enters.
func TestWhenThisEntersIfRowsDeclareEnters(t *testing.T) {
	for _, oracle := range []string{i8658WakeningSunsAvatar, i8658BeastbondOutcaster} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Fatalf("%s not registered", oracle)
		}
		var etb *game.TriggeredAbility
		for i := range spec.Triggered {
			if len(spec.Triggered[i].Watches) == 1 && spec.Triggered[i].Watches[0] == game.EventETB {
				etb = &spec.Triggered[i]
			}
		}
		if etb == nil || !etb.Enters {
			t.Errorf("%s: its enters row does not declare Enters", spec.Name)
		}
	}
}
