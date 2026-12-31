package teststo

import (
	"reflect"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_land_subtype_entry_trig159_test.go — trig159's
// audit (#10087). Titania, Nature's Force's "whenever a Forest you
// control enters" is effects.Cmdr2S14SubtypeLandEntersUnderYourControl,
// a closure that declared no entry filter, so a batch making Treasures
// asked "Titania watches permanents entering the battlefield" (2HG
// 159200 T4, FFA 159371 T7). The row now declares the Forest subtype
// (EntryWatch.Subtypes, #8203), as Battlewand Oak's, Hazezon's and the
// Staff of the Magus cycle's land rows do.

// Pitiless Plunderer's Treasure beside Sifter of Skulls' Scion, both
// from one creature dying: neither token is a Forest, so the batch
// doesn't ask with Titania on the battlefield, and both tokens are made.
func TestTitaniaDoesNotWatchATreasureAndAScionEntering(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B21Push(g, me.ID, "Titania, Nature's Force", "Legendary Creature — Elemental", effectstest.OracleByName("Titania, Nature's Force"), 6, 6)
	effectstest.B21Push(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.OracleByName("Pitiless Plunderer"), 1, 4)
	effectstest.B21Push(g, me.ID, "Sifter of Skulls", "Creature — Eldrazi", effectstest.OracleByName("Sifter of Skulls"), 4, 3)
	bears := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", effectstest.OracleByName("Grizzly Bears"), 2, 2)
	effectstest.ToMain(t, g)
	treasures, scions := effectstest.OnBattlefieldNamed(g, "Treasure"), effectstest.OnBattlefieldNamed(g, "Eldrazi Scion")
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bears); err != nil {
			t.Fatal(err)
		}
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.OnBattlefieldNamed(g, "Treasure"); got != treasures+1 {
		t.Errorf("Treasures %d → %d, want +1", treasures, got)
	}
	if got := effectstest.OnBattlefieldNamed(g, "Eldrazi Scion"); got != scions+1 {
		t.Errorf("Eldrazi Scions %d → %d, want +1", scions, got)
	}
}

// Generated Horizons' Forest land token beside Phyrexian Arena's draw at
// the upkeep: without Titania the batch settles by itself; with her the
// Forest is one she watches, and the batch still asks.
func TestTitaniaStillWatchesAForestEntering(t *testing.T) {
	parallelUnlessRace(t)
	for _, titania := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		p := g.Seats[1]
		effectstest.PushCatalogPermanent(g, p.ID, "Generated Horizons", "Enchantment", effectstest.OracleByName("Generated Horizons"), false)
		effectstest.PushCatalogPermanent(g, p.ID, "Phyrexian Arena", "Enchantment", effectstest.OracleByName("Phyrexian Arena"), false)
		if titania {
			effectstest.B21Push(g, p.ID, "Titania, Nature's Force", "Legendary Creature — Elemental", effectstest.OracleByName("Titania, Nature's Force"), 6, 6)
		}
		for i := 0; i < 5; i++ {
			effectstest.PushLibraryCardForTest(p, game.Card{Name: "Filler", TypeLine: "Instant"})
		}
		effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if titania && ch == nil {
			t.Error("a Forest token beside a draw with Titania on the battlefield didn't ask")
		}
		if !titania && ch != nil {
			t.Errorf("a Forest token beside a draw asked: %q", ch.TriggerOrderWhy)
		}
	}
}

// Every trigger row whose condition is
// Cmdr2S14SubtypeLandEntersUnderYourControl declares a subtype, so the
// check can read what it watches.
func TestSubtypeLandEntryRowsDeclareTheirSubtype(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	pc := reflect.ValueOf(effects.Cmdr2S14SubtypeLandEntersUnderYourControl("Forest")).Pointer()
	seen := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.AppliesTo == nil || reflect.ValueOf(r.AppliesTo).Pointer() != pc {
				continue
			}
			seen++
			if len(r.EntryWatch.Subtypes) == 0 || !r.EntryWatch.YourControl {
				t.Errorf("%s row %d (%s) watches a land of one type entering but declares %+v: use effects.WithEntrySubtypes(row, true, <type>)", key, i, r.Key, r.EntryWatch)
			}
		}
	}
	if seen < 3 {
		t.Errorf("found %d rows on the closure, want at least 3 (Titania, Battlewand Oak, Hazezon)", seen)
	}
}
