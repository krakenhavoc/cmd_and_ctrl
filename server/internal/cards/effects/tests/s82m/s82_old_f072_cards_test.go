package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f072_cards_test.go — gap7 batch f072 (S82, #6479). Every test plays
// the real catalog entry through the engine.

const (
	oldF072Pilot    = "00bcada7-9028-4919-8de2-ddb74c1c7ef8"
	oldF072Teakeepr = "89dd4e7b-1e70-4f69-bd19-652047b9f0cd"
	oldF072Island   = "3765004c-2146-49fa-b556-ba216302599b"
	oldF072Bird     = "d0b15417-9980-4b5f-bc4c-87ad278a878f"
	oldF072Cookout  = "59361f63-967c-420a-a57b-cecf73ce5209"
)

func TestOldF072EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldF072Pilot: "The Bear Force Pilot", oldF072Teakeepr: "The Bearded Teakeeper",
		oldF072Island: "The Belligerent and Useless Island", oldF072Bird: "The Bird Champion",
		oldF072Cookout: "The Cookout Creator",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func oldF072Cast(t *testing.T, g *game.Game, name, typeLine, cost, oracle string, power, toughness int) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Power: power, Toughness: toughness, Owner: me.ID, Controller: me.ID,
		})
	})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func oldF072Count(g *game.Game, controller uuid.UUID, name string) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == controller && c.Name == name {
				n++
			}
		}
	})
	return n
}

func oldF072Settle(t *testing.T, g *game.Game, who uuid.UUID) {
	t.Helper()
	for i := 0; i < 4; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.B35SettleTriggerOrders(t, g, who)
	}
}

// --- The Bear Force Pilot ---------------------------------------------------

func TestOldF072PilotMakesAVehicleThatGrowsWithBearsAndCrews(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	pilot := oldF072Cast(t, g, "The Bear Force Pilot", "Legendary Creature — Bear Pilot", "{1}{G}", oldF072Pilot, 2, 2)
	oldF072Settle(t, g, me.ID)
	vehicle := effectstest.FindBattlefieldByName(g, "Vehicle")
	if vehicle == uuid.Nil {
		t.Fatal("no Vehicle token was made")
	}
	c, _ := g.LookupCardForEffect(vehicle)
	if !c.IsToken() || !c.HasSubtype("Vehicle") || !c.IsArtifact() || c.IsCreature() || len(c.Colors) != 0 {
		t.Errorf("token is %+v, want a colourless artifact Vehicle token that is not yet a creature", c)
	}
	if !effectstest.HasEffectiveKeyword(t, g, vehicle, "flying") {
		t.Error("the Vehicle has no flying")
	}
	// Crew 2: the Pilot (2 power) taps to crew it.
	if err := g.ActivateCatalogAbility(me.ID, vehicle, 0, game.ActivateAbilityParams{CrewIDs: []uuid.UUID{pilot}}); err != nil {
		t.Fatalf("crew: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	cc, _ := g.LookupCardForEffect(vehicle)
	if !cc.IsCreature() {
		t.Fatal("the crewed Vehicle is not a creature")
	}
	// One Bear (the Pilot) is on the battlefield: 0/0 +1/+1.
	if p, th := effectstest.EffectivePTOf(t, g, vehicle); p != 1 || th != 1 {
		t.Errorf("crewed Vehicle with one Bear is %d/%d, want 1/1", p, th)
	}
	effectstest.B12Creature(g, me.ID, "Another Bear", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, g.Seats[1].ID, "Their Bear", "Creature — Bear", 2, 2)
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if p, th := effectstest.EffectivePTOf(t, g, vehicle); p != 2 || th != 2 {
		t.Errorf("crewed Vehicle with two of your Bears is %d/%d, want 2/2 (an opponent's Bear does not count)", p, th)
	}
}

// --- The Bearded Teakeeper --------------------------------------------------

func TestOldF072TeakeeperMakesAFoodOnEnteringAndGivesAnyFoodScald(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.AdvanceToMain(t, g)
	oldF072Cast(t, g, "The Bearded Teakeeper", "Legendary Creature — Human Advisor", "{2}{R}{W}", oldF072Teakeepr, 4, 4)
	oldF072Settle(t, g, me.ID)
	food := effectstest.FindBattlefieldByName(g, "Food")
	if food == uuid.Nil {
		t.Fatal("no Food was made on entering")
	}
	if oldF072Count(g, me.ID, "Food") != 1 {
		t.Fatalf("Foods = %d, want 1", oldF072Count(g, me.ID, "Food"))
	}
	// The Food has the granted Scald as well as its own ability.
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.B06AddMana(me, "C", "C")
	g.BumpLayerVersionForTest()
	scald := -1
	for i := 0; i < 4; i++ {
		if err := g.ActivateCatalogAbility(me.ID, food, i, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err == nil {
			scald = i
			break
		}
	}
	if scald < 0 {
		t.Fatal("no Food ability dealt damage to the opponent")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := life - effectstest.LifeOf(g, opp.ID); got != 2 {
		t.Errorf("the opponent lost %d, want 2", got)
	}
	if g.Battlefield.Contains(food) {
		t.Error("the Food was not sacrificed")
	}
}

func TestOldF072TeakeeperDoesNotGiveScaldToAnOpponentsFood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "The Bearded Teakeeper", "Legendary Creature — Human Advisor", oldF072Teakeepr, 4, 4)
	theirs := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Food", TypeLine: "Token Artifact — Food", Owner: opp.ID, Controller: opp.ID,
	})
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	effectstest.B06AddMana(opp, "C", "C")
	for i := 0; i < 3; i++ {
		if err := g.ActivateCatalogAbility(opp.ID, theirs, i, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
			if effectstest.LifeOf(g, me.ID) < 40 {
				t.Error("an opponent's Food dealt damage")
			}
		}
	}
}

