package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// token_counters_on_changed_tokens_test.go — "create a 0/0 token, then put N
// +1/+1 counters on it" when a replacement changes the token, adds to it or
// gives it to another player. The ruling on Divine Visitation: "Anything else
// specified in the effect creating the token (such as tapped, attacking,
// "That token gains haste," or "Exile that token at end of combat") still
// applies."

const (
	tcctZaxara   = "a9946ea0-bf0e-4c9c-a3c6-21337a5029ab"
	tcctAnomaly  = "644379e7-782e-48e1-9b47-c4dc62e62d85"
	tcctCutpurse = "2ef53e18-0baf-4eee-b671-4c19b464cbfb"
)

func tcctZaxaraCastsForThree(t *testing.T, with func(g *game.Game, me uuid.UUID)) (*game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Zaxara, the Exemplary", "Legendary Creature — Nightmare Hydra", tcctZaxara, 2, 3)
	with(g, me.ID)
	if _, err := effectstest.RprB19Cast(t, g, me, "X Sorcery", "Sorcery", "{X}{G}", "", "{G}{G}{G}{G}", game.CastSpellParams{XValue: 3}); err != nil {
		t.Fatalf("cast X spell: %v", err)
	}
	effectstest.TctSettle(t, g, me.ID)
	return g, me
}

func tcctWantCounters(t *testing.T, g *game.Game, controller uuid.UUID, want int, names ...string) {
	t.Helper()
	for _, name := range names {
		toks := tamlNamed(g, controller, name)
		if len(toks) != 1 {
			t.Fatalf("%d %s tokens, want 1", len(toks), name)
		}
		if n := toks[0].Counters[game.CounterPlusOne]; n != want {
			t.Errorf("the %s has %d +1/+1 counters, want %d", name, n, want)
		}
	}
}

func TestZaxaraPutsTheCountersOnAnAngel(t *testing.T) {
	g, me := tcctZaxaraCastsForThree(t, func(g *game.Game, me uuid.UUID) {
		effectstest.PushTokenReplacementCard(g, tamlVisitation, "Divine Visitation", "Enchantment", me)
	})
	tcctWantCounters(t, g, me.ID, 3, "Angel")
}

func TestZaxaraPutsTheCountersOnTheSquirrelToo(t *testing.T) {
	g, me := tcctZaxaraCastsForThree(t, func(g *game.Game, me uuid.UUID) {
		tamlPut(g, me, tamlChatterfang, "Chatterfang, Squirrel General", 3, 3)
	})
	tcctWantCounters(t, g, me.ID, 3, "Hydra", "Squirrel")
}

func TestZaxaraPutsTheCountersOnAStolenHydra(t *testing.T) {
	var thief uuid.UUID
	g, _ := tcctZaxaraCastsForThree(t, func(g *game.Game, me uuid.UUID) {
		thief = g.Seats[1].ID
		effectstest.CastFlashPermanentInPlace(t, g, thief, "Crafty Cutpurse", "Creature — Human Pirate", tcctCutpurse)
		effectstest.TctSettle(t, g, thief)
	})
	tcctWantCounters(t, g, thief, 3, "Hydra")
}

// The Fractal makers share one body: Fractal Anomaly, X the cards you've
// drawn this turn.
func TestFractalMakersPutTheCountersOnAnAngel(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	drawn := g.TurnTallyFor(me.ID).CardsDrawn
	effectstest.PushTokenReplacementCard(g, tamlVisitation, "Divine Visitation", "Enchantment", me.ID)
	if drawn == 0 {
		g.WithWriteLock(func() { _ = g.DrawNForEffect(me.ID, 2) })
		drawn = 2
	}
	if _, err := effectstest.RprB19Cast(t, g, me, "Fractal Anomaly", "Instant", "{U}", tcctAnomaly, "{U}", game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.TctSettle(t, g, me.ID)
	tcctWantCounters(t, g, me.ID, drawn, "Angel")
}

// A game saved before #9531 between the two steps: the token is made and the
// step record holds the event cursor and N. The second step still puts the
// counters on, and does nothing without a record.
func TestFractalCountersOfAGameSavedBetweenTheSteps(t *testing.T) {
	const key = "fractal-anomaly/fractal"
	for _, saved := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		steps := effects.SocB8FractalWithCountersSteps(key, func(*effects.Context) int { return 4 })
		g.WithWriteLock(func() {
			ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: me.ID})
			if saved {
				ctx.RecordStep(key, nil, int(effects.B25LastEventSeq(g)), 4)
			}
			if err := g.CreateTokenForEffect(me.ID, effects.TokenCard("0/0 green and blue Fractal"), 1); err != nil {
				t.Fatal(err)
			}
			if err := steps[1].Apply(ctx); err != nil {
				t.Fatal(err)
			}
		})
		want := 0
		if saved {
			want = 4
		}
		tcctWantCounters(t, g, me.ID, want, "Fractal")
	}
}
