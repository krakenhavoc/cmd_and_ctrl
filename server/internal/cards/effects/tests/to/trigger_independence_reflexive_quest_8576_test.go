package teststo

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_reflexive_quest_8576_test.go — #8576: Earthbender
// Ascension's landfall "put a quest counter on this enchantment. When you
// do, if it has four or more quest counters on it, …" is a quest counter
// on itself while it holds fewer than three, because its reflexive part
// can't happen this resolution. From three on it is that counter and the
// reflexive +1/+1 counter and trample on a creature its controller
// chooses.

const (
	earthbenderAscensionOracle = "f8966fd5-2926-4ba0-b7d6-cfea40cd4e05"
	druidClassOracle           = "dcbcbf42-4654-487a-acad-21f2606d229b"
)

// ascensionBoard is the m3c-tricky-terrain board: my Earthbender
// Ascension with quest counters on it, Druid Class's landfall gain, and
// a creature for the reflexive counter.
func ascensionBoard(t *testing.T, quest int) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	asc := effectstest.PushCatalogPermanent(g, me.ID, "Earthbender Ascension", "Enchantment", earthbenderAscensionOracle, false)
	effectstest.PushClass(g, me.ID, "Druid Class", "Enchantment — Class", druidClassOracle)
	bear := effectstest.B21Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.InstanceID == asc {
				if c.Counters == nil {
					c.Counters = map[string]int{}
				}
				c.Counters["quest"] = quest
			}
		}
	})
	effectstest.AdvanceToMain(t, g)
	return g, me, asc, bear
}

// Below three quest counters, the landfall beside Druid Class's gain
// doesn't ask: the counter lands and nothing else can happen.
func TestEarthbenderAscensionBelowThreeQuestDoesNotAsk(t *testing.T) {
	for _, quest := range []int{0, 2} {
		g, me, asc, bear := ascensionBoard(t, quest)
		life := me.Life
		effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", "")
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("%d quest: asked for an order: %q", quest, ch.TriggerOrderWhy)
		}
		effectstest.SettleWithoutPrompts(t, g)
		if got := effectstest.CounterCount(g, asc, "quest"); got != quest+1 {
			t.Errorf("%d quest: Ascension has %d quest counters, want %d", quest, got, quest+1)
		}
		if me.Life != life+1 {
			t.Errorf("%d quest: life %d → %d, want +1", quest, life, me.Life)
		}
		if got := effectstest.CounterCount(g, bear, game.CounterPlusOne); got != 0 {
			t.Errorf("%d quest: the Bear has %d +1/+1 counters, want 0", quest, got)
		}
	}
}

// From three on, the counter charges it and the reflexive trigger goes
// on the stack above the rest of the batch: a +1/+1 counter and trample
// on a creature its controller chooses then. Druid Class's gain touches
// no creature, so the order still can't show and nothing asks; the
// Bear, the only creature, gets the counter.
func TestEarthbenderAscensionChargedBesideALifeGainDoesNotAsk(t *testing.T) {
	for _, quest := range []int{3, 5} {
		g, me, asc, bear := ascensionBoard(t, quest)
		life := me.Life
		effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", "")
		if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
			t.Fatalf("%d quest: asked for an order: %q", quest, ch.TriggerOrderWhy)
		}
		effectstest.AssistCardSettle(t, g, me.ID, &game.TargetRef{Kind: game.TargetCard, ID: bear}, true)
		if got := effectstest.CounterCount(g, asc, "quest"); got != quest+1 {
			t.Errorf("%d quest: Ascension has %d quest counters, want %d", quest, got, quest+1)
		}
		if me.Life != life+1 {
			t.Errorf("%d quest: life %d → %d, want +1", quest, life, me.Life)
		}
		if got := effectstest.CounterCount(g, bear, game.CounterPlusOne); got != 1 {
			t.Errorf("%d quest: the Bear has %d +1/+1 counters, want 1", quest, got)
		}
	}
}

// Charged, the order shows beside a token maker (the reflexive counter
// can go on a Beast made earlier in the batch) and beside Mossborn
// Hydra's doubling (the counter can land before or after it): both ask.
func TestEarthbenderAscensionChargedBesideABeastOrAHydraStillAsks(t *testing.T) {
	for _, quest := range []int{2, 3} {
		for _, c := range []struct{ name, typeLine, oracle string }{
			{"Rampaging Baloths", "Creature — Beast", "2d3e6549-6cc6-434f-a189-ba3b55e64c34"},
			{"Mossborn Hydra", "Creature — Elemental Hydra", "84122d81-9634-4d3f-85a5-f6cf4303691a"},
		} {
			g, me, _, _ := ascensionBoard(t, quest)
			effectstest.PushCatalogPermanent(g, me.ID, c.name, c.typeLine, c.oracle, false)
			effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", "")
			ch := effectstest.SettleUntilOrderPrompt(t, g)
			if quest >= 3 && ch == nil {
				t.Errorf("%d quest beside %s: a charged Ascension must keep the prompt", quest, c.name)
			}
			if quest < 3 && ch != nil && strings.Contains(ch.TriggerOrderWhy, "Earthbender") {
				t.Errorf("%d quest beside %s: the prompt names Earthbender Ascension: %q", quest, c.name, ch.TriggerOrderWhy)
			}
		}
	}
}

// Two of its landfall items in one batch can charge it between them
// (two counters, then three, then four): beside Druid Class's gains the
// batch asks, even though either item alone stays below the threshold.
func TestEarthbenderAscensionTwoLandfallsStillAsk(t *testing.T) {
	g, me, _, _ := ascensionBoard(t, 2)
	a := effectstest.B17GraveyardCard(me, "Forest", "Basic Land — Forest", "")
	b := effectstest.B17GraveyardCard(me, "Forest", "Basic Land — Forest", "")
	g.WithWriteLock(func() {
		_ = g.ReturnFromGraveyardForEffect(a, game.ZoneBattlefield)
		_ = g.ReturnFromGraveyardForEffect(b, game.ZoneBattlefield)
	})
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Error("two landfalls that can charge Ascension must keep the prompt")
	}
}
