package teststo

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_tribal_entry_9829_test.go — #9829 (the trig130
// audit of token chains). Tribal entry rows written as their own closure
// ("whenever one or more other Elves you control enter") declared no
// filter, so the trigger-order check read each as watching every entry:
// Elvish Warmaster asked beside a Zombie or a Goblin. Each now declares
// EntryWatch{YourControl, Subtypes}, which
// TestEntryWatchSubtypeRowsMatchOnlyTheirFilter holds to its closure. A
// subtype alone is any permanent with it (CR 109.2, #9835), so only
// Orchard Warden, which prints "Treefolk creature", adds Creature.

func TestTribalEntryRowsDeclareTheirSubtype9829(t *testing.T) {
	parallelUnlessRace(t)
	for name, sub := range map[string]string{
		"Elvish Warmaster":           "Elf",
		"General Kudro of Drannith":  "Human",
		"Efteekay, Flame of the Kav": "Kavu",
		"Orchard Warden":             "Treefolk",
		"Inventor's Goggles":         "Artificer",
		"Cleric of Life's Bond":      "Cleric",
		"Doom Reigns Supreme":        "Villain",
		"Sarkhan, Soul Aflame":       "Dragon",
		"Aether Charge":              "Beast",
		"Spit Flame":                 "Dragon",
	} {
		o := effectstest.OracleByName(name)
		d := effects.Defs[o]
		if o == "" || d == nil {
			t.Errorf("%s: no catalog definition", name)
			continue
		}
		found := false
		for _, r := range d.Triggered {
			w := r.EntryWatch
			if w.Creature == (name == "Orchard Warden") && w.YourControl && slices.Equal(w.Subtypes, []string{sub}) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no row declares a %s entering under your control", name, sub)
		}
	}
}

// Open the Graves' Zombie and Zulaport Cutthroat's drain on one death,
// beside Elvish Warmaster: the Zombie isn't an Elf, so nothing at the
// table watches it and the batch doesn't ask.
func TestATokenMakerBesideElvishWarmasterDoesNotAsk9829(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Open the Graves", "Enchantment", openTheGravesOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Elvish Warmaster", "Creature — Elf Warrior", effectstest.OracleByName("Elvish Warmaster"), false)
	bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	effectstest.ToMain(t, g)

	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked beside Elvish Warmaster: %q", ch.TriggerOrderWhy)
	}
	if got := zombieTokens(g); got != 1 {
		t.Errorf("%d Zombie tokens, want 1", got)
	}
}
