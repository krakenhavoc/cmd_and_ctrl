package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_8033_test.go — #8033: "you get an experience
// counter" is the declared GetPlayerCounters step, so Meren of Clan Nel
// Toth's counter beside another death trigger goes on with no CR 603.3b
// prompt.

const (
	meren8033        = "0310dfdb-0498-488d-9f1a-279f8239e024"
	allWillBeOne8033 = "477374dc-042c-48f7-9ebe-99c15d8ae04f"
)

// Every row that gives its controller one experience counter and nothing
// else declares it.
func TestExperienceCounterRowsDeclareTheirStep(t *testing.T) {
	for _, c := range []struct{ name, oracle string }{
		{"Meren of Clan Nel Toth", meren8033},
		{"Mizzix of the Izmagnus", "f787c6cf-a4ff-487b-a7b0-0f516e68510a"},
		{"Daxos the Returned", "8a9e8f60-eb13-4ae8-82df-d4c46da74451"},
	} {
		rows := game.CatalogTriggers(c.oracle)
		if len(rows) == 0 {
			t.Errorf("%s: no catalog triggers (oracle id?)", c.name)
			continue
		}
		found := false
		for _, r := range rows {
			for _, s := range r.Footprint {
				if s.Kind == game.FootprintPlayerCounter && s.Counter == game.CounterExperience && s.N == 1 && len(r.Footprint) == 1 {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s: no row declares one experience counter", c.name)
		}
	}
}

// merenBoard is Meren and the creature that dies beside her.
func merenBoard(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	effectstest.PushCatalogPermanent(g, me.ID, "Meren of Clan Nel Toth", "Legendary Creature — Human Shaman", meren8033, false)
	for range 10 {
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Island", TypeLine: "Basic Land — Island", Owner: me.ID, Controller: me.ID})
	}
}

func TestMerenBesideStitchersSupplierDoesNotAsk(t *testing.T) {
	for deaths := 1; deaths <= 3; deaths++ {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		merenBoard(t, g, me)
		var victims []uuid.UUID
		victims = append(victims, effectstest.PushCatalogPermanent(g, me.ID, "Stitcher's Supplier", "Creature — Zombie", effectstest.B05StitchersSupplierOracle, false))
		for len(victims) < deaths {
			victims = append(victims, effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false))
		}
		library := len(me.Library.Cards)
		wipe(g, victims...)
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("%d deaths: asked for an order: %q", deaths, ch.TriggerOrderWhy)
		}
		effectstest.SettleWithoutPrompts(t, g)
		if got := me.Counters[game.CounterExperience]; got != deaths {
			t.Errorf("%d deaths: %d experience counters", deaths, got)
		}
		if got := library - len(me.Library.Cards); got != 3 {
			t.Errorf("%d deaths: milled %d, want 3", deaths, got)
		}
	}
}

func TestMerenBesideSkullclampDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	merenBoard(t, g, me)
	bear := effectstest.PushCatalogPermanent(g, me.ID, "Bear", "Creature — Bear", "", false)
	clamp := effectstest.PushCatalogPermanent(g, me.ID, "Skullclamp", "Artifact — Equipment", effectstest.SkullclampOracle, false)
	g.WithWriteLock(func() {
		if err := g.AttachForEffect(clamp, game.TargetRef{Kind: game.TargetCard, ID: bear}); err != nil {
			t.Fatal(err)
		}
	})
	hand := len(me.Hand.Cards)
	wipe(g, bear)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := me.Counters[game.CounterExperience]; got != 1 {
		t.Errorf("%d experience counters, want 1", got)
	}
	if got := len(me.Hand.Cards) - hand; got != 2 {
		t.Errorf("drew %d, want 2", got)
	}
}

// A watcher of a player getting counters keeps the prompt: All Will Be
// One's damage goes on the stack between the batch's items.
func TestMerenBesideAPlayerCounterWatcherStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	merenBoard(t, g, me)
	effectstest.PushCatalogPermanent(g, me.ID, "All Will Be One", "Enchantment", allWillBeOne8033, false)
	supplier := effectstest.PushCatalogPermanent(g, me.ID, "Stitcher's Supplier", "Creature — Zombie", effectstest.B05StitchersSupplierOracle, false)
	before := promptsByReason(t, game.TriggerOrderReasonReactor)
	wipe(g, supplier)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("All Will Be One watches the experience counter: the batch must ask")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
		t.Errorf("counted %v under reactor, want 1", got)
	}
}
