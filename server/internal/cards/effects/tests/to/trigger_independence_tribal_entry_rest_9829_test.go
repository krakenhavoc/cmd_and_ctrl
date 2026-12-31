package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_tribal_entry_rest_9829_test.go — #9829, the rows
// feat/bot-r11-trig130-2 left. Tribal entry rows written as their own
// closure declared no filter, so the trigger-order check read each as
// watching every entry. They now declare EntryWatch Subtypes (with
// Nontoken, Creature or Keyword where the closure reads one), held to
// their closures by TestEntryWatchSubtypeRowsMatchOnlyTheirFilter and
// TestEntryWatchKeywordRowsMatchOnlyTheirKeyword.

// tribalWatcherBesideAZombieMaker puts Open the Graves, Zulaport Cutthroat
// and the watcher under seat 0 of a four-seat catalog game, every seat on
// "when it matters", then destroys a Bear: Open the Graves' Zombie and
// Zulaport's drain trigger together. It returns the prompt, if one came.
func tribalWatcherBesideAZombieMaker(t *testing.T, name, typeLine string) (*game.Game, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Open the Graves", "Enchantment", openTheGravesOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	o := effectstest.OracleByName(name)
	if o == "" {
		t.Fatalf("%s: no catalog definition", name)
	}
	effectstest.PushCatalogPermanent(g, me.ID, name, typeLine, o, false)
	bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	effectstest.ToMain(t, g)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	return g, effectstest.SettleUntilOrderPrompt(t, g)
}

// A Zombie token isn't what these rows watch: not a nontoken Zombie
// (Necroduality), not a nontoken Minotaur (Sethron), not a land (Dread
// Presence's Swamp, Last Light of Durin's Day's Mountain), not an outlaw
// (Vial Smasher), not a Spider (Mary Jane Watson), not a Slug, Ooze,
// Fungus or Mutant (Fludge), not a flying Dinosaur (Swooping Pteranodon).
// Before #9829 each asked "… watches permanents entering the battlefield".
func TestAZombieMakerBesideOtherTribesDoesNotAsk9829(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct{ name, typeLine string }{
		{"Necroduality", "Enchantment"},
		{"Dread Presence", "Creature — Nightmare"},
		{"Vial Smasher, Gleeful Grenadier", "Legendary Creature — Goblin Mercenary"},
		{"Mary Jane Watson", "Legendary Creature — Human Performer"},
		{"Fludge, Gunk Guardian", "Legendary Creature — Slug Ooze"},
		{"Swooping Pteranodon", "Creature — Dinosaur"},
		{"Sethron, Hurloon General", "Legendary Creature — Minotaur Warrior"},
		{"Last Light of Durin's Day", "Enchantment"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, ch := tribalWatcherBesideAZombieMaker(t, tc.name, tc.typeLine)
			if ch != nil {
				t.Fatalf("asked beside %s: %q", tc.name, ch.TriggerOrderWhy)
			}
			if got := zombieTokens(g); got != 1 {
				t.Errorf("%d Zombie tokens, want 1", got)
			}
		})
	}
}

// Geralf watches every Zombie you control entering, the token included,
// so the same batch still asks beside it.
func TestAZombieMakerBesideGeralfStillAsks9829(t *testing.T) {
	_, ch := tribalWatcherBesideAZombieMaker(t, "Geralf, the Fleshwright", "Legendary Creature — Human Warlock")
	if ch == nil {
		t.Fatal("Geralf sees the Zombie token entering, yet the batch didn't ask")
	}
}
