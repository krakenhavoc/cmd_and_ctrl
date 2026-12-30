package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_fabricate_10049_test.go — #10049 (trig154's audit,
// 154101 T5): Angel of Invention's "fabricate 2" was a closure, so every
// batch it was in asked "The game can't yet compare Angel of Invention's
// trigger". Fabricate is now a declared step (effects.FabricateStep,
// game.FootprintFabricate): both answers, and a decision its controller
// makes as it resolves.

const t10049AngelOracle = "28c7f2b6-ba67-4ccf-9e1b-99c89a9d1f72"

func TestFabricateRowsDeclareTheirStep10049(t *testing.T) {
	for _, name := range []string{"Angel of Invention", "Marionette Master", "Weaponcraft Enthusiast", "Glint-Sleeve Artisan"} {
		var found bool
		for _, r := range game.CatalogTriggers(effectstest.OracleByName(name)) {
			if len(r.Footprint) == 1 && r.Footprint[0].Kind == game.FootprintFabricate {
				found = true
			}
		}
		if !found {
			t.Errorf("%s declares no fabricate step", name)
		}
	}
}

// t10049Settle passes priority until the stack is empty, ordering any
// batch as offered and answering fabricate with yes (the counters) or no
// (the Servos). It returns the first trigger-order prompt.
func t10049Settle(t *testing.T, g *game.Game, counters bool) *game.PendingChoice {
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
			case game.PendingChoiceConfirm:
				err = g.ResolveConfirm(c.ID, c.Chooser, counters)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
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
	t.Fatal("the stack never emptied")
	return nil
}

func t10049CastAngel(t *testing.T, partner, partnerType string) (*game.Game, *game.Player) {
	t.Helper()
	g, me := t8708Game(t)
	pushLandfallCard(t, g, me, partner, partnerType)
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	effectstest.CastCatalogSpell(t, g, "Angel of Invention", "Creature — Angel", t10049AngelOracle, nil)
	return g, me
}

func t10049Angel(t *testing.T, g *game.Game, me *game.Player) *game.Card {
	t.Helper()
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if c.Name == "Angel of Invention" && c.Controller == me.ID {
			return c
		}
	}
	t.Fatal("no Angel of Invention on the battlefield")
	return nil
}

// Lonis sees only nontoken creatures enter, so a Servo is nothing to it,
// and its Clue is nothing to the Angel: both answers give the same game in
// either order. On develop the batch asked "can't yet compare Angel of
// Invention's trigger".
func TestAngelOfInventionBesideLonisDoesNotAsk10049(t *testing.T) {
	for _, counters := range []bool{true, false} {
		g, me := t10049CastAngel(t, "Lonis, Cryptozoologist", "Legendary Creature — Snake Elf Scout")
		if ch := t10049Settle(t, g, counters); ch != nil {
			t.Fatalf("counters=%v: Angel of Invention beside Lonis asked: %q", counters, ch.TriggerOrderWhy)
		}
		if n := t8708Tokens(g, me, "Clue"); n != 1 {
			t.Errorf("counters=%v: %d Clues, want 1", counters, n)
		}
		servos, want := t8708Tokens(g, me, "Servo"), 2
		plus := t10049Angel(t, g, me).Counters[game.CounterPlusOne]
		if counters {
			want = 0
			if plus != 2 {
				t.Errorf("the Angel has %d +1/+1 counters, want 2", plus)
			}
		} else if plus != 0 {
			t.Errorf("the Angel has %d +1/+1 counters, want none", plus)
		}
		if servos != want {
			t.Errorf("counters=%v: %d Servos, want %d", counters, servos, want)
		}
	}
}

// Guardian Project draws a card as it resolves, which the Angel's
// controller could see before choosing: the order can change the choice,
// so it still asks.
func TestAngelOfInventionBesideGuardianProjectStillAsks10049(t *testing.T) {
	g, _ := t10049CastAngel(t, "Guardian Project", "Enchantment")
	ch := t10049Settle(t, g, false)
	if ch == nil {
		t.Fatal("Angel of Invention beside Guardian Project's draw did not ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "decided as it resolves") {
		t.Errorf("asked %q, want the decision sentence", ch.TriggerOrderWhy)
	}
}

// Soul Warden sees a Servo enter: the Servos would trigger it again.
func TestAngelOfInventionBesideSoulWardenStillAsks10049(t *testing.T) {
	g, _ := t10049CastAngel(t, "Soul Warden", "Creature — Human Cleric")
	ch := t10049Settle(t, g, false)
	if ch == nil {
		t.Fatal("Angel of Invention beside Soul Warden did not ask")
	}
	if !strings.Contains(ch.TriggerOrderWhy, "Soul Warden") {
		t.Errorf("asked %q, want Soul Warden's entry watch", ch.TriggerOrderWhy)
	}
}
