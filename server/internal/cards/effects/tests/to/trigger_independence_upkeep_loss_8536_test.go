package teststo

import (
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_upkeep_loss_8536_test.go — #8536: Persistent
// Constrictor's "at the beginning of each opponent's upkeep, they lose 1
// life and you put a -1/-1 counter on up to one target creature they
// control" was two closures, so it asked beside every other upkeep
// trigger: "The game can't yet compare Persistent Constrictor's trigger
// with the others". Its steps now declare the loss and the counter.

const t82ConstrictorOracle = "bf0ee9da-6071-440c-9149-d441f730fcfb"

// t82ConstrictorUpkeep puts two Persistent Constrictors under the active
// player and walks to the next seat's upkeep. targets says which of that
// seat's creatures each trigger targets, in the order they are asked. It
// returns the trigger-order prompt, if one opened, and the opponent.
func t82ConstrictorUpkeep(t *testing.T, setup func(g *game.Game, me, opp *game.Player) []uuid.UUID) (*game.PendingChoice, *game.Game, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me, opp := g.Seats[seat], g.Seats[(seat+1)%len(g.Seats)]
	me.TriggerOrder = game.TriggerOrderWhenItMatters
	for range 2 {
		effectstest.PushCatalogPermanent(g, me.ID, "Persistent Constrictor", "Creature — Zombie Snake", t82ConstrictorOracle, false)
	}
	targets := setup(g, me, opp)
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	for i := 0; i < 8; i++ {
		if ch := effectstest.TriggerOrderPromptFor(g, me.ID); ch != nil {
			return ch, g, opp
		}
		pick := effectstest.PendingOfKind(g, game.PendingChoicePickTarget)
		if pick == nil {
			break
		}
		if len(targets) == 0 {
			t.Fatal("more targets asked than the test gives")
		}
		if err := g.ResolvePickTarget(pick.ID, pick.Chooser, game.TargetRef{Kind: game.TargetCard, ID: targets[0]}); err != nil {
			t.Fatalf("ResolvePickTarget: %v", err)
		}
		targets = targets[1:]
	}
	return effectstest.TriggerOrderPromptFor(g, me.ID), g, opp
}

// Two Constrictors putting their counters on different creatures, which
// they survive, give the same game in either order.
func TestTwoConstrictorsOnDifferentCreaturesDoNotAsk(t *testing.T) {
	var bear, elk uuid.UUID
	ch, g, opp := t82ConstrictorUpkeep(t, func(g *game.Game, _, opp *game.Player) []uuid.UUID {
		bear = effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
		elk = effectstest.PushVanillaCreature(g, opp.ID, "Elk", 3, 3)
		return []uuid.UUID{bear, elk}
	})
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	life := opp.Life
	for range 3 {
		effectstest.PassPriorityAroundTable(t, g)
	}
	for _, id := range []uuid.UUID{bear, elk} {
		if c, _ := effectstest.BattlefieldCard(g, id); c.Counters[game.CounterMinusOne] != 1 {
			t.Errorf("%s has %d -1/-1 counters, want 1", c.Name, c.Counters[game.CounterMinusOne])
		}
	}
	if opp.Life != life-2 {
		t.Errorf("opponent's life %d → %d, want -2", life, opp.Life)
	}
}

// Where the order can change something, the batch still asks.
func TestConstrictorsStillAskWhereTheOrderShows(t *testing.T) {
	t.Run("a counter that kills its creature", func(t *testing.T) {
		ch, _, _ := t82ConstrictorUpkeep(t, func(g *game.Game, _, opp *game.Player) []uuid.UUID {
			squirrel := effectstest.PushVanillaCreature(g, opp.ID, "Squirrel", 1, 1)
			bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
			return []uuid.UUID{squirrel, bear}
		})
		if ch == nil {
			t.Fatal("a -1/-1 counter kills the 1/1, and the batch did not ask")
		}
	})
	t.Run("both on one creature", func(t *testing.T) {
		ch, _, _ := t82ConstrictorUpkeep(t, func(g *game.Game, _, opp *game.Player) []uuid.UUID {
			elk := effectstest.PushVanillaCreature(g, opp.ID, "Elk", 3, 3)
			return []uuid.UUID{elk, elk}
		})
		if ch == nil {
			t.Fatal("two counters on one creature, and the batch did not ask")
		}
	})
	t.Run("a board that reacts to life loss", func(t *testing.T) {
		ch, _, _ := t82ConstrictorUpkeep(t, func(g *game.Game, me, opp *game.Player) []uuid.UUID {
			effectstest.PushCatalogPermanent(g, me.ID, "Bloodthirsty Conqueror", "Creature — Vampire Knight", effectstest.OracleByName("Bloodthirsty Conqueror"), false)
			bear := effectstest.PushVanillaCreature(g, opp.ID, "Bear", 2, 2)
			elk := effectstest.PushVanillaCreature(g, opp.ID, "Elk", 3, 3)
			return []uuid.UUID{bear, elk}
		})
		if ch == nil {
			t.Fatal("Bloodthirsty Conqueror sees the life loss, and the batch did not ask")
		}
	})
}

func TestConstrictorDeclaresItsSteps(t *testing.T) {
	rows := game.CatalogTriggers(t82ConstrictorOracle)
	want := []game.FootprintStep{{Kind: game.FootprintUpkeepPlayerLosesLife, N: 1}, {Kind: game.FootprintCounterOnTargets, N: 1, Counter: game.CounterMinusOne}}
	for _, r := range rows {
		if r.Footprint == nil {
			continue
		}
		if !reflect.DeepEqual(r.Footprint, want) {
			t.Fatalf("footprint %v, want %v", r.Footprint, want)
		}
		return
	}
	t.Fatal("no row of Persistent Constrictor declares a footprint")
}
