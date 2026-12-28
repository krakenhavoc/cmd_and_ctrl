package testsp

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Unknown Event and Planechase playtest planes and a phenomenon, S82 GAP8
// batch g002 (#6479).

var (
	PlaneNephalia      = effectstest.PlaneFixture{Oracle: "72af7529-75bb-488f-801d-7148631b9e9b", Name: "Nephalia", TypeLine: "Plane — Innistrad"}
	PlaneSandboxMarket = effectstest.PlaneFixture{Oracle: "62485453-020a-4b2a-9426-b10d43e2532a", Name: "Sandbox Black Market", TypeLine: "Plane — Schoolyard"}
	PlaneUrenisLair    = effectstest.PlaneFixture{Oracle: "48123bd2-3007-4c94-b43c-a0c3abcccffa", Name: "Ureni's Lair", TypeLine: "Plane — Tarkir"}
	PhBeholder         = effectstest.PlaneFixture{Oracle: "9cfa0bea-5d3f-4788-a29d-5516cd06f29a", Name: "You Encounter a Beholder!", TypeLine: "Phenomenon"}
)

func TestG002PlanesAreRegisteredFull(t *testing.T) {
	requirePlaneRegisteredFull(t, PlaneNephalia, PlaneSandboxMarket, PlaneUrenisLair, PhBeholder)
}

// Nephalia: the end step mills seven, then returns one card at random from the
// graveyard to the hand.
func TestG002NephaliaMillsSevenThenReturnsACardAtRandom(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneNephalia)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	lib, hand, yard := me.Library.Size(), me.Hand.Size(), me.Graveyard.Size()
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := lib - me.Library.Size(); got != 7 {
		t.Errorf("milled %d, want 7", got)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d -> %d, want one card more", hand, me.Hand.Size())
	}
	if got := me.Graveyard.Size() - yard; got != 6 {
		t.Errorf("graveyard grew by %d, want 6 (seven milled, one returned)", got)
	}
}

func TestG002NephaliaChaosReturnsTheChosenCard(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneNephalia)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	gy := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: gy, Name: "Old Bear", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPickTarget(t, g, gy)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(gy) {
		t.Error("the chosen card did not return to hand")
	}
}

// Sandbox Black Market: planeswalking here exiles a nontoken opposing creature
// and offers its free cast.
func TestG002SandboxBlackMarketExilesAndCastsFree(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneSandboxMarket)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	ogre := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ogre", TypeLine: "Creature — Ogre",
		ManaCost: "{3}{R}{R}", Power: 4, Toughness: 4, Owner: opp.ID, Controller: opp.ID})
	planeswalkToPlane(t, g, PlaneSandboxMarket.Oracle)
	effectstest.AnswerPickTarget(t, g, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ogre) {
		t.Fatal("the Ogre was not exiled")
	}
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, ogre)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, ogre, game.CastSpellParams{AlternativeCost: game.AltCostKeyGrantedCost}); err != nil {
		t.Fatalf("casting the exiled Ogre free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Ogre"); n != 1 {
		t.Errorf("Ogres under my control: %d, want 1", n)
	}
}

func TestG002SandboxBlackMarketLeavesTheCardInExileWhenDeclined(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneSandboxMarket)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	ogre := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Ogre", TypeLine: "Creature — Ogre",
		ManaCost: "{3}{R}{R}", Power: 4, Toughness: 4, Owner: opp.ID, Controller: opp.ID})
	planeswalkToPlane(t, g, PlaneSandboxMarket.Oracle)
	effectstest.AnswerPickTarget(t, g, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ogre) || g.Battlefield.Contains(ogre) {
		t.Error("the Ogre should stay exiled")
	}
}

// Chaos: every creature is exiled, then each player in turn order may cast one
// creature card exiled with the plane free.
func TestG002SandboxBlackMarketChaosLetsEachPlayerCastAnExiledCreature(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneSandboxMarket)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	mine := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "My Bear", TypeLine: "Creature — Bear",
		ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Their Ogre", TypeLine: "Creature — Ogre",
		ManaCost: "{3}{R}{R}", Power: 4, Toughness: 4, Owner: opp.ID, Controller: opp.ID})
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(mine) || !g.Exile.Contains(theirs) {
		t.Fatal("every creature should be exiled")
	}
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, mine, theirs)
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, theirs, game.CastSpellParams{AlternativeCost: game.AltCostKeyGrantedCost}); err != nil {
		t.Fatalf("the planar controller casts their opponent's Ogre: %v", err)
	}
	// The next player in turn order is offered what is left.
	if effectstest.ResolutionCastOfferFor(g, opp.ID) == nil {
		t.Fatal("the next player is not offered a cast")
	}
	if got := effectstest.ResolutionCastOfferFor(g, opp.ID).DiscardOptions; len(got) != 1 || got[0] != mine {
		t.Errorf("the next player is offered %v, want only My Bear", got)
	}
	effectstest.DeclineResolutionCast(t, g, opp.ID)
	for _, p := range g.Seats {
		for effectstest.ResolutionCastOfferFor(g, p.ID) != nil {
			effectstest.DeclineResolutionCast(t, g, p.ID)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Their Ogre"); n != 1 {
		t.Errorf("Their Ogre under my control: %d, want 1", n)
	}
	if !g.Exile.Contains(mine) {
		t.Error("My Bear, which nobody cast, should still be in exile")
	}
}

