package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_footprints_trig156_test.go — #10049 (trig156):
// closures trig154's audit found with no footprint, so their batches
// asked "can't yet compare". Thopter Spy Network's upkeep Thopter (seed
// 154204 T9) is an If on the board now. Beside Padeem's draw (the audit's
// batch) it still asks, for Padeem's own board "if"; beside an upkeep
// trigger that reads no permanent it no longer does.

func TestTrig156RowsDeclareFootprints(t *testing.T) {
	for _, c := range []struct {
		name string
		want []game.FootprintKind
	}{
		{"Thopter Spy Network", []game.FootprintKind{game.FootprintCondition, game.FootprintCreateToken}},
		{"Person of Interest", []game.FootprintKind{game.FootprintKeywordOnSource, game.FootprintCreateToken}},
		{"Barbed Servitor", []game.FootprintKind{game.FootprintKeywordOnSource}},
		{"Frantic Scapegoat", []game.FootprintKind{game.FootprintKeywordOnSource}},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) == 0 {
			t.Errorf("%s: no rows", c.name)
			continue
		}
		var got []game.FootprintKind
		for _, s := range rows[0].Footprint {
			got = append(got, s.Kind)
		}
		if len(got) != len(c.want) {
			t.Errorf("%s: footprint %v, want %v", c.name, got, c.want)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: footprint %v, want %v", c.name, got, c.want)
			}
		}
	}
}

// Thopter Spy Network beside Phyrexian Arena's draw and life loss: the
// Thopter changes no player's library or life, and the draw no permanent.
// On develop it asked "can't yet compare".
func TestThopterSpyNetworkBesidePhyrexianArenaDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Thopter Spy Network", "Enchantment", effectstest.OracleByName("Thopter Spy Network"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Arena", "Enchantment", effectstest.OracleByName("Phyrexian Arena"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
	hand, life := me.Hand.Size(), me.Life
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := me.Hand.Size(); got != hand+1 {
		t.Errorf("hand %d → %d, want the Arena's draw", hand, got)
	}
	if me.Life != life-1 {
		t.Errorf("life %d → %d, want the Arena's 1", life, me.Life)
	}
	if got := effectstest.CountOnBattlefield(g, "Thopter", me.ID); got != 1 {
		t.Errorf("%d Thopters, want 1", got)
	}
}

// With no artifact left as it resolves, the intervening "if" makes no
// Thopter (CR 603.4).
func TestThopterSpyNetworkMakesNoThopterWithoutAnArtifact(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Thopter Spy Network", "Enchantment", effectstest.OracleByName("Thopter Spy Network"), false)
	rock := effectstest.PushCatalogPermanent(g, me.ID, "Rock", "Artifact", "", false)
	effectstest.AdvanceToUpkeepOf(t, g, 0)
	if len(g.StackMeta) == 0 {
		t.Fatal("the Network didn't trigger with an artifact")
	}
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(rock); err != nil {
			t.Fatal(err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountOnBattlefield(g, "Thopter", me.ID); got != 0 {
		t.Errorf("%d Thopters, want none", got)
	}
}

// tTrig156Enters puts a copy of the named card onto my battlefield beside
// the watcher (Purphoros, God of the Forge or Soul Warden), and returns the
// order prompt, if any.
func tTrig156Enters(t *testing.T, name, typeLine, watcher string) (*game.PendingChoice, *game.Game) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	if watcher == "Soul Warden" {
		effectstest.PushCatalogPermanent(g, me.ID, watcher, "Creature — Human Cleric", effectstest.OracleByName(watcher), false)
	} else {
		effectstest.PushCatalogPermanent(g, me.ID, "Purphoros, God of the Forge", "Legendary Enchantment Creature — God", t65PurphorosOracle, false)
	}
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(me.ID, game.Card{Name: name, TypeLine: typeLine, OracleID: effectstest.OracleByName(name), Power: 2, Toughness: 2}, 1); err != nil {
			t.Fatal(err)
		}
	})
	return effectstest.SettleUntilOrderPrompt(t, g), g
}

func suspectedTrig156(g *game.Game, name string) bool {
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			return c.Suspected
		}
	}
	return false
}

// Barbed Servitor suspects itself beside Soul Warden's gain: the same in
// every order. On develop it asked "can't yet compare". (Beside
// Purphoros it still asks: its own "whenever this creature is dealt
// damage" row is an undeclared damage watcher.)
func TestBarbedServitorBesideSoulWardenDoesNotAsk(t *testing.T) {
	ch, g := tTrig156Enters(t, "Barbed Servitor", "Token Artifact Creature — Phyrexian Construct", "Soul Warden")
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	life := effectstest.NewCatalogGame(t).Seats[0].Life
	if !suspectedTrig156(g, "Barbed Servitor") {
		t.Error("Barbed Servitor isn't suspected")
	}
	if got := g.Seats[0].Life; got != life+1 {
		t.Errorf("life %d → %d, want Soul Warden's 1", life, got)
	}
}

// Person of Interest (the audit's 154002 T6) now has a footprint, so it is
// compared: its Detective makes Purphoros trigger again, which still asks
// for #9791's reactor reason, not "can't yet compare".
func TestPersonOfInterestBesidePurphorosIsCompared(t *testing.T) {
	ch, g := tTrig156Enters(t, "Person of Interest", "Token Creature — Human Rogue", "Purphoros")
	if ch != nil && strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Fatalf("still can't compare it: %q", ch.TriggerOrderWhy)
	}
	if ch != nil {
		if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, ch.TriggerOrderIDs); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.SettleWithoutPrompts(t, g)
	if !suspectedTrig156(g, "Person of Interest") {
		t.Error("Person of Interest isn't suspected")
	}
	if got := effectstest.CountOnBattlefield(g, "Detective", g.Seats[0].ID); got != 1 {
		t.Errorf("%d Detectives, want 1", got)
	}
}
