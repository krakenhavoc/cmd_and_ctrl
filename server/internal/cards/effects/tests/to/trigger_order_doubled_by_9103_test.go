package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_doubled_by_9103_test.go — #9103: the trigger-order prompt
// says which permanent made each additional trigger (CR 603.2d). A creature
// enters under Panharmonicon and Yarok beside Cathars' Crusade and
// Marauding Raptor: three triggers from each, one of them the original.

func TestTriggerOrderPromptNamesTheDoublerOfEachAdditionalTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	panharmonicon := effectstest.PushCatalogPermanent(g, me.ID, "Panharmonicon", "Artifact", "76678885-3674-443d-b9a2-2a460cf6aac0", false)
	yarok := effectstest.PushCatalogPermanent(g, me.ID, "Yarok, the Desecrated", "Legendary Creature — Elemental Horror", "95b53836-18aa-451a-992d-2a111deeeab2", false)
	crusade := effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", "cc65ac73-5bef-4ecb-ad8e-39199084c027", false)
	raptor := effectstest.PushCatalogPermanent(g, me.ID, "Marauding Raptor", "Creature — Dinosaur", "b3fe2f61-c58e-4ebc-a5e3-99d6b6f62caf", false)
	effectstest.ToMain(t, g)
	effectstest.EnterFromHand(t, g, me.ID, "Bear", "Creature — Bear", "")

	order := effectstest.TriggerOrderPrompt(g)
	if order == nil {
		t.Fatal("no trigger-order prompt for the entry batch")
	}
	names := map[string]string{
		"":                     "",
		panharmonicon.String(): "Panharmonicon",
		yarok.String():         "Yarok, the Desecrated",
	}
	// Who made a trigger is as public here as it is on the stack.
	for _, viewer := range []uuid.UUID{me.ID, opp.ID} {
		view := protocol.ViewOfGameFor(g, viewer.String())
		var opts []protocol.ReplacementOptionView
		for _, c := range view.PendingChoices {
			if c.ID == order.ID.String() {
				opts = c.TriggerOptions
			}
		}
		if len(opts) != 6 {
			t.Fatalf("options = %d, want 6: %+v", len(opts), opts)
		}
		seen := map[string]map[string]int{}
		for _, o := range opts {
			name, ok := names[o.DoubledBy]
			if !ok || o.DoubledByName != name {
				t.Errorf("option %q is doubled by %q (%q)", o.Label, o.DoubledBy, o.DoubledByName)
			}
			if seen[o.SourceCardID] == nil {
				seen[o.SourceCardID] = map[string]int{}
			}
			seen[o.SourceCardID][o.DoubledBy]++
		}
		for _, source := range []uuid.UUID{crusade, raptor} {
			for doubler, name := range names {
				if n := seen[source.String()][doubler]; n != 1 {
					t.Errorf("source %s has %d triggers made by %q, want 1", source, n, name)
				}
			}
		}
	}
}
