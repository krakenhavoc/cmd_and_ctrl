package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_nontoken_entry_8714_test.go — #8714 (the trig101
// audit). "Whenever a nontoken creature you control enters" rows
// declared no entry filter, so Lonis, Cryptozoologist beside Soul Warden
// asked when a Grizzly Bears entered, though nothing in the batch enters
// but a Clue, which Lonis never sees. Pizza Parlor, a plane, is the same
// row in the command zone.

func TestNontokenCreatureEntryRowsDeclareTheirFilter(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{
		"Lonis, Cryptozoologist", "Pizza Parlor", "Soul of the Harvest", "Warden of the Grove",
		"Samwise Gamgee", "Surrak and Goreclaw", "The Great Henge",
	} {
		var found bool
		for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
			w := r.EntryWatch
			if w.Creature && w.Nontoken && w.YourControl {
				found = true
			}
		}
		if !found {
			t.Errorf("%s declares no nontoken-creature-you-control entry filter", name)
		}
	}
}

func TestNontokenEntryWatchersBesideCreatureEntryPayoffsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		watcher, watcherType, partner, partnerType, token string
	}{
		{"Lonis, Cryptozoologist", "Legendary Creature — Snake Elf Scout", "Soul Warden", "Creature — Human Cleric", "Clue"},
		{"Lonis, Cryptozoologist", "Legendary Creature — Snake Elf Scout", "Impact Tremors", "Enchantment", "Clue"},
		{"Lonis, Cryptozoologist", "Legendary Creature — Snake Elf Scout", "Cathars' Crusade", "Enchantment", "Clue"},
	} {
		t.Run(tc.watcher+"+"+tc.partner, func(t *testing.T) {
			g, me := t8708Game(t)
			pushLandfallCard(t, g, me, tc.watcher, tc.watcherType)
			pushLandfallCard(t, g, me, tc.partner, tc.partnerType)
			effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
			effectstest.SettleWithoutPrompts(t, g)
			effectstest.CastAndResolveCreature(t, g, "Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle)
			if ch := t8616Settle(t, g); ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			if n := t8708Tokens(g, me, tc.token); n != 1 {
				t.Errorf("%d %s tokens, want 1", n, tc.token)
			}
		})
	}
}