// --- The Belligerent and Useless Island -------------------------------------

func TestOldF072IslandEntersTappedTapsForBlueAndLootsOnCombatDamage(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.LandDropsPerTurn++ })
	island := oldF072Cast(t, g, "The Belligerent and Useless Island", "Legendary Artifact Land — Vehicle Island", "", oldF072Island, 2, 2)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, island)
	if !ok {
		t.Fatal("the land is not on the battlefield")
	}
	if !c.Tapped {
		t.Error("the land did not enter tapped")
	}
	effectstest.Untap(g, island)
	if err := g.ActivateManaAbility(me.ID, island, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("{T}: Add {U}: %v", err)
	}
	if got := effectstest.PoolCount(me, "U"); got != 1 {
		t.Errorf("blue mana = %d, want 1", got)
	}
	// Combat damage to a player loots.
	spare := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: spare, Name: "Spare", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Top", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	})
	hand := me.Hand.Size()
	effectstest.DealCombatDamageToPlayer(g, island, opp.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestChooseCardsFor(g, me.ID); p != nil {
		if err := g.ResolveChooseCards(p.ID, me.ID, []uuid.UUID{spare}); err != nil {
			t.Fatalf("discard: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand {
		t.Errorf("hand = %d, want %d (drew one, discarded one)", me.Hand.Size(), hand)
	}
}

func TestOldF072IslandCrews(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	island := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "The Belligerent and Useless Island", TypeLine: "Legendary Artifact Land — Vehicle Island",
		OracleID: oldF072Island, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	crewer := effectstest.PushCrewerForTest(g, me.ID, "Crewer", 2)
	if c, _ := g.LookupCardForEffect(island); c.IsCreature() {
		t.Fatal("the Island is a creature before it is crewed")
	}
	if err := g.ActivateCatalogAbility(me.ID, island, 0, game.ActivateAbilityParams{CrewIDs: []uuid.UUID{crewer}}); err != nil {
		t.Fatalf("crew: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if c, _ := g.LookupCardForEffect(island); !c.IsCreature() || !c.IsLand() {
		t.Error("the crewed Island is not a land creature")
	}
	if p, th := effectstest.EffectivePTOf(t, g, island); p != 2 || th != 2 {
		t.Errorf("crewed Island is %d/%d, want 2/2", p, th)
	}
}

// --- The Bird Champion ------------------------------------------------------

func TestOldF072BirdChampionMakesOneBirdPerBirdAtUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.B12Push(g, me.ID, "The Bird Champion", "Legendary Creature — Bird Wizard", oldF072Bird, 9, 9)
	effectstest.B12Creature(g, me.ID, "Other Bird", "Creature — Bird", 1, 1)
	effectstest.B12Creature(g, g.Seats[1].ID, "Their Bird", "Creature — Bird", 1, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	oldF072Settle(t, g, me.ID)
	tokens := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.Name == "Bird" && c.IsToken() && len(c.Colors) == 2 && c.Power == 1 && c.Toughness == 1 {
				tokens++
			}
		}
	})
	if tokens != 2 {
		t.Errorf("Bird tokens = %d, want 2 (one for each of your two Birds)", tokens)
	}
}

