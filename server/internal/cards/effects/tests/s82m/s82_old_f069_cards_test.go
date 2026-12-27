package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f069_cards_test.go — gap7 batch f069 (S82, #6479). Every test plays
// the real catalog entry through the engine.

const (
	oldF069Sawtooth = "2a8b56cb-b972-4d88-b417-3984891b6253"
	oldF069Seer     = "d7bfea15-ced2-415e-b175-4588186536b4"
	oldF069Segovian = "1f3b89b7-aeb2-4d9f-85a3-f33a1d6a65e8"
	oldF069Shroom   = "dd78f4fe-d481-4533-9326-5a2593cfed64"
)

// oldF069Cast puts the card in the active seat's hand with its printed power
// and toughness and casts it, the way a real catalog card arrives.
func oldF069Cast(t *testing.T, g *game.Game, name, typeLine, cost, oracle string, power, toughness int, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{
			InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle,
			Power: power, Toughness: toughness, Owner: me.ID, Controller: me.ID,
		})
	})
	if err := g.CastSpell(me.ID, id, params); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

// oldF069PT reads the layered power and toughness after a recompute.
func oldF069PT(t *testing.T, g *game.Game, id uuid.UUID) (int, int) {
	t.Helper()
	g.BumpLayerVersionForTest()
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	return effectstest.EffectivePTOf(t, g, id)
}

func TestOldF069EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		oldF069Sawtooth: "Sawtooth Avenger", oldF069Seer: "Seer of the Bright Side",
		oldF069Segovian: "Segovian Sword", oldF069Shroom: "Shroomsday, Feast Spoiler",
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

// Megasunburst: two +1/+1 counters for each colour of mana spent.
func TestOldF069SawtoothAvengerEntersWithTwoCountersPerColour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "WUCCC")
	id := oldF069Cast(t, g, "Sawtooth Avenger", "Artifact Creature — Golem Construct", "{5}", oldF069Sawtooth, 0, 0, effectstest.Strict)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, id, game.CounterPlusOne); got != 4 {
		t.Fatalf("+1/+1 counters = %d, want 4 (two colours, two each)", got)
	}
	c, _ := g.LookupCardForEffect(id)
	if p, th := c.CurrentPower(), c.CurrentToughness(); p != 4 || th != 4 {
		t.Errorf("Sawtooth Avenger is %d/%d, want 4/4", p, th)
	}
}

func TestOldF069SawtoothAvengerEntersEmptyWithColourlessMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatForTest(g, me, "CCCCC")
	id := oldF069Cast(t, g, "Sawtooth Avenger", "Artifact Creature — Golem Construct", "{5}", oldF069Sawtooth, 0, 0, effectstest.Strict)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, id, game.CounterPlusOne); got != 0 {
		t.Errorf("+1/+1 counters = %d, want 0 for colourless mana", got)
	}
}

// Removing three counters is the cost; a pick then grants the keyword.
func TestOldF069SawtoothAvengerSpendsThreeCountersForAKeyword(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.B12Push(g, me.ID, "Sawtooth Avenger", "Artifact Creature — Golem Construct", oldF069Sawtooth, 0, 0)
	effectstest.SetCounters(g, id, map[string]int{game.CounterPlusOne: 4})
	effectstest.B16Activate(t, g, me.ID, id, 0, game.ActivateAbilityParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, id, game.CounterPlusOne); got != 1 {
		t.Errorf("+1/+1 counters = %d, want 1 after paying three", got)
	}
	if !effectstest.HasEffectiveKeyword(t, g, id, "menace") {
		t.Error("the chosen keyword (menace) was not granted")
	}
	if effectstest.HasEffectiveKeyword(t, g, id, "lifelink") || effectstest.HasEffectiveKeyword(t, g, id, "deathtouch") {
		t.Error("a keyword that was not chosen was granted")
	}
}

func TestOldF069SawtoothAvengerCannotPayWithTooFewCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.B12Push(g, me.ID, "Sawtooth Avenger", "Artifact Creature — Golem Construct", oldF069Sawtooth, 2, 2)
	effectstest.SetCounters(g, id, map[string]int{game.CounterPlusOne: 2})
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the ability was activated with two counters")
	}
}

func TestOldF069SeerEntersCagedAndCannotAttackOrBlock(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	seer := oldF069Cast(t, g, "Seer of the Bright Side", "Creature — Human Assassin", "{1}{B}", oldF069Seer, 4, 4, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, seer, effects.CageCounter); got != 2 {
		t.Fatalf("cage counters = %d, want 2", got)
	}
	if r := effectstest.AvB13Restrictions(g, seer); r&game.CantAttack == 0 || r&game.CantBlock == 0 {
		t.Errorf("restrictions %v, want can't attack and can't block while caged", r)
	}
	effectstest.SetCounters(g, seer, map[string]int{})
	if r := effectstest.AvB13Restrictions(g, seer); r&(game.CantAttack|game.CantBlock) != 0 {
		t.Errorf("restrictions %v after the cages are gone, want none", r)
	}
}

