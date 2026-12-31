package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_8657_test.go — #8657 (trig94): Inversion
// Behemoth's switch, Octavia's base 8/8 and Patron of the Vein's exile and
// counters are declared steps, so a batch beside them that touches nothing
// they touch no longer asks for an order.

func TestThe8657RowsDeclareAFootprint(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name string
		row  int
		want []game.FootprintKind
	}{
		{"Inversion Behemoth", 0, []game.FootprintKind{game.FootprintSwitchTargetsPT}},
		{"Octavia, Living Thesis", 1, []game.FootprintKind{game.FootprintBasePTTargets}},
		{"Patron of the Vein", 1, []game.FootprintKind{game.FootprintExileDeadCard, game.FootprintCounterOnEachSubtype}},
		// The audit's siblings: the same closures on other cards.
		{"Crookclaw Transmuter", 0, []game.FootprintKind{game.FootprintSwitchTargetsPT}},
		{"Curse of Clinging Webs", 0, []game.FootprintKind{game.FootprintExileDeadCard, game.FootprintCreateToken}},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) <= c.row || len(rows[c.row].Footprint) != len(c.want) {
			t.Errorf("%s: %d rows, want row %d to declare %v", c.name, len(rows), c.row, c.want)
			continue
		}
		for i, k := range c.want {
			if got := rows[c.row].Footprint[i].Kind; got != k {
				t.Errorf("%s: step %d is %q, want %q", c.name, i, got, k)
			}
		}
	}
}

// settle8657 passes priority until the stack and the pending triggers are
// empty, answering each target pick with pick, and returns the first order
// prompt it met.
func settle8657(t *testing.T, g *game.Game, chooser uuid.UUID, pick uuid.UUID) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		if p := effectstest.LatestPickTarget(g, chooser); p != nil {
			if err := g.ResolvePickTarget(p.ID, chooser, game.TargetRef{Kind: game.TargetCard, ID: pick}); err != nil {
				t.Fatalf("pick: %v", err)
			}
			continue
		}
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			if first == nil {
				cp := *c
				first = &cp
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) && len(g.PendingTriggers) == 0 {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

func cardOf8657(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var out game.Card
	var ok bool
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				out, ok = c, true
			}
		}
	})
	return out, ok
}

// Seed 9400201 t12: an opponent's creature with a counter dies beside
// Patron of the Vein and Village Pillagers. The exile, the counters on my
// Vampires and the Treasure touch nothing the others read.
func TestPatronOfTheVeinBesideAPillagersTreasureDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	patron := effectstest.B21Push(g, me.ID, "Patron of the Vein", "Creature — Vampire Shaman", effectstest.OracleByName("Patron of the Vein"), 4, 4)
	effectstest.B21Push(g, me.ID, "Village Pillagers", "Creature — Human Rogue", effectstest.OracleByName("Village Pillagers"), 2, 2)
	bear := effectstest.B21Push(g, opp.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == bear {
				c.Counters = map[string]int{game.CounterPlusOne: 1}
			}
		}
	})
	treasures := treasuresOf(g, me.ID)
	effectstest.ToMain(t, g)
	wipe(g, bear)
	if c := settle8657(t, g, me.ID, uuid.Nil); c != nil {
		t.Fatalf("asked for an order: %q", c.TriggerOrderWhy)
	}
	if z := g.FindCardZoneForEffect(bear); z == nil || z.Kind != game.ZoneExile {
		t.Errorf("the dead Bear is in %v, want exile", z)
	}
	if c, _ := cardOf8657(g, patron); c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("Patron has %d +1/+1 counters, want 1", c.Counters[game.CounterPlusOne])
	}
	if got := treasuresOf(g, me.ID) - treasures; got != 1 {
		t.Errorf("%d Treasures, want 1", got)
	}
}

// Seed 9400101 t10: an instant cast beside Octavia and Talrand. Octavia's
// base 8/8 of an opponent's creature and Talrand's Drake touch nothing the
// other reads: a Drake created later can't be the target.
func TestOctaviaBesideTalrandsDrakeDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.B21Push(g, me.ID, "Octavia, Living Thesis", "Legendary Creature — Elf Wizard", effectstest.OracleByName("Octavia, Living Thesis"), 3, 3)
	effectstest.B21Push(g, me.ID, "Talrand, Sky Summoner", "Legendary Creature — Merfolk Wizard", effectstest.OracleByName("Talrand, Sky Summoner"), 2, 2)
	bear := effectstest.B21Push(g, opp.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	effectstest.ToMain(t, g)
	effectstest.CastWithCost(t, g, "An Instant", "Instant", "{0}", "")
	if c := settle8657(t, g, me.ID, bear); c != nil {
		t.Fatalf("asked for an order: %q", c.TriggerOrderWhy)
	}
	if c, ok := cardOf8657(g, bear); !ok || c.CurrentPower() != 8 || c.CurrentToughness() != 8 {
		t.Errorf("the Bear is %d/%d, want 8/8", c.CurrentPower(), c.CurrentToughness())
	}
	drakes := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Drake") {
				drakes++
			}
		}
	})
	if drakes != 1 {
		t.Errorf("%d Drakes, want 1", drakes)
	}
}
