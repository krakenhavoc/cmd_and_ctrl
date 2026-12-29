package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_detective_entry_trig150_test.go — Projektor
// Inspector's "this creature or another Detective you control enters",
// Perimeter Enforcer's "another Detective you control enters" and Case of
// the Pilfered Proof's "a Detective you control enters" each watch a
// Detective entering beside a face-up turn, as closures with no declared
// filter, so a Treasure entering asked "X watches permanents entering
// the battlefield". They declare EntryWatch.Subtypes Detective now
// (effects.WithEntrySubtypes, #8203), which
// TestEntryWatchSubtypeRowsMatchOnlyTheirFilter probes.

var trig150DetectiveWatchers = [][3]string{
	{"Projektor Inspector", "Creature — Human Detective", "58b27a79-ba63-45d4-84ee-423ce0d91f6b"},
	{"Perimeter Enforcer", "Creature — Human Detective", "be8d3788-709b-4d10-861c-a6f27d4b63a6"},
	{"Case of the Pilfered Proof", "Enchantment — Case", "68d3084b-0f4b-44a6-8954-6ebaf1db9269"},
}

const trig150MuseumNightwatchOracle = "3891a914-e597-4126-846f-39bf8534eb92"

// A creature dies under Zulaport Cutthroat and Pitiless Plunderer: a
// drain and a Treasure, which no Detective watcher sees enter.
func TestATreasureBesideADetectiveEntryWatcherDoesNotAsk(t *testing.T) {
	for _, w := range trig150DetectiveWatchers {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.PushCatalogPermanent(g, me.ID, w[0], w[1], w[2], false)
		effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
		bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
		oppLife := opp.Life
		wipe(g, bear)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			// The Case still asks, for its solved Clue replacement, which
			// the check reads while the Case is unsolved too (#10026).
			// The entry watch is no longer the reason.
			if w[0] != "Case of the Pilfered Proof" || strings.Contains(ch.TriggerOrderWhy, "entering the battlefield") {
				t.Errorf("%s beside a Treasure and a drain asked: %q", w[0], ch.TriggerOrderWhy)
			}
			continue
		}
		effectstest.SettleWithoutPrompts(t, g)
		if opp.Life != oppLife-1 {
			t.Errorf("%s: opponent life %d → %d, want -1", w[0], oppLife, opp.Life)
		}
	}
}

// Museum Nightwatch dying leaves a 2/2 Detective, which each of them
// sees enter, beside Zulaport Cutthroat's drain: the order still shows.
func TestADetectiveTokenBesideADetectiveEntryWatcherStillAsks(t *testing.T) {
	for _, w := range trig150DetectiveWatchers {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, w[0], w[1], w[2], false)
		effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
		watch := effectstest.PushCatalogPermanent(g, me.ID, "Museum Nightwatch", "Creature — Centaur Soldier", trig150MuseumNightwatchOracle, false)
		wipe(g, watch)
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Errorf("%s: Museum Nightwatch's Detective beside Zulaport's drain did not ask", w[0])
			continue
		}
		if ch.Kind != game.PendingChoiceTriggerOrder {
			t.Errorf("%s: pending %v, want a trigger order", w[0], ch.Kind)
		}
	}
}
