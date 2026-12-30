package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_rendmaw_8680_test.go — #8680's Rendmaw, Creaking
// Nest row: "each player creates a tapped 2/2 black Bird creature token
// with flying. The tokens are goaded for the rest of the game" declares one
// token step for each player (effects.EachPlayerCreatesGoadedBird,
// game.FootprintStep.TokenForEachPlayer). Beside Guardian Project's draw on
// Rendmaw's own entry (seed 12240301's pair) the order can't matter: the
// Birds are tokens, which the Project doesn't see, and the draw touches no
// Bird. Beside Cathars' Crusade it still asks: the Crusade's counters go
// on the Bird its controller makes only if the Bird is there first.

const (
	o8680Rendmaw         = "2207fb3f-45a1-401b-99e9-f75723495c3f"
	o8680GuardianProject = "4f9e07ae-6341-4b46-9f77-f17ab659d266"
	o8680CatharsCrusade  = "cc65ac73-5bef-4ecb-ad8e-39199084c027"
)

func TestRendmawDeclaresABirdForEachPlayer(t *testing.T) {
	d := effects.Defs[o8680Rendmaw]
	if d == nil || len(d.Triggered) != 1 {
		t.Fatalf("Rendmaw: %+v", d)
	}
	fp := d.Triggered[0].Footprint
	if len(fp) != 1 || fp[0].Kind != game.FootprintCreateToken || !fp[0].TokenForEachPlayer || !fp[0].TokenTapped || fp[0].N != 1 {
		t.Fatalf("Rendmaw's row declares %+v, want one tapped token for each player", fp)
	}
}

// o8680CastRendmaw casts Rendmaw beside a permanent of mine that triggers on
// its entry and passes priority until the entry batch has resolved or asks.
// hand is my hand's size before the cast.
func o8680CastRendmaw(t *testing.T, beside, besideType, besideOracle string) (g *game.Game, me *game.Player, hand int) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	effectstest.PushCatalogPermanent(g, me.ID, beside, besideType, besideOracle, false)
	hand = len(me.Hand.Cards)
	effectstest.RfdCast(t, g, "Rendmaw, Creaking Nest", "Legendary Artifact Creature — Scarecrow", o8680Rendmaw, 5, 5)
	return g, me, hand
}

func o8680Birds(g *game.Game) map[uuid.UUID]int {
	out := map[uuid.UUID]int{}
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Bird" && c.IsToken() {
				out[c.Controller]++
			}
		}
	})
	return out
}

func TestRendmawBesideGuardianProjectDoesNotAsk8680(t *testing.T) {
	g, me, hand := o8680CastRendmaw(t, "Guardian Project", "Enchantment", o8680GuardianProject)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("Rendmaw beside Guardian Project asked: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if len(me.Hand.Cards) != hand+1 {
		t.Errorf("hand %d → %d, want Guardian Project's one draw", hand, len(me.Hand.Cards))
	}
	birds := o8680Birds(g)
	for _, p := range g.Seats {
		if birds[p.ID] != 1 {
			t.Errorf("%s has %d Birds, want 1", p.Name, birds[p.ID])
		}
	}
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == "Bird" && c.IsToken() && (!c.Tapped || !c.IsGoadedBy(me.ID)) {
				t.Errorf("a Bird of %s is tapped=%v goaded=%v, want tapped and goaded by Rendmaw's controller", c.Controller, c.Tapped, c.IsGoadedBy(me.ID))
			}
		}
	})
}

func TestRendmawBesideCatharsCrusadeStillAsks8680(t *testing.T) {
	g, _, _ := o8680CastRendmaw(t, "Cathars' Crusade", "Enchantment", o8680CatharsCrusade)
	if c := effectstest.TriggerOrderPrompt(g); c == nil {
		t.Fatal("Rendmaw beside Cathars' Crusade must ask: the Crusade's counters reach my Bird only if it is made first")
	}
}

// With one player gone from the game, that player creates no Bird: the
// step reads who is still in the game as it resolves.
func TestRendmawMakesNoBirdForAPlayerWhoHasLeft8680(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	gone := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	g.WithWriteLock(func() { gone.Eliminated = true })
	effectstest.PushCatalogPermanent(g, me.ID, "Guardian Project", "Enchantment", o8680GuardianProject, false)
	effectstest.RfdCast(t, g, "Rendmaw, Creaking Nest", "Legendary Artifact Creature — Scarecrow", o8680Rendmaw, 5, 5)
	if c := effectstest.TriggerOrderPrompt(g); c != nil {
		t.Fatalf("Rendmaw beside Guardian Project asked: %q", c.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	birds := o8680Birds(g)
	for _, p := range g.Seats {
		want := 1
		if p.ID == gone.ID {
			want = 0
		}
		if birds[p.ID] != want {
			t.Errorf("%s has %d Birds, want %d", p.Name, birds[p.ID], want)
		}
	}
}

// #8680's Charnel Serenade row: the card is exiled with three time counters
// and has suspend, so it is suspended (CR 702.62b) and its upkeep tick is
// suspend's (FootprintRemoveTimeCounterFromSource, #8488). With two or more
// counters the tick beside Phyrexian Arena doesn't ask; the last counter,
// which casts it, still does.
func TestCharnelSerenadeTickBesidePhyrexianArena8680(t *testing.T) {
	for _, c := range []struct {
		counters int
		asks     bool
	}{{3, false}, {2, false}, {1, true}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.PushCatalogPermanent(g, me.ID, "Phyrexian Arena", "Enchantment", o8488PhyrexianArena, false)
		id := uuid.New()
		g.WithWriteLock(func() {
			g.Exile.Cards = append(g.Exile.Cards, game.Card{InstanceID: id, Name: "Charnel Serenade", TypeLine: "Sorcery",
				OracleID: "54c3d8ba-ee7c-4f15-8ee3-e5daf860b428", Owner: me.ID, Controller: me.ID, Counters: map[string]int{game.CounterTime: c.counters}})
		})
		effectstest.BeginUpkeep(t, g, me.ID)
		ch := effectstest.TriggerOrderPrompt(g)
		if asked := ch != nil; asked != c.asks {
			why := ""
			if ch != nil {
				why = ch.TriggerOrderWhy
			}
			t.Errorf("Charnel Serenade with %d time counters beside Phyrexian Arena: asked=%v (%q), want %v", c.counters, asked, why, c.asks)
		}
	}
}
