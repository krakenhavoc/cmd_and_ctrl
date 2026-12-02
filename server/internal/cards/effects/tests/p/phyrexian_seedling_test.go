package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const phyrexianSeedlingOracle = "c6ae196c-3700-48cd-ae40-b66d2995b8b6"

// seedlingTrade has a 1/1 Seedling (its +1/+1 counter) attack and be
// blocked by a 1/1, then deals combat damage; it returns the open
// proliferate prompt.
func seedlingTrade(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	seedling := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Phyrexian Seedling", TypeLine: "Creature — Phyrexian Plant",
		OracleID: phyrexianSeedlingOracle, Owner: me.ID, Controller: me.ID,
		Counters: map[string]int{game.CounterPlusOne: 1},
	})
	blocker := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 1, 1)
	effectstest.Pr7aBlockedCombat(t, g, opp.ID, seedling, blocker)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	c := effectstest.PendingOfKind(g, game.PendingChoiceProliferate)
	if c == nil {
		t.Fatal("combat damage from the Seedling asked no proliferate")
	}
	if c.Chooser != me.ID {
		t.Errorf("the proliferate is asked of %v, want the Seedling's controller", c.Chooser)
	}
	if !g.Battlefield.Contains(seedling) {
		t.Fatal("the lethally damaged Seedling died before its controller proliferated")
	}
	return g, me, seedling, blocker, c
}

func TestPhyrexianSeedlingProliferatesBeforeLethalDamageIsChecked(t *testing.T) {
	g, me, seedling, blocker, c := seedlingTrade(t)
	if err := g.ResolveProliferate(c.ID, me.ID, []uuid.UUID{seedling}); err != nil {
		t.Fatalf("ResolveProliferate: %v", err)
	}
	g.RunStateChecksForTest()
	s, ok := effectstest.BattlefieldCard(g, seedling)
	if !ok {
		t.Fatal("the Seedling died though its proliferate made it 2/2")
	}
	if s.Counters[game.CounterPlusOne] != 2 {
		t.Errorf("+1/+1 counters %d, want 2", s.Counters[game.CounterPlusOne])
	}
	if g.Battlefield.Contains(blocker) {
		t.Error("the blocker survived 1 damage")
	}
}

func TestPhyrexianSeedlingDiesWhenItProliferatesNothing(t *testing.T) {
	g, me, seedling, _, c := seedlingTrade(t)
	if err := g.ResolveProliferate(c.ID, me.ID, nil); err != nil {
		t.Fatalf("ResolveProliferate: %v", err)
	}
	g.RunStateChecksForTest()
	if g.Battlefield.Contains(seedling) {
		t.Error("a 1/1 Seedling with 1 damage survived")
	}
}

func TestPhyrexianSeedlingEntersWithACounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	id := effectstest.CastAndResolveCreature(t, g, "Phyrexian Seedling", "Creature — Phyrexian Plant", phyrexianSeedlingOracle)
	if s, ok := effectstest.BattlefieldCard(g, id); !ok || s.Counters[game.CounterPlusOne] != 1 {
		t.Fatalf("the Seedling did not enter with one +1/+1 counter")
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, game.KeywordProliferatelink) {
		t.Error("no proliferatelink")
	}
}
