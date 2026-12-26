package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_draw_watcher_8152_test.go — #8152, ADR 0018's
// fifty-eighth amendment: Spiteful Visions' "whenever a player draws a
// card, this enchantment deals 1 damage to that player" is a Do of
// DamageThePlayerWhoDrew, and the reactor rule sets aside a described draw
// watcher, reading the triggers it would add as more items of the batch.
// A draw step under Spiteful Visions no longer asks its controller to
// order the damage and the extra draw.

// spitefulDrawStep makes it who's draw step under Spiteful Visions: the
// turn-based draw (CR 504.1), then the beginning of the step. It returns
// the order prompt the batch raises, if any.
func spitefulDrawStep(t *testing.T, g *game.Game, who *game.Player) *game.PendingChoice {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(who.ID, 1); err != nil {
			t.Fatalf("draw: %v", err)
		}
		g.EmitEvent(game.Event{Kind: game.EventBeginDrawStep, Actor: who.ID})
	})
	return effectstest.SettleUntilOrderPrompt(t, g)
}

func TestSpitefulVisionsDamageDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Spiteful Visions"))
	if len(rows) != 2 {
		t.Fatalf("Spiteful Visions: %d rows, want 2", len(rows))
	}
	if fp := rows[1].Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintDamageDrawer || fp[0].N != 1 {
		t.Errorf("Spiteful Visions' damage row: %+v, want 1 damage to the player who drew", fp)
	}
}

// On an opponent's draw step and on my own: the drawer draws two and
// takes 1 damage for each, in any order, and nothing asks.
func TestSpitefulVisionsDrawStepDoesNotAsk(t *testing.T) {
	for _, own := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		drawer := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
		if own {
			drawer = me
		}
		pushDrawStepCard(t, g, me, "Spiteful Visions")
		effectstest.SettleWithoutPrompts(t, g)
		hand, life := drawer.Hand.Size(), drawer.Life
		if ch := spitefulDrawStep(t, g, drawer); ch != nil {
			t.Fatalf("own %v: a trigger-order prompt opened (why %q)", own, ch.TriggerOrderWhy)
		}
		effectstest.SettleWithoutPrompts(t, g)
		if got := drawer.Hand.Size() - hand; got != 2 {
			t.Errorf("own %v: the drawer drew %d, want 2", own, got)
		}
		if got := life - drawer.Life; got != 2 {
			t.Errorf("own %v: the drawer took %d, want 2", own, got)
		}
	}
}

// Where the order can show it still asks: a drawer the damage could
// eliminate, and a second draw watcher whose row isn't described
// (Kederekt Parasite's "you may", read off a red permanent).
func TestSpitefulVisionsDrawStepStillAsksWhereTheOrderShows(t *testing.T) {
	for _, c := range []struct {
		name  string
		setup func(g *game.Game, me, drawer *game.Player)
	}{
		{"the drawer is at 2 life", func(_ *game.Game, _, drawer *game.Player) {
			drawer.Life = 2
		}},
		{"Kederekt Parasite watches the draws", func(g *game.Game, me, _ *game.Player) {
			effectstest.PushCatalogPermanent(g, me.ID, "Kederekt Parasite", "Creature — Horror", effectstest.OracleByName("Kederekt Parasite"), false)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			drawer := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			pushDrawStepCard(t, g, me, "Spiteful Visions")
			c.setup(g, me, drawer)
			effectstest.SettleWithoutPrompts(t, g)
			ch := spitefulDrawStep(t, g, drawer)
			if ch == nil {
				t.Fatal("no prompt, want one")
			}
			t.Logf("%q", ch.TriggerOrderWhy)
		})
	}
}