func TestOldF069SeerUnlocksAndDestroysAnOpposingCreatureOnTheSecondUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "Ally", "Creature — Bear", 2, 2)
	seer := effectstest.B12Push(g, me.ID, "Seer of the Bright Side", "Creature — Human Assassin", oldF069Seer, 4, 4)
	effectstest.SetCounters(g, seer, map[string]int{effects.CageCounter: 2})
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, seer, effects.CageCounter); got != 1 {
		t.Fatalf("cage counters after the first upkeep = %d, want 1", got)
	}
	if !g.Battlefield.Contains(victim) {
		t.Fatal("a creature was destroyed before the last counter came off")
	}
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil {
		effectstest.AnswerTriggerTargets(t, g, me.ID, victim)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, seer, effects.CageCounter); got != 0 {
		t.Errorf("cage counters = %d, want 0", got)
	}
	if g.Battlefield.Contains(victim) {
		t.Error("the opposing creature survived the last cage counter")
	}
	if !g.Battlefield.Contains(mine) {
		t.Error("the controller's own creature was destroyed")
	}
}

func TestOldF069SegovianSwordMakesATokenSquidAndAttachesToIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	sword := effectstest.CastCatalogSpell(t, g, "Segovian Sword", effectstest.EquipTypeLine, oldF069Segovian, nil)
	effectstest.PassPriorityAroundTable(t, g)
	squid := effectstest.FindBattlefieldByName(g, "Squid")
	if squid == uuid.Nil {
		t.Fatal("no Squid token was made, or it died as a -1/-1 creature")
	}
	if host := effectstest.AttachmentHostOf(t, g, sword); host.ID != squid {
		t.Fatalf("the Sword is attached to %+v, want the Squid", host)
	}
	if p, th := oldF069PT(t, g, squid); p != 1 || th != 1 {
		t.Errorf("equipped Squid is %d/%d, want 1/1 (-1/-1 with +2/+2)", p, th)
	}
	if !effectstest.HasEffectiveKeyword(t, g, squid, "skulk") {
		t.Error("the equipped Squid has no skulk")
	}
	c, _ := g.LookupCardForEffect(squid)
	if !c.IsToken() || len(c.Colors) != 1 || c.Colors[0] != "U" || c.Power != -1 || c.Toughness != -1 {
		t.Errorf("token is %+v, want a -1/-1 blue Squid token", c)
	}
}

func TestOldF069ShroomsdayGrowsWithPoisonAmongAllPlayers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := effectstest.B12Push(g, me.ID, "Shroomsday, Feast Spoiler", "Legendary Creature — Plant", oldF069Shroom, 4, 5)
	if p, th := oldF069PT(t, g, id); p != 4 || th != 5 {
		t.Fatalf("Shroomsday is %d/%d with no poison, want 4/5", p, th)
	}
	g.WithWriteLock(func() {
		me.Counters = map[string]int{game.CounterPoison: 1}
		opp.Counters = map[string]int{game.CounterPoison: 3}
		g.RecomputeLayersIfStaleLocked()
	})
	if p, th := oldF069PT(t, g, id); p != 8 || th != 9 {
		t.Errorf("Shroomsday is %d/%d with 4 poison among players, want 8/9", p, th)
	}
}

// A player who has left is no longer one of the "players": the poison that
// killed them stops counting.
func TestOldF069ShroomsdayDropsTheCountersOfAPlayerWhoLeft(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := effectstest.B12Push(g, me.ID, "Shroomsday, Feast Spoiler", "Legendary Creature — Plant", oldF069Shroom, 4, 5)
	if err := g.SetPoison(me.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := g.SetPoison(opp.ID, 10); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if !opp.Eliminated {
		t.Fatal("ten poison counters did not lose the game")
	}
	if p, th := oldF069PT(t, g, id); p != 5 || th != 6 {
		t.Errorf("Shroomsday is %d/%d with 1 poison among the players left, want 5/6", p, th)
	}
}

func TestOldF069ShroomsdayGivesEachUpkeepPlayerAVanishingFoodThatPoisonsThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Shroomsday, Feast Spoiler", "Legendary Creature — Plant", oldF069Shroom, 4, 5)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	effectstest.PassPriorityAroundTable(t, g)
	food := effectstest.FindBattlefieldByName(g, "Food")
	c, ok := g.LookupCardForEffect(food)
	if !ok || c.Controller != opp.ID {
		t.Fatalf("no Food controlled by the player whose upkeep it was: %+v", c)
	}
	if got := effectstest.CounterCount(g, food, game.CounterTime); got != 2 {
		t.Fatalf("time counters on the Food = %d, want 2 (vanishing 2)", got)
	}
	// The last time counter coming off costs its controller 3 life and two poison.
	effectstest.SetCounters(g, food, map[string]int{game.CounterTime: 1})
	life := opp.Life
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 1)
	for i := 0; i < 4; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.B35SettleTriggerOrders(t, g, opp.ID)
	}
	if got := effectstest.PlayerCounterFor(g, opp.ID, game.CounterPoison); got != 2 {
		t.Errorf("poison counters = %d, want 2", got)
	}
	if opp.Life != life-3 {
		t.Errorf("life = %d, want %d", opp.Life, life-3)
	}
	if g.Battlefield.Contains(food) {
		t.Error("the Food stayed after vanishing")
	}
}
