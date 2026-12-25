package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_dies_returns_8284_test.go — #8284, ADR 0018's
// thirty-sixth amendment: undying's and persist's return (CR 702.93a,
// CR 702.79a) declares its footprint, so a sweeper over an undying or
// persist creature beside another death trigger asks for an order only
// when the order can change something.

const (
	bloodArtistOracle   = "310f141c-7f37-4729-aed6-dd9c09db448d"
	youngWolfOracle     = "8b492764-10b6-4506-be11-22daa9220a91"
	mikaeusOracle       = "5d27c63e-d1ef-48af-b51d-01ebc6daeac9"
	impactTremorsOracle = "9242cd3e-1a71-4700-8182-9c1005616033"
)

// pushDiesReturner seeds a creature with no catalog row and the given
// dies keywords, as a deck's vanilla persist or undying creature is.
func pushDiesReturner(g *game.Game, owner uuid.UUID, name string, power, toughness int, keywords ...string) uuid.UUID {
	return effectstest.PushDiesKeywordCreature(g, owner, name, power, toughness, keywords...)
}

// wrath casts Wrath of God for the active seat and passes until an order
// prompt opens or the stack is empty, answering Blood Artist's targets
// with the first opponent.
func wrath(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	effectstest.CastCatalogSpell(t, g, "Wrath of God", "Sorcery", effectstest.WrathOfGodOracle, nil)
	for i := 0; i < 64; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return ch
		}
		if pickBloodArtistTarget(t, g) {
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return nil
		}
		if err := g.PassPriority(); err != nil {
			if pickBloodArtistTarget(t, g) {
				continue
			}
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the wrath did not settle")
	return nil
}

func pickBloodArtistTarget(t *testing.T, g *game.Game) bool {
	t.Helper()
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoicePickTarget {
			if err := g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: g.Seats[1].ID}); err != nil {
				t.Fatalf("Blood Artist's target: %v", err)
			}
			return true
		}
	}
	return false
}

// The issue's board: Wrath of God over Blood Artist, Young Wolf and two
// Bears. Young Wolf's return brings back a creature with no ability but
// undying, and the drains read no permanent, so every order is the same
// game: no prompt, and the wolf comes back with its counter.
func TestASweeperOverYoungWolfAndBloodArtistDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	wolf := effectstest.PushCatalogPermanent(g, me.ID, "Young Wolf", "Creature — Wolf", youngWolfOracle, false)
	effectstest.PushVanillaCreature(g, me.ID, "Bear A", 2, 2)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	effectstest.ToMain(t, g)
	life, oppLife := me.Life, opp.Life

	if ch := wrath(t, g); ch != nil {
		t.Fatalf("Young Wolf's return beside Blood Artist's drains asked: %q", ch.TriggerOrderWhy)
	}
	c, ok := effectstest.BattlefieldCard(g, wolf)
	if !ok || c.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("Young Wolf is not back with a +1/+1 counter: %+v (on battlefield %v)", c.Counters, ok)
	}
	// Four creatures died; the wolf came back after them.
	if me.Life != life+4 || opp.Life != oppLife-4 {
		t.Errorf("life %d → %d and %d → %d, want +4 and -4", life, me.Life, oppLife, opp.Life)
	}
}

// Two undying creatures with nothing else: two returns from one
// graveyard reach the same board in either order.
func TestTwoUndyingReturnsDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	a := effectstest.PushCatalogPermanent(g, me.ID, "Young Wolf", "Creature — Wolf", youngWolfOracle, false)
	b := pushDiesReturner(g, me.ID, "Undying Bear", 2, 2, game.KeywordUndying)
	effectstest.ToMain(t, g)
	if ch := wrath(t, g); ch != nil {
		t.Fatalf("two plain undying returns asked: %q", ch.TriggerOrderWhy)
	}
	for _, id := range []uuid.UUID{a, b} {
		if c, ok := effectstest.BattlefieldCard(g, id); !ok || c.Counters[game.CounterPlusOne] != 1 {
			t.Errorf("%s is not back with a +1/+1 counter", id)
		}
	}
}

// The order still shows where it can.
func TestDiesReturnsStillAskWhenTheOrderShows(t *testing.T) {
	t.Run("undying and persist on one creature return it once", func(t *testing.T) {
		// Mikaeus, the Unhallowed grants undying to the persist Bear, and
		// the grant is in its last-known abilities (CR 603.10a), so both
		// trigger. Whichever resolves first returns it, with its counter;
		// the other finds a new object and does nothing (CR 400.7e).
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Mikaeus, the Unhallowed", "Legendary Creature — Zombie Cleric", mikaeusOracle, false)
		pushDiesReturner(g, me.ID, "Persist Bear", 2, 2, game.KeywordPersist)
		effectstest.ToMain(t, g)
		ch := wrath(t, g)
		if ch == nil {
			t.Fatal("undying and persist returning one card must ask")
		}
		if ch.TriggerOrderWhy != "These triggers both change Persist Bear." {
			t.Errorf("the prompt says %q", ch.TriggerOrderWhy)
		}
	})
	t.Run("an entry watcher sees each return", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", impactTremorsOracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
		effectstest.PushCatalogPermanent(g, me.ID, "Young Wolf", "Creature — Wolf", youngWolfOracle, false)
		effectstest.ToMain(t, g)
		ch := wrath(t, g)
		if ch == nil {
			t.Fatal("Impact Tremors watches the wolf enter: the prompt must stay")
		}
		if ch.TriggerOrderWhy != "Impact Tremors watches permanents entering the battlefield." {
			t.Errorf("the prompt says %q", ch.TriggerOrderWhy)
		}
	})
	t.Run("a persist creature its counter kills is not described", func(t *testing.T) {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
		pushDiesReturner(g, me.ID, "Persist Elf", 1, 1, game.KeywordPersist)
		effectstest.ToMain(t, g)
		if ch := wrath(t, g); ch == nil {
			t.Fatal("a 1/1 persist creature dies again as it returns: the batch must ask")
		}
	})
}
