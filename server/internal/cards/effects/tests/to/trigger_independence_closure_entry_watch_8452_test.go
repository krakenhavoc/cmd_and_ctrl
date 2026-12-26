package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closure_entry_watch_8452_test.go — #8452: a
// "whenever a creature you control enters" row written as its own closure
// (Trostani, Selesnya's Voice; Mentor of the Meek; Terror of the Peaks)
// declared no entry filter, so #8340's registry couldn't read it, and the
// trigger-order check read it as reacting to a Treasure. In trig71's
// arena games Trostani made Bastion of Remembrance, Syr Konrad and
// Pitiless Plunderer's Treasure ask for an order (seed 7171000, T11).

const (
	t71TrostaniOracle = "e94ef397-f5c5-4b8d-ae27-528352fa1d1e"
	t71MentorOracle   = "b9f4f96b-6e54-4fe6-8df7-623e0fc72409"
	t71TerrorOracle   = "f8e17f4f-080d-4bba-bd05-ca27e94ccecc"
)

// t71PlundererDeath is Pitiless Plunderer and Blood Artist under the
// active player, the watcher named, and a Bear of the active player's
// that dies: Plunderer's Treasure beside Blood Artist's drain.
func t71PlundererDeath(t *testing.T, watcher, typeLine, oracle string) *game.Game {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Pitiless Plunderer", "Creature — Human Pirate", effectstest.PitilessPlundererOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", effectstest.BloodArtistOracle, false)
	if watcher != "" {
		effectstest.PushCatalogPermanent(g, me.ID, watcher, typeLine, oracle, false)
	}
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.ToMain(t, g)
	effectstest.KillCreature(t, g, me.ID, bear)
	return g
}

// The Treasure is no creature, so none of these watchers sees it enter:
// every order is the same game.
func TestATreasureBesideAClosureCreatureEntryWatcherDoesNotAsk(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"", "", ""},
		{"Trostani, Selesnya's Voice", "Legendary Creature — Dryad", t71TrostaniOracle},
		{"Mentor of the Meek", "Creature — Human Soldier", t71MentorOracle},
		{"Terror of the Peaks", "Creature — Dragon", t71TerrorOracle},
	} {
		t.Run(w.name, func(t *testing.T) {
			g := t71PlundererDeath(t, w.name, w.typeLine, w.oracle)
			me, opp := g.Seats[0], g.Seats[1]
			life, oppLife := me.Life, opp.Life
			if ch := t61Settle(t, g); ch != nil {
				t.Fatalf("Pitiless Plunderer's Treasure and Blood Artist's drain beside %q asked: %q", w.name, ch.TriggerOrderWhy)
			}
			if me.Life != life+1 || opp.Life != oppLife-1 {
				t.Errorf("life %d → %d and %d → %d, want +1 and -1", life, me.Life, oppLife, opp.Life)
			}
		})
	}
}

// A creature entering is what these rows see, so the order still shows.
func TestAClosureCreatureEntryWatcherStillAsksWhenACreatureEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Trostani, Selesnya's Voice", "Legendary Creature — Dryad", t71TrostaniOracle, false)
	t61WardenAndTremors(g, me)
	effectstest.ToMain(t, g)
	t61CastCreature(t, g, "Hornet Queen", "Creature — Insect", effectstest.B15HornetQueenOracle)
	if ch := t61Settle(t, g); ch == nil {
		t.Fatal("Hornet Queen's Insects beside Trostani, Soul Warden and Impact Tremors did not ask")
	}
}

// Each row this change declares is one #8340's registry can't read, and
// the declaration is what sets it aside. The probe in
// TestEntryWatchRowsMatchOnlyTheirFilter holds each to its filter.
func TestClosureCreatureEntryRowsDeclareTheirFilter(t *testing.T) {
	for _, oracle := range []string{t71TrostaniOracle, t71MentorOracle, t71TerrorOracle} {
		d := effects.Defs[oracle]
		if d == nil {
			t.Fatalf("%s: no catalog definition", oracle)
		}
		found := false
		for _, r := range d.Triggered {
			if r.EntryWatch.Creature && r.EntryWatch.YourControl {
				found = true
			}
		}
		if !found {
			t.Errorf("%s declares no creature-you-control entry watch", oracle)
		}
	}
}
