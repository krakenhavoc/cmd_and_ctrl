package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_landfall_closures_9992_test.go — #9992 section 1.
// Hedron Crab, Bristly Bill, Koth of the Homestead's Plains row, Necklace
// of Girion's Forest row and Dread Presence write "a land you control
// enters" as a closure, so they declared no EntryWatch and the
// trigger-order check could not set them aside. Beside Tireless
// Tracker's Clue and Tatyova, Koth and Dread Presence asked "… watches
// permanents entering the battlefield", though no item makes a land.

var landfallClosureRows = map[string]string{
	"Hedron Crab":               "Hedron Crab — target player mills three cards",
	"Bristly Bill, Spine Sower": "Bristly Bill, Spine Sower — a +1/+1 counter on target creature",
	"Koth of the Homestead":     "Koth of the Homestead — a +1/+1 counter on target creature",
	"Necklace of Girion":        "Necklace of Girion — put a +1/+1 counter on target creature you control (a Forest entered)",
	"Dread Presence":            "Dread Presence — a Swamp you control entered: choose one",
}

func TestLandfallClosureRowsDeclareTheirEntryWatch(t *testing.T) {
	for name, key := range landfallClosureRows {
		var row *game.TriggeredAbility
		for i := range effectstest.SpecByName(t, name).Triggered {
			if r := &effectstest.SpecByName(t, name).Triggered[i]; r.Key == key {
				row = r
			}
		}
		if row == nil {
			t.Errorf("%s: no row %q", name, key)
			continue
		}
		if w := row.EntryWatch; !w.Land || !w.YourControl {
			t.Errorf("%s: entry watch %+v, want a land you control", name, w)
		}
	}
}

func TestKothAndDreadPresenceBesideATrackerLandfallDoNotAsk(t *testing.T) {
	for _, c := range [][2]string{
		{"Koth of the Homestead", "Legendary Creature — Human Warrior"},
		{"Dread Presence", "Creature — Nightmare"},
	} {
		if _, _, ch := landfallBatchBeside(t, c[0], c[1]); ch != nil {
			t.Errorf("%s: asked %q, want no prompt: no item puts a land onto the battlefield", c[0], ch.TriggerOrderWhy)
		}
	}
}

// Life and Limb can make an entering token a land, so beside it the
// declared watch still can't set Koth aside, and the batch asks.
func TestKothBesideLifeAndLimbStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	pushLandfallCard(t, g, me, "Tireless Tracker", "Creature — Human Scout")
	pushLandfallCard(t, g, me, "Tatyova, Benthic Druid", "Legendary Creature — Merfolk Druid")
	pushLandfallCard(t, g, me, "Koth of the Homestead", "Legendary Creature — Human Warrior")
	pushLandfallCard(t, g, me, "Life and Limb", "Enchantment")
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	playAForest(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt beside Life and Limb, want one: its type change can make an entering token a land")
	}
}