func TestOldF072BirdChampionStopsYouLosingWithTwelveBirds(t *testing.T) {
	for _, tc := range []struct {
		birds    int
		wantLost bool
	}{{11, true}, {12, false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "The Bird Champion", "Legendary Creature — Bird Wizard", oldF072Bird, 9, 9)
		for i := 1; i < tc.birds; i++ {
			effectstest.B12Creature(g, me.ID, "Bird", "Creature — Bird", 1, 1)
		}
		g.WithWriteLock(func() { me.Life = 0 })
		g.RunStateChecksForTest()
		if lost := me.Eliminated; lost != tc.wantLost {
			t.Errorf("with %d Birds at 0 life: eliminated = %v, want %v", tc.birds, lost, tc.wantLost)
		}
	}
}

// --- The Cookout Creator ----------------------------------------------------

func TestOldF072CookoutCreatorFoodUpkeepHumansAndTheTapAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	creator := oldF072Cast(t, g, "The Cookout Creator", "Legendary Creature — Human Gamer", "{W}{B}{G}", oldF072Cookout, 3, 3)
	oldF072Settle(t, g, me.ID)
	if oldF072Count(g, me.ID, "Food") != 1 {
		t.Fatalf("Foods = %d, want 1", oldF072Count(g, me.ID, "Food"))
	}
	// Four untapped Humans pay the ability: the Creator and three more.
	humans := []uuid.UUID{creator}
	for i := 0; i < 3; i++ {
		humans = append(humans, effectstest.B12Creature(g, me.ID, "Human", "Creature — Human", 1, 1))
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	if err := g.ActivateCatalogAbility(me.ID, creator, 0, game.ActivateAbilityParams{Strict: true, TapIDs: append([]uuid.UUID{bear}, humans[:3]...)}); err == nil {
		t.Error("a non-Human paid the cost")
	}
	effectstest.TapForTest(t, g, humans[3])
	if err := g.ActivateCatalogAbility(me.ID, creator, 0, game.ActivateAbilityParams{Strict: true, TapIDs: humans}); err == nil {
		t.Error("an already tapped Human paid the cost")
	}
	effectstest.Untap(g, humans[3])
	hand := me.Hand.Size()
	treasures := oldF072Count(g, me.ID, "Treasure")
	if err := g.ActivateCatalogAbility(me.ID, creator, 0, game.ActivateAbilityParams{Strict: true, TapIDs: humans}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand = %d, want %d", me.Hand.Size(), hand+1)
	}
	if got := oldF072Count(g, me.ID, "Treasure"); got != treasures+1 {
		t.Errorf("Treasures = %d, want %d", got, treasures+1)
	}
	// Upkeep: a 1/1 Human for each Food.
	humansBefore := oldF072Count(g, me.ID, "Human")
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	oldF072Settle(t, g, me.ID)
	if got := oldF072Count(g, me.ID, "Human") - humansBefore; got != 1 {
		t.Errorf("Human tokens made at upkeep = %d, want 1 (one Food)", got)
	}
}