// Ureni's Lair: the first batch of creatures on your turn gets a flying counter
// on one of them and it becomes a 5/5 Spirit Dragon; only once each turn.
func TestG002UrenisLairMakesOneEnteringCreatureASpiritDragon(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneUrenisLair)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	first := effectstest.Msc17Play(t, g, me, game.Card{Name: "First Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LayeredCard(t, g, first)
	if c.CurrentPower() != 5 || c.CurrentToughness() != 5 || c.Counters[game.CounterFlying] != 1 || !c.HasSubtype("Dragon") || !c.HasSubtype("Spirit") || !c.HasSubtype("Bear") {
		t.Errorf("First Bear is %d/%dwith %d flying counters, want a 5/5 Bear Spirit Dragon with one", c.CurrentPower(), c.CurrentToughness(), c.Counters[game.CounterFlying])
	}
	second := effectstest.Msc17Play(t, g, me, game.Card{Name: "Second Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, second); c.CurrentPower() != 2 || c.Counters[game.CounterFlying] != 0 {
		t.Errorf("the second batch of the turn changed the creature: %d power, %d counters", c.CurrentPower(), c.Counters[game.CounterFlying])
	}
}

// A creature that left and came back before the trigger resolved is a new
// object (CR 400.7), not one of those that entered.
func TestG002UrenisLairSkipsACreatureThatReturned(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneUrenisLair)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.EnterFromHand(t, g, me.ID, "Bear", "Creature — Bear", "")
	g.RunStateChecksForTest()
	g.BeginEventBatchForTest()
	effectstest.BounceAndReturnForTest(t, g, bear, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.LayeredCard(t, g, bear); c.CurrentPower() == 5 || c.Counters[game.CounterFlying] != 0 {
		t.Errorf("the returned Bear has %d power and %d flying counters, want it unchanged", c.CurrentPower(), c.Counters[game.CounterFlying])
	}
}

func TestG002UrenisLairChaosGivesDragonsMenaceAndHaste(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, PlaneUrenisLair)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	dragon := effectstest.B12Creature(g, me.ID, "Test Dragon", "Creature — Dragon", 4, 4)
	bear := effectstest.B12Creature(g, me.ID, "Test Bear", "Creature — Bear", 2, 2)
	rollChaos(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	d, b := effectstest.LayeredCard(t, g, dragon), effectstest.LayeredCard(t, g, bear)
	if !game.HasKeyword(&d, "menace") || !game.HasKeyword(&d, "haste") {
		t.Error("the Dragon did not gain menace and haste")
	}
	if game.HasKeyword(&b, "menace") || game.HasKeyword(&b, "haste") {
		t.Error("the Bear is not a Dragon")
	}
}

// You Encounter a Beholder!: every player rolls a d20 and takes the table's result.
func TestG002BeholderGivesEveryPlayerTheirRoll(t *testing.T) {
	g, id := encounterPhenomenon(t, PhBeholder)
	_ = id
	before := map[uuid.UUID][2]int{}
	for _, p := range g.Seats {
		before[p.ID] = [2]int{p.Hand.Size(), effectstest.CountBattlefieldNamed(g, p.ID, "Treasure")}
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, p := range g.Seats {
		// A free cast on a natural 20 may leave a prompt open; answer it.
		for effectstest.ResolutionCastOfferFor(g, p.ID) != nil {
			effectstest.DeclineResolutionCast(t, g, p.ID)
		}
	}
	g.RunStateChecksForTest()
	requirePlaneswalkedAway(t, g, PhBeholder)
	for _, p := range g.Seats {
		hand := p.Hand.Size() - before[p.ID][0]
		treasure := effectstest.CountBattlefieldNamed(g, p.ID, "Treasure") - before[p.ID][1]
		if hand < 0 || hand > 1 || treasure < 0 || treasure > 1 || (hand == 0 && treasure == 0) {
			t.Errorf("%s: %d cards and %d Treasures from one d20, want a Treasure (1-9), a card (10-19) or both (20)", p.Name, hand, treasure)
		}
	}
}
