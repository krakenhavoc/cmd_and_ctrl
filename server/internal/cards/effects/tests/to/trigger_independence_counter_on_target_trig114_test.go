package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_counter_on_target_trig114_test.go — #9069 (the
// trig114 audit): effects.PlusOneCounterOnTheTarget,
// PlusOneCounterOnChosenTarget, PlusOneCounterOnChosenTargets and
// B36CounterOnChosenAnimal, the "put a +1/+1 counter on target creature"
// bodies of 163 card files (Sage of the Fang, Ivy Lane Denizen,
// Vineshaper Mystic), were closures, so every batch one of them sat in
// asked for an order. They are Do steps now.

func TestThePlusOneCounterOnTargetBodiesDeclareAFootprint(t *testing.T) {
	parallelUnlessRace(t)
	for _, name := range []string{"Sage of the Fang", "Ivy Lane Denizen", "Vineshaper Mystic", "Pridemalkin", "Obsessive Skinner", "Deeproot Elite"} {
		rows := game.CatalogTriggers(effectstest.OracleByName(name))
		found := false
		for _, r := range rows {
			for _, s := range r.Footprint {
				found = found || s.Kind == game.FootprintCounterOnTargets && s.Counter == game.CounterPlusOne && s.N == 1
			}
		}
		if !found {
			t.Errorf("%s: no row declares a +1/+1 counter on its target", name)
		}
	}
}

// settleTrig114 settles the stack, answering a target prompt with its
// first card or player, and returns the first order prompt.
func settleTrig114(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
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
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
			case game.PendingChoicePickTarget:
				var refs []game.TargetRef
				switch {
				case len(c.PickTargetCards) > 0:
					refs = effectstest.CardRefs(c.PickTargetCards[0])
				case len(c.PickTargetPlayers) > 0:
					refs = effectstest.PlayerRefs(c.PickTargetPlayers[0])
				}
				err = g.ResolvePickTargets(c.ID, c.Chooser, refs)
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

func plusOneCountersOf(g *game.Game, p *game.Player) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == p.ID {
			n += c.Counters[game.CounterPlusOne]
		}
	}
	return n
}

// Sage of the Fang's counter beside Soul Warden's life, and beside Impact
// Tremors' damage too: a counter on a creature, a gain of life and damage
// to each opponent give one game in either order.
func TestACounterOnATargetBesideALifeGainDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		name     string
		board    [][2]string
		counters int
	}{
		{"Soul Warden", [][2]string{{"Soul Warden", "Creature — Human Cleric"}}, 1},
		{"Soul Warden and Impact Tremors", [][2]string{{"Soul Warden", "Creature — Human Cleric"}, {"Impact Tremors", "Enchantment"}}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me := t8708Game(t)
			for _, c := range tc.board {
				pushLandfallCard(t, g, me, c[0], c[1])
			}
			effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
			effectstest.SettleWithoutPrompts(t, g)
			life := me.Life
			effectstest.CastCatalogSpell(t, g, "Sage of the Fang", "Creature — Human Druid", effectstest.OracleByName("Sage of the Fang"), nil)
			if ch := settleTrig114(t, g); ch != nil {
				t.Fatalf("asked: %q", ch.TriggerOrderWhy)
			}
			if me.Life != life+1 {
				t.Errorf("life %d → %d, want +1", life, me.Life)
			}
			if n := plusOneCountersOf(g, me); n != tc.counters {
				t.Errorf("%d +1/+1 counters on my creatures, want %d", n, tc.counters)
			}
		})
	}
}
