package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_hornet_nest_10105_test.go — #10105: Hornet Nest's
// "create that many 1/1 green Insect creature tokens with flying and
// deathtouch" was a closure, so a batch beside it asked "can't compare
// Hornet Nest's trigger" (trig160's audit, seed 160209 T9). It is now
// CreateThatManyTokens.

// h10105Damaged has seat 0's Hornet Nest and Ripjaw Raptor (and any other
// catalog permanents named) take 2 damage each from one source in one
// damage instance, and returns the order prompt, if any.
func h10105Damaged(t *testing.T, extra ...[2]string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[0], g.Seats[1]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	nest := effectstest.B12Push(g, me.ID, "Hornet Nest", "Creature — Insect", effectstest.OracleByName("Hornet Nest"), 0, 2)
	rip := effectstest.B12Push(g, me.ID, "Ripjaw Raptor", "Creature — Dinosaur", effectstest.OracleByName("Ripjaw Raptor"), 4, 5)
	for _, e := range extra {
		effectstest.PushCatalogPermanent(g, me.ID, e[0], e[1], effectstest.OracleByName(e[0]), false)
	}
	src := effectstest.Pr7Creature(g, opp.ID, "Source", 1, "R")
	g.WithWriteLock(func() {
		_ = g.DamageInstanceForEffect(func() error {
			_ = g.DealDamageToCreatureForEffect(src, nest, 1)
			return g.DealDamageToCreatureForEffect(src, rip, 2)
		})
	})
	g.RunStateChecksForTest()
	return g, me, effectstest.TriggerOrderPromptFor(g, me.ID)
}

func h10105Insects(g *game.Game, me *game.Player) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtypeWord("Insect") {
			n++
		}
	}
	return n
}

// Hornet Nest's Insects beside Ripjaw Raptor's draw: the number was fixed
// as the trigger was put on the stack, and the draw touches no Insect. On
// develop it asked "can't compare Hornet Nest's trigger".
func TestHornetNestsInsectsBesideRipjawRaptorsDrawDoNotAsk(t *testing.T) {
	g, me, ch := h10105Damaged(t)
	if ch != nil {
		t.Fatalf("Hornet Nest beside Ripjaw Raptor's draw asked: %q", ch.TriggerOrderWhy)
	}
	hand := len(me.Hand.Cards)
	effectstest.PassPriorityAroundTable(t, g)
	if n := h10105Insects(g, me); n != 1 {
		t.Errorf("%d Insects, want 1 (the Nest took 1 damage)", n)
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand %d, want %d (Ripjaw's draw)", got, hand+1)
	}
}

// The counter-case: Marauding Raptor watches creatures entering under its
// controller, so the Insects beside the draw still ask, and for the watch.
func TestHornetNestsInsectsStillAskBesideACreatureEntryWatcher(t *testing.T) {
	_, _, ch := h10105Damaged(t, [2]string{"Marauding Raptor", "Creature — Dinosaur"})
	if ch == nil {
		t.Fatal("Hornet Nest beside Marauding Raptor must ask")
	}
	if strings.Contains(ch.TriggerOrderWhy, "can't yet compare") {
		t.Errorf("asked because the check can't read a trigger: %q", ch.TriggerOrderWhy)
	}
}
