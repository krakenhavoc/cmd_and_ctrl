package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_draw_that_many_8680_test.go — #8680 (data124, seed
// 12240101 r9–r10): Cold-Eyed Selkie's "you may draw that many cards" was a
// closure, so every batch it was in asked "The game can't yet compare
// Cold-Eyed Selkie's trigger with the others". It is effects.DrawThatMany
// now (FootprintDraw, AmountFromEvent), and Starwinder shares it.

// selkieBoard puts the named catalog cards under the first seat, every seat
// on "when it matters", in my main phase, and returns their ids in order.
func selkieBoard(t *testing.T, names ...string) (g *game.Game, me, opp *game.Player, ids []uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	for _, n := range names {
		o := effectstest.OracleByName(n)
		if o == "" {
			t.Fatalf("no catalog row for %s", n)
		}
		ids = append(ids, effectstest.PushCatalogPermanent(g, me.ID, n, "Creature — Merfolk Rogue", o, false))
	}
	for i := 0; i < 10; i++ {
		me.Library.PushTop(game.NewCard("Island", me.ID))
		opp.Library.PushTop(game.NewCard("Island", opp.ID))
	}
	return g, me, opp, ids
}

// hit emits one combat damage event per source at the opponent, in one
// batch, and plays it out.
func hit8680(t *testing.T, g *game.Game, opp *game.Player, n int, sources ...uuid.UUID) *game.PendingChoice {
	t.Helper()
	g.WithWriteLock(func() {
		for _, s := range sources {
			g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: s, Target: opp.ID, Amount: n, Combat: true})
		}
	})
	return settle8833(t, g)
}

func treasures8680(g *game.Game, me *game.Player) (n int) {
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Treasure" {
			n++
		}
	}
	return n
}

// Two creatures hit, Old Gnawbone makes Treasures for each and the Selkie
// may draw two: the Treasures are counted off the damage already dealt and
// the draw off the Selkie's, so no order shows.
func TestColdEyedSelkieBesideOldGnawboneDoesNotAsk(t *testing.T) {
	g, me, opp, ids := selkieBoard(t, "Cold-Eyed Selkie", "Old Gnawbone")
	hand := me.Hand.Size()
	if asked := hit8680(t, g, opp, 2, ids...); asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if got := me.Hand.Size() - hand; got != 2 {
		t.Errorf("drew %d, want the Selkie's 2", got)
	}
	if got := treasures8680(g, me); got != 4 {
		t.Errorf("%d Treasures, want 2 for each hit", got)
	}
}

// Starwinder shares the step: the Selkie and both of Starwinder's draws,
// each the damage its creature dealt, are one player's optional draws, and
// none of them reads the others.
func TestColdEyedSelkieBesideStarwinderDoesNotAsk(t *testing.T) {
	g, me, opp, ids := selkieBoard(t, "Cold-Eyed Selkie", "Starwinder")
	hand := me.Hand.Size()
	if asked := hit8680(t, g, opp, 2, ids...); asked != nil {
		t.Fatalf("asked: %q", asked.TriggerOrderWhy)
	}
	if got := me.Hand.Size() - hand; got != 6 {
		t.Errorf("drew %d, want 2 + 2 + 2", got)
	}
}

// Beside Jeskai Shrinekeeper's draw it still asks, now for a real reason:
// the Shrinekeeper's card is seen before the Selkie's "you may" (#7821).
func TestColdEyedSelkieBesideAnotherDrawStillAsks(t *testing.T) {
	g, _, opp, ids := selkieBoard(t, "Cold-Eyed Selkie", "Jeskai Shrinekeeper")
	asked := hit8680(t, g, opp, 2, ids...)
	if asked == nil {
		t.Fatal("didn't ask: the Shrinekeeper's draw can inform the Selkie's \"you may\"")
	}
	if want := "Cold-Eyed Selkie's \"you may\" is decided as it resolves"; !strings.Contains(asked.TriggerOrderWhy, want) {
		t.Errorf("asked %q, want %q", asked.TriggerOrderWhy, want)
	}
}

// Different amounts still ask: Starwinder's three cards for its own hit
// can be seen before the Selkie's "you may" for its one, or not, so the
// two orders aren't the same decisions (#7821's "the same number").
func TestColdEyedSelkieBesideALargerDrawThatManyStillAsks(t *testing.T) {
	g, _, opp, ids := selkieBoard(t, "Cold-Eyed Selkie", "Starwinder")
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: ids[0], Target: opp.ID, Amount: 1, Combat: true})
		g.EmitEvent(game.Event{Kind: game.EventDealDamage, Source: ids[1], Target: opp.ID, Amount: 3, Combat: true})
	})
	asked := settle8833(t, g)
	if asked == nil {
		t.Fatal("didn't ask: a draw of 3 can inform a \"you may\" draw of 1")
	}
	if want := "is decided as it resolves"; !strings.Contains(asked.TriggerOrderWhy, want) {
		t.Errorf("asked %q, want %q", asked.TriggerOrderWhy, want)
	}
}
