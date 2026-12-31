package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_enchantment_entry_test.go — #9961. "Whenever an
// enchantment you control enters" (constellation) declared no entry filter,
// so the trigger-order check read each such row as watching every entry.
// It now declares EntryWatch.Enchantment, through the registry for the
// shared predicates and WithEntryEnchantment for a closure.
// TestEntryWatchEnchantmentFilter (game) holds the check: a Role or an
// enchantment creature token still keeps such a row.

// Open the Graves' Zombie and Zulaport Cutthroat's drain on one death: the
// Zombie isn't an enchantment, so none of these watchers keeps the batch.
// Before #9961 each asked "… watches permanents entering the battlefield".
func TestAZombieMakerBesideConstellationDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct{ name, typeLine string }{
		{"Archon of Sun's Grace", "Creature — Archon"},
		{"Grim Guardian", "Enchantment Creature — Zombie"},
		{"Setessan Champion", "Enchantment Creature — Human Warrior"},
		{"Nessian Wanderer", "Enchantment Creature — Centaur"},
		{"Eutropia the Twice-Favored", "Legendary Enchantment Creature — Demigod"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			for _, p := range g.Seats {
				p.TriggerOrder = game.TriggerOrderWhenItMatters
			}
			effectstest.PushCatalogPermanent(g, me.ID, "Open the Graves", "Enchantment", openTheGravesOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
			effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, effectstest.OracleByName(tc.name), false)
			bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
			effectstest.ToMain(t, g)
			g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
		})
	}
}
