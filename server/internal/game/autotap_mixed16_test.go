package game

import (
	"testing"

	"github.com/google/uuid"
)

// autotap_mixed16_test.go — #7371. The planner read Gaea's Cradle's
// count with the Eldrazi Spawn on the battlefield, and the executor then
// carried the plan out in plan order: it sacrificed the Spawn before it
// tapped the Cradle, which made one mana fewer, and the cast came up one
// short. The executor now activates every planned source whose cost
// sacrifices nothing before the ones whose cost sacrifices their source,
// so the board the planner counted is the board the Cradle sees (CR
// 601.2g lets the player activate mana abilities in any order).

// cradleAndSpawnBoard is the issue's shape cut down: Gaea's Cradle,
// two vanilla creatures and an Eldrazi Spawn, so the Cradle counts
// three while the Spawn is there and two once it is gone.
func cradleAndSpawnBoard(t *testing.T) (*Game, *Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := newActiveGame(t)
	me := g.Seats[0]
	cradle := pushIntrinsicPermanent(g, me, "Gaea's Cradle", "Legendary Land", scaledShape("{G}"), nil)
	pushIntrinsicPermanent(g, me, "Bear", "Creature — Bear", nil, nil)
	pushIntrinsicPermanent(g, me, "Bear", "Creature — Bear", nil, nil)
	spawn := pushSpawn(g, me)
	return g, me, cradle, spawn
}

// The executor, handed the plan with the Spawn first (the order the
// issue's plan had), still taps the Cradle while the Spawn is there.
func TestMaterializeTapsACountingSourceBeforeTheSacrificeItCounts(t *testing.T) {
	g, me, cradle, spawn := cradleAndSpawnBoard(t)
	cost := costFor(t, "{C}{G}{G}{G}")

	g.materializePlanLocked(me, tapPlan{{CardID: spawn}, {CardID: cradle}}, cost)

	if got := me.ManaPool.Total(); got != 4 {
		t.Fatalf("pool = %v (%d mana), want {C} and three {G}: the Cradle counted after the Spawn was sacrificed", me.ManaPool, got)
	}
	if !me.ManaPool.CanPayFor(cost, 0, ManaSpendContext{}) {
		t.Errorf("pool %v does not pay %v", me.ManaPool, cost)
	}
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == spawn {
			t.Error("the Spawn is still on the battlefield: its mana was never made")
		}
	}
}

// The cast path: the planner finds the Spawn and the Cradle, and the
// clone check (planFundsLocked, which runs the same executor) agrees.
func TestAutoTapPaysWithACradleThatCountsTheSpawnItSacrifices(t *testing.T) {
	g, me, _, _ := cradleAndSpawnBoard(t)
	cost := costFor(t, "{C}{G}{G}{G}")

	g.mu.Lock()
	plan, short, ok := g.autoTapFundedLocked(me, cost, 0, ManaSpendContext{}, nil, 0)
	if ok {
		g.materializePlanLocked(me, plan, short)
	}
	g.mu.Unlock()
	if !ok {
		t.Fatal("Gaea's Cradle counting three creatures and the Spawn's {C} pay {C}{G}{G}{G}; the auto-tapper refused")
	}
	if !me.ManaPool.CanPayFor(cost, 0, ManaSpendContext{}) {
		t.Errorf("pool %v does not pay %v", me.ManaPool, cost)
	}
}

// A Costed entry funded by a sacrifice keeps the sacrifice ahead of it:
// the reorder moves only a sacrifice whose mana funds no other entry.
func TestMaterializeKeepsASacrificeThatFundsACostedEntryInPlace(t *testing.T) {
	g, me, cradle, spawn := cradleAndSpawnBoard(t)
	plan := tapPlan{{CardID: spawn}, {CardID: cradle, FundedBy: []fundToken{{Source: spawn, Color: "C"}}}}
	if got := g.executionOrder(me, plan, ManaSpendContext{}); got[0].CardID != spawn {
		t.Errorf("execution order %v moved a funding sacrifice behind what it funds", got.cardIDs())
	}
}
