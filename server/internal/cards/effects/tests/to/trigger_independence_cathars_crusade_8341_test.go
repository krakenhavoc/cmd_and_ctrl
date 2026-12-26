package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_cathars_crusade_8341_test.go — #8341, ADR 0018's
// forty-first amendment: Cathars' Crusade's "put a +1/+1 counter on each
// creature you control" declares its footprint
// (game.FootprintCounterOnEachCreature), so tokens entering together
// beside Soul Warden or Impact Tremors don't ask for an order, and a
// batch that puts another creature onto the battlefield still does.

func TestCatharsCrusadeDeclaresAFootprint(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.B04CatharsCrusadeOracle)
	if len(rows) != 1 || len(rows[0].Footprint) != 1 || rows[0].Footprint[0].Kind != game.FootprintCounterOnEachCreature ||
		rows[0].Footprint[0].N != 1 || rows[0].Footprint[0].Counter != game.CounterPlusOne {
		t.Errorf("Cathars' Crusade: rows %+v, want one row with a +1/+1 counter on each creature", rows)
	}
}

// t8341Settle passes priority until the stack is empty, answering each
// order prompt as offered, and returns the first one.
func t8341Settle(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	var first *game.PendingChoice
	for i := 0; i < 128; i++ {
		if c := effectstest.TriggerOrderPrompt(g); c != nil {
			if first == nil {
				cp := *c
				first = &cp
			}
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, c.TriggerOrderIDs); err != nil {
				t.Fatalf("order: %v", err)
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

func t8341Counters(g *game.Game, owner uuid.UUID) map[string]int {
	out := map[string]int{}
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.IsCreature() {
			out[c.Name] += c.Counters[game.CounterPlusOne]
		}
	}
	return out
}

// The issue's first board: Raise the Alarm under Cathars' Crusade and Soul
// Warden. Two Crusade triggers and two Soul Warden triggers: each creature
// gets two counters and I gain 2 in every order.
func TestRaiseTheAlarmUnderCatharsCrusadeAndSoulWardenDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", effectstest.B04CatharsCrusadeOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.ToMain(t, g)
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Raise the Alarm", "Instant", effectstest.B43RaiseTheAlarmOracle, nil)
	if ch := t8341Settle(t, g); ch != nil {
		t.Fatalf("Raise the Alarm under Cathars' Crusade and Soul Warden asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+2 {
		t.Errorf("life %d → %d, want +2", life, me.Life)
	}
	got := t8341Counters(g, me.ID)
	if got["Soul Warden"] != 2 || got["Soldier"] != 4 {
		t.Errorf("counters %v, want 2 on Soul Warden and 2 on each Soldier", got)
	}
}

// The second: Empty the Warrens under Cathars' Crusade and Impact Tremors.
func TestEmptyTheWarrensUnderCatharsCrusadeAndImpactTremorsDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", effectstest.B04CatharsCrusadeOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", effectstest.ImpactTremorsOracle, false)
	effectstest.ToMain(t, g)
	oppLife := opp.Life
	effectstest.CastCatalogSpell(t, g, "Empty the Warrens", "Sorcery", effectstest.EmptyTheWarrensOracle, nil)
	if ch := t8341Settle(t, g); ch != nil {
		t.Fatalf("Empty the Warrens under Cathars' Crusade and Impact Tremors asked: %q", ch.TriggerOrderWhy)
	}
	if opp.Life != oppLife-2 {
		t.Errorf("opponent life %d → %d, want -2", oppLife, opp.Life)
	}
	if got := t8341Counters(g, me.ID); got["Goblin"] != 4 {
		t.Errorf("counters %v, want 2 on each Goblin", got)
	}
}

// The order still shows where it can: Hornet Queen's Insects get the
// Crusade's counter for the Queen only if her token trigger resolves
// first.
func TestHornetQueenUnderCatharsCrusadeStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Cathars' Crusade", "Enchantment", effectstest.B04CatharsCrusadeOracle, false)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Hornet Queen", "Creature — Insect", effectstest.B15HornetQueenOracle, nil)
	if ch := t8341Settle(t, g); ch == nil {
		t.Fatal("Hornet Queen under Cathars' Crusade did not ask")
	}
}
