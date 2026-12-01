package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_fallen_test.go — The Fallen (S82 #5638, seam game-long-damage-record):
// the real catalog entry through the engine.

const theFallenOracle = "19348c1e-b683-4d2c-b4eb-82e538b314b0"

func TestTheFallenIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(theFallenOracle)
	if !ok {
		t.Fatal("The Fallen is not registered")
	}
	if spec.Name != "The Fallen" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func theFallenPush(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.B12Push(g, owner, "The Fallen", "Creature — Zombie", theFallenOracle, 2, 3)
}

// theFallenDeals has The Fallen deal `n` damage to `target` (a player or a
// permanent), as its combat or any other damage would.
func theFallenDeals(t *testing.T, g *game.Game, fallen, target uuid.UUID, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		var err error
		if g.PlayerByIDForEffect(target) != nil {
			err = g.DealDamageToPlayerForEffect(fallen, target, n)
		} else {
			err = g.DealDamageToCreatureForEffect(fallen, target, n)
		}
		if err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	g.RunStateChecksForTest()
}

func lifeOf(g *game.Game, id uuid.UUID) int { return g.PlayerByIDForEffect(id).Life }

// TestTheFallenHitsEveryoneItHasDamagedThisGame: the opponent it damaged on
// an earlier turn and the planeswalker it damaged each take 1 at the
// upkeep; the opponent it never damaged and its own controller take none.
func TestTheFallenHitsEveryoneItHasDamagedThisGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, hit, missed := g.Seats[0], g.Seats[1], g.Seats[2]
	fallen := theFallenPush(g, me.ID)
	walker := effectstest.P1g2Planeswalker(g, missed.ID, 5)
	effectstest.AdvanceToMain(t, g)
	theFallenDeals(t, g, fallen, hit.ID, 2)
	theFallenDeals(t, g, fallen, walker, 1)
	theFallenDeals(t, g, fallen, me.ID, 1)

	hitLife, missedLife, myLife := lifeOf(g, hit.ID), lifeOf(g, missed.ID), lifeOf(g, me.ID)
	walkerLoyalty := effectstest.CountersOn(g, walker, game.CounterLoyalty)

	// Several turns pass: the record is the game's, not the turn's.
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	g.RunStateChecksForTest()

	if got := lifeOf(g, hit.ID); got != hitLife-1 {
		t.Errorf("the opponent it damaged: life %d, want %d", got, hitLife-1)
	}
	if got := effectstest.CountersOn(g, walker, game.CounterLoyalty); got != walkerLoyalty-1 {
		t.Errorf("the planeswalker it damaged: loyalty %d, want %d", got, walkerLoyalty-1)
	}
	if got := lifeOf(g, missed.ID); got != missedLife {
		t.Errorf("the opponent it never damaged: life %d, want %d", got, missedLife)
	}
	if got := lifeOf(g, me.ID); got != myLife {
		t.Errorf("its controller (not an opponent): life %d, want %d", got, myLife)
	}
}

// TestTheFallenWithNoRecordDealsNothing: an object that has dealt no damage
// this game, including one that left and came back after dealing it
// (CR 400.7), deals none.
func TestTheFallenWithNoRecordDealsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fallen := theFallenPush(g, me.ID)
	effectstest.AdvanceToMain(t, g)
	theFallenDeals(t, g, fallen, opp.ID, 2)

	bf, hand := game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}
	if err := g.MoveCardByID(bf, hand, fallen); err != nil {
		t.Fatal(err)
	}
	if err := g.MoveCardByID(hand, bf, fallen); err != nil {
		t.Fatal(err)
	}
	oppLife := lifeOf(g, opp.ID)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := lifeOf(g, opp.ID); got != oppLife {
		t.Errorf("a new Fallen object hit the player the old one damaged: life %d, want %d", got, oppLife)
	}
}

// TestTheFallenSkipsAPlaneswalkerThatIsANewObject: a planeswalker it damaged
// that left and returned is a new object it has not damaged (CR 400.7).
func TestTheFallenSkipsAPlaneswalkerThatIsANewObject(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	fallen := theFallenPush(g, me.ID)
	walker := effectstest.P1g2Planeswalker(g, opp.ID, 5)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardByID(g, walker).StartingLoyalty = 5
		effectstest.FindBattlefieldCardByID(g, walker).StartingLoyaltyKnown = true
	})
	effectstest.AdvanceToMain(t, g)
	theFallenDeals(t, g, fallen, walker, 1)

	bf, hand := game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}
	if err := g.MoveCardByID(bf, hand, walker); err != nil {
		t.Fatal(err)
	}
	if err := g.MoveCardByID(hand, bf, walker); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if effectstest.FindBattlefieldCardByID(g, walker) == nil {
		t.Fatal("the planeswalker did not return")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CountersOn(g, walker, game.CounterLoyalty); got != 5 {
		t.Errorf("the returned planeswalker: loyalty %d, want 5", got)
	}
}
