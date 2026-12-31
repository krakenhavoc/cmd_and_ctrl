package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_enters_rows_test.go — #8019. A "When this enters"
// row written as a literal (Watches EventETB, AppliesTo Self or
// B06SelfETB) never set TriggeredAbility.Enters, which only
// effects.WhenThisEnters did, so a gain land or Bojuka Bog in play kept
// #7813's prompt: "Swiftwater Cliffs watches permanents entering the
// battlefield." The registry now sets it for such a row.

// The literal rows the audit met, each of the three shapes: a gain land
// (B06SelfETB through RegisterGainLand), Bojuka Bog (Self) and Loran of
// the Third Path (an inline closure, now Self).
var literalEntersRows = []struct{ name, typeLine string }{
	{"Swiftwater Cliffs", "Land"},
	{"Scoured Barrens", "Land"},
	{"Bojuka Bog", "Land"},
	{"Loran of the Third Path", "Legendary Creature — Human Artificer"},
	// #8687: an "if" beside the entry, in each spelling that hid it: a
	// comparison in a closure, a named condition, a keyword's own row, a
	// literal over AllOf, and a bare Self under InterveningIfYou.
	{"The One Ring", "Legendary Artifact"},
	{"Mystic Sanctuary", "Land — Island"},
	{"Imperial Hullbreachers", "Creature — Human Soldier"},
	{"Gatekeeper of Malakir", "Creature — Vampire Warrior"},
	{"Chrome Replicator", "Artifact Creature — Construct"},
}

func TestLiteralWhenThisEntersRowsSetEnters(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range literalEntersRows {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) == 0 {
			t.Errorf("%s: no catalog rows", c.name)
			continue
		}
		found := false
		for _, r := range rows {
			if r.Enters {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no row sets Enters", c.name)
		}
	}
}

// The audit's batch: Zulaport's drain and Plunderer's Treasure on a death,
// with each of those permanents in play. No prompt, and every trigger
// resolves.
func TestALiteralEntersRowInPlayIsNotAReactor(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range literalEntersRows {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		bear := aristocratsBoard(g, me)
		effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, effectstest.OracleByName(c.name), false)
		effectstest.SettleWithoutPrompts(t, g)
		treasures := treasuresOf(g, me.ID)
		wipe(g, bear)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("%s in play: asked for an order: %q", c.name, ch.TriggerOrderWhy)
		}
		effectstest.SettleWithoutPrompts(t, g)
		if got := treasuresOf(g, me.ID) - treasures; got != 1 {
			t.Errorf("%s in play: %d Treasures, want 1", c.name, got)
		}
	}
}

// #8687: the two Runners watch the first upkeep beside their own entry, so
// they can't set Enters. They declare the entry half with OwnEntry.
func TestTheRunnersDeclareTheirOwnEntry(t *testing.T) {
	for _, name := range []string{"The Highland Runner", "The Gunky Runner"} {
		found := false
		for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
			found = found || r.OwnEntry
		}
		if !found {
			t.Errorf("%s: no row sets OwnEntry", name)
		}
	}
}

// The classifier reads the condition itself: a row that watches more than
// entering, or whose condition is anything but Self, is left alone.
func TestIsWhenThisEntersRow(t *testing.T) {
	other := func(game.Event, *game.Card, game.Characteristic, *game.Game) bool { return true }
	for _, c := range []struct {
		name string
		row  game.TriggeredAbility
		want bool
	}{
		{"Self", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB}, AppliesTo: effects.Self}, true},
		{"B06SelfETB", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB}, AppliesTo: effects.B06SelfETB}, true},
		{"WhenThisEnters", effects.WhenThisEnters("x", nil), true},
		{"enters or attacks", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB, game.EventAttack}, AppliesTo: effects.Self}, false},
		{"another condition", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB}, AppliesTo: other}, false},
		{"no condition", game.TriggeredAbility{Watches: []game.EventKind{game.EventETB}}, false},
		{"Self on dying", game.TriggeredAbility{Watches: []game.EventKind{game.EventLTB}, AppliesTo: effects.Self}, false},
	} {
		if got := effects.IsWhenThisEntersRow(c.row); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
