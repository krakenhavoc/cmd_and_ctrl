package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_order_death_drains_8719_test.go — #8719 (the trig100 audit of
// lifegain and drain triggers). "Target opponent loses N life and you gain
// N life" was a shared helper with no footprint, so Vein Ripper and
// Vengeful Bloodwitch asked for an order beside every other drain when a
// creature died.

// t8719Settle resolves the stack, each player target the next seat, and
// returns the first order prompt.
func t8719Settle(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var first *game.PendingChoice
	for i := 0; i < 64; i++ {
		if len(g.PendingChoices) > 0 {
			c := g.PendingChoices[0]
			var err error
			switch c.Kind {
			case game.PendingChoiceTriggerOrder:
				if first == nil {
					cp := *c
					first = &cp
				}
				err = g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs)
			case game.PendingChoicePickTarget:
				err = g.ResolvePickTarget(c.ID, c.Chooser, game.TargetRef{Kind: game.TargetPlayer, ID: next.ID})
			default:
				t.Fatalf("a %q prompt this test cannot answer", c.Kind)
			}
			if err != nil {
				t.Fatalf("answering %q: %v", c.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return first
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("pass %d: %v", i, err)
		}
	}
	t.Fatal("the stack did not settle")
	return nil
}

// One of my creatures dies beside each pair of drains. Each drain targets
// the next seat; neither order changes a life total, so none asks.
func TestDeathDrainPairsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		pair             [2]string
		myLife, nextLife int
	}{
		// Blood Artist 1 + Vein Ripper 2 at the next seat; I gain 3.
		{[2]string{"Vein Ripper", "Blood Artist"}, 43, 37},
		// Zulaport drains each opponent 1; Bloodwitch the next seat 1 more.
		{[2]string{"Vengeful Bloodwitch", "Zulaport Cutthroat"}, 42, 38},
		{[2]string{"Vein Ripper", "Vengeful Bloodwitch"}, 43, 37},
		{[2]string{"Vein Ripper", "Cruel Celebrant"}, 43, 37},
	} {
		t.Run(tc.pair[0]+"+"+tc.pair[1], func(t *testing.T) {
			g, me := t8616Game(t)
			for _, n := range tc.pair {
				o := effectstest.OracleByName(n)
				if o == "" {
					t.Fatalf("no catalog row for %s", n)
				}
				effectstest.PushCatalogPermanent(g, me.ID, n, "Creature — Vampire", o, false)
			}
			effectstest.ToMain(t, g)
			bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
			g.WithWriteLock(func() {
				if err := g.DestroyPermanentForEffect(bear); err != nil {
					t.Fatal(err)
				}
			})
			if ch := t8719Settle(t, g); ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			if me.Life != tc.myLife || next.Life != tc.nextLife {
				t.Errorf("life %d and %d, want %d and %d", me.Life, next.Life, tc.myLife, tc.nextLife)
			}
		})
	}
}

// The step resolves as the helper did: the target loses N and the
// trigger's controller gains N.
func TestVeinRipperDrainsItsTarget(t *testing.T) {
	g, me := t8616Game(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Vein Ripper", "Creature — Vampire Assassin", effectstest.OracleByName("Vein Ripper"), false)
	effectstest.ToMain(t, g)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(bear); err != nil {
			t.Fatal(err)
		}
	})
	t8719Settle(t, g)
	next := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if me.Life != 42 || next.Life != 38 {
		t.Errorf("life %d and %d, want 42 and 38", me.Life, next.Life)
	}
}
