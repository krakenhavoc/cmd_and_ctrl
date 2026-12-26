package teststo

import (
	"fmt"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closure_entry_watch_8509_test.go — #8509: three
// "this or another X you control enters" rows written as their own
// closures (Gemcutter Buccaneer's Pirates, Pantlaza's Dinosaurs, Field of
// the Dead's lands) declared no entry filter, so the trigger-order check
// read each as reacting to anything entering. In data112's arena games an
// opponent's Gemcutter Buccaneer or Pantlaza made Sai, Master
// Thopterist's Thopter and Vedalken Archmage's draw ask 19 times (seed
// 11200403), and Field of the Dead's own Zombie beside Tireless Tracker's
// Clue and Icetill Explorer's mill asked 5 times (seed 11200500).

// d112ThopterAndDraw is Sai, Master Thopterist and Vedalken Archmage
// under the active player, an opponent's watcher (none when name is
// empty), and an artifact spell cast: Sai's Thopter beside Archmage's
// draw.
func d112ThopterAndDraw(t *testing.T, name, typeLine, oracle string) *game.PendingChoice {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Sai, Master Thopterist", "Legendary Creature — Human Artificer", effectstest.B07SaiMasterThopteristOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Vedalken Archmage", "Creature — Vedalken Wizard", effectstest.B29VedalkenArchmageOracle, false)
	if name != "" {
		effectstest.PushCatalogPermanent(g, opp.ID, name, typeLine, oracle, false)
	}
	effectstest.ToMain(t, g)
	hand := me.Hand.Size()
	t61CastCreature(t, g, "Ornithopter", "Artifact Creature — Thopter", "")
	ch := t61Settle(t, g)
	if me.Hand.Size() != hand+1 { // the Ornithopter came and went, Archmage's card stayed
		t.Errorf("hand %d → %d, want one more (Archmage's draw)", hand, me.Hand.Size())
	}
	return ch
}

// An opponent's Pirate or Dinosaur watcher sees only its own
// controller's Pirates or Dinosaurs: every order of the Thopter and the
// draw is the same game.
func TestAThopterBesideADrawUnderAnOpponentsSubtypeWatcherDoesNotAsk(t *testing.T) {
	for _, w := range []struct{ name, typeLine, oracle string }{
		{"", "", ""},
		{"Gemcutter Buccaneer", "Creature — Orc Pirate Artificer", effectstest.GemcutterOracle},
		{"Pantlaza, Sun-Favored", "Legendary Creature — Dinosaur", effectstest.PantlazaOracle},
	} {
		t.Run(w.name, func(t *testing.T) {
			if ch := d112ThopterAndDraw(t, w.name, w.typeLine, w.oracle); ch != nil {
				t.Fatalf("Sai's Thopter and Archmage's draw beside an opponent's %q asked: %q", w.name, ch.TriggerOrderWhy)
			}
		})
	}
}

// d112FieldLandfall is Field of the Dead with six other lands of different
// names, Tireless Tracker and Icetill Explorer under the active player,
// and a seventh name played: Field's Zombie, Tracker's Clue and
// Icetill's mill trigger together.
func d112FieldLandfall(t *testing.T) (*game.Game, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Field of the Dead", "Land", effectstest.B04FieldOfTheDeadOracle, false)
	for i := 0; i < 5; i++ {
		effectstest.PushCatalogPermanent(g, me.ID, fmt.Sprintf("Wastes %d", i), "Land", "", false)
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Tireless Tracker", "Creature — Human Scout", effectstest.S293TirelessTrackerOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Icetill Explorer", "Creature — Human Scout", effectstest.G3IcetillOracle, false)
	effectstest.ToMain(t, g)
	effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", "")
	return g, t61Settle(t, g)
}

// Field of the Dead sees lands entering under its controller. The Zombie
// and the Clue are no lands, so Field no longer reads as a reactor to
// them. The batch still asks, for Field's own intervening "if" (seven
// lands with different names, CR 603.4): FootprintCondBoard reads the
// whole board, and a token entering is a board change. A condition that
// reads only its controller's lands is what #8509 leaves.
func TestFieldOfTheDeadIsNoReactorToAZombieOrAClue(t *testing.T) {
	g, ch := d112FieldLandfall(t)
	if ch != nil && strings.Contains(ch.TriggerOrderWhy, "watches") {
		t.Fatalf("Field of the Dead's Zombie, Tireless Tracker's Clue and Icetill Explorer's mill asked: %q", ch.TriggerOrderWhy)
	}
	zombies, clues := 0, 0
	for _, c := range g.Battlefield.Cards {
		switch {
		case c.HasSubtype("Zombie"):
			zombies++
		case c.HasSubtype("Clue"):
			clues++
		}
	}
	if zombies != 1 || clues != 1 {
		t.Errorf("%d Zombies and %d Clues, want 1 and 1", zombies, clues)
	}
}

// The declarations are what set these rows aside. The probes in
// TestEntryWatchRowsMatchOnlyTheirFilter and
// TestEntryWatchSubtypeRowsMatchOnlyTheirFilter hold each to its filter.
func TestClosureSubtypeAndLandEntryRowsDeclareTheirFilter(t *testing.T) {
	for _, c := range []struct {
		oracle string
		want   game.EntryWatch
	}{
		{effectstest.GemcutterOracle, game.EntryWatch{YourControl: true, Subtypes: []string{"Pirate"}}},
		{effectstest.PantlazaOracle, game.EntryWatch{YourControl: true, Subtypes: []string{"Dinosaur"}}},
		{effectstest.B04FieldOfTheDeadOracle, game.EntryWatch{Land: true, YourControl: true}},
	} {
		d := effects.Defs[c.oracle]
		if d == nil {
			t.Fatalf("%s: no catalog definition", c.oracle)
		}
		found := false
		for _, r := range d.Triggered {
			w := r.EntryWatch
			if w.Land == c.want.Land && w.YourControl == c.want.YourControl && fmt.Sprint(w.Subtypes) == fmt.Sprint(c.want.Subtypes) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s declares no %+v entry watch", c.oracle, c.want)
		}
	}
}
