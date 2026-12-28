package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// rule_400_7_turn_log_test.go: a card that changes zones is a new object
// (CR 400.7), so what this turn's event log says about the old one does not
// count for the new one, although both share an instance ID.

const (
	tlYouCannotPass = "8e94ccdb-5978-440b-b7cd-11c7ca6b2c98"
	tlTimeToReflect = "7ce28a3c-5f93-4434-918e-1e74f9fc71d8"
	tlVenomous      = "fc73bd1b-c713-4825-9f2d-f6ae95dddf09"
	tlTriton        = "55b72176-e428-4d2a-a701-237e8c8de22e"
	tlBarrage       = "26a55f91-91a1-4a1e-86fe-6551fd64ea87"
	tlDruid         = "98e51f1a-ed6e-4286-a41b-e4656d08c934"
	tlShadow        = "f33d1132-064d-42f1-8814-95d27fde8bf8"
	tlCycle         = "5941374b-eeb8-4d0e-9367-f7f0f8b79739"
	tlKaust         = "af78c13f-67f8-42bf-b012-482a48af4f31"
	tlAxe           = "e024870c-af13-4ef3-be27-cdd84dab7d7d"
	tlStarfish      = "663d6c61-e269-4f2f-9d8f-49c4c23f05d8"
	tlReservoir     = "9d1c5987-3572-4bf9-b01c-eb6e98a7da77"
	tlScavenger     = "ce068b46-9301-42fb-9db1-9c0da5275d89"
	tlTyvar         = "a21d321b-2172-4577-a05b-399a019e3448"
	tlGorespawn     = "197809b7-1ddb-4329-8d82-7651696538a8"
	tlStrategist    = "1b788680-28e3-4378-9607-bd42acb4fbad"
	tlFury          = "97079964-7a2e-42c5-ad4a-9015c18a1e97"
	tlKaito         = "17fd42f6-f388-4ffc-8fec-ca9ada2506ee"
	tlGrixis        = "0099011e-af71-41cf-9faa-f43d651a4b23"
	tlZurgo         = "941c9acd-2773-456a-88d5-0537735f93c6"
	tlRinoa         = "47b29cf9-8ef3-4b6a-a9a3-3ab822c5dea4"
	tlChicken       = "e2177cdd-da89-4f7d-a161-788fa33451f9"
	tlBeast         = "191ba5f0-45f4-4b7f-910d-4bd4d2d28b33"
)

func tlTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	return g, g.Seats[0], g.Seats[1]
}

// tlBounceAndReturn returns the permanent to its owner's hand and puts its card
// back onto the battlefield: a new object with the old instance ID. (A return
// from exile gives the card a new ID; a hand or a graveyard does not.)
func tlBounceAndReturn(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	c := effectstest.B12Card(t, g, id)
	g.BeginEventBatchForTest() // it happens after the event under test, not with it
	effectstest.BounceAndReturnForTest(t, g, id, c.Owner)
	if back := effectstest.B12Card(t, g, id); back.ObjectEpoch == c.ObjectEpoch {
		t.Fatal("the card that came back is not a new object")
	}
}

// tlBlock attacks opp with attacker, blocks it with blocker and stops in the
// declare blockers step.
func tlBlock(t *testing.T, g *game.Game, opp, attacker, blocker uuid.UUID) {
	t.Helper()
	effectstest.DeclareAttack(t, g, opp, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
}

func tlCast(t *testing.T, g *game.Game, me *game.Player, name, typeLine, oracle string, targets ...uuid.UUID) error {
	t.Helper()
	id := effectstest.HandCardOf(g, me, name, typeLine, "", oracle)
	return g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(targets...)})
}

// --- A card in exile ---------------------------------------------------------

func TestSoovrilWantsTheCardsLatestExileToBeFromTheGraveyard(t *testing.T) {
	g, me, _ := tlTable(t)
	soovril := effectstest.B12Push(g, me.ID, "Soovril, Patient Antiquarian", "Legendary Creature — Orc Cleric", f100Soovril, 2, 3)
	second := effectstest.B12Push(g, me.ID, "Soovril Two", "Creature — Orc Cleric", f100Soovril, 2, 3)
	bolt := effectstest.GraveyardCardOf(g, me, "Bolt", "Instant", "{R}", "")
	zone := func(k game.ZoneKind) game.ZoneRef {
		if k == game.ZoneExile {
			return game.ZoneRef{Kind: k}
		}
		return game.ZoneRef{Kind: k, Owner: me.ID}
	}
	path := []game.ZoneKind{game.ZoneGraveyard, game.ZoneExile, game.ZoneHand, game.ZoneExile}
	for i := 1; i < len(path); i++ {
		if err := g.MoveCardByID(zone(path[i-1]), zone(path[i]), bolt); err != nil {
			t.Fatalf("%s to %s: %v", path[i-1], path[i], err)
		}
	}
	if err := g.ActivateCatalogAbility(me.ID, soovril, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bolt)}); err == nil {
		t.Error("a card last exiled from the hand was a legal target")
	}
	for _, step := range [][2]game.ZoneKind{{game.ZoneExile, game.ZoneGraveyard}, {game.ZoneGraveyard, game.ZoneExile}} {
		if err := g.MoveCardByID(zone(step[0]), zone(step[1]), bolt); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.ActivateCatalogAbility(me.ID, second, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bolt)}); err != nil {
		t.Errorf("a card last exiled from the graveyard should be a legal target: %v", err)
	}
}

// --- "that blocked or was blocked this turn" ---------------------------------

func TestACreatureThatLeftAfterBlockingDidNotBlock(t *testing.T) {
	for _, tc := range []struct{ name, oracle, attackerType string }{
		{"You Cannot Pass!", tlYouCannotPass, "Legendary Creature — Zombie"},
		{"Time to Reflect", tlTimeToReflect, "Legendary Creature — Zombie"},
		{"Sizzling Barrage", tlBarrage, "Creature — Bear"},
	} {
		for _, returned := range []bool{false, true} {
			g, me, opp := tlTable(t)
			attacker := effectstest.B12Creature(g, me.ID, "Attacker", tc.attackerType, 0, 9)
			blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 0, 9)
			tlBlock(t, g, opp.ID, attacker, blocker)
			if returned {
				tlBounceAndReturn(t, g, blocker)
			}
			err := tlCast(t, g, me, tc.name, "Instant", tc.oracle, blocker)
			if returned && err == nil {
				t.Errorf("%s: a creature that left and returned since it blocked was a legal target", tc.name)
			}
			if !returned && err != nil {
				t.Errorf("%s: the blocker should be a legal target: %v", tc.name, err)
			}
		}
	}
}

func TestVenomousBreathSparesABlockerThatIsANewObject(t *testing.T) {
	g, me, opp := tlTable(t)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 0, 9)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 0, 9)
	tlBlock(t, g, opp.ID, attacker, blocker)
	if err := tlCast(t, g, me, "Venomous Breath", "Instant", tlVenomous, attacker); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	tlBounceAndReturn(t, g, blocker)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(blocker) {
		t.Error("the returned creature, which never blocked, was destroyed")
	}
}

func TestVenomousBreathStillReadsAChosenCreatureThatLeft(t *testing.T) {
	g, me, opp := tlTable(t)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 0, 9)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 0, 9)
	tlBlock(t, g, opp.ID, attacker, blocker)
	if err := tlCast(t, g, me, "Venomous Breath", "Instant", tlVenomous, attacker); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	tlBounceAndReturn(t, g, attacker)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(blocker) {
		t.Error("the creature that blocked the chosen creature survived because the chosen one left")
	}
}

func TestVenomousBreathOnANewObjectIgnoresTheOldOnesBlock(t *testing.T) {
	g, me, opp := tlTable(t)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 0, 9)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 0, 9)
	tlBlock(t, g, opp.ID, attacker, blocker)
	tlBounceAndReturn(t, g, attacker)
	if err := tlCast(t, g, me, "Venomous Breath", "Instant", tlVenomous, attacker); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(blocker) {
		t.Error("the creature that blocked the old object was destroyed")
	}
}

func TestTritonTacticsLeavesAnAttackerThatIsANewObjectUntapped(t *testing.T) {
	g, me, opp := tlTable(t)
	attacker := effectstest.B12Creature(g, me.ID, "Attacker", "Creature — Bear", 0, 9)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Bear", 0, 9)
	tlBlock(t, g, opp.ID, attacker, blocker)
	if err := tlCast(t, g, me, "Triton Tactics", "Instant", tlTriton, blocker); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	tlBounceAndReturn(t, g, attacker)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.B16Tapped(t, g, attacker) {
		t.Error("the returned attacker, which was never blocked, was tapped")
	}
}

func TestFyndhornDruidThatReturnedWasNotBlocked(t *testing.T) {
	g, me, opp := tlTable(t)
	druid := effectstest.B12Push(g, me.ID, "Fyndhorn Druid", "Creature — Elf Druid", tlDruid, 2, 2)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 5)
	tlBlock(t, g, opp.ID, druid, wall)
	tlBounceAndReturn(t, g, druid)
	life := me.Life
	effectstest.Destroy(t, g, druid)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life {
		t.Errorf("a Druid that was not blocked since it returned gained %d life", me.Life-life)
	}
}

// --- A card discarded, drawn or cast this turn -------------------------------

func TestShadowOfTheGraveLeavesACardThatDiedAfterItsDiscard(t *testing.T) {
	g, me, _ := tlTable(t)
	bear := effectstest.HandCardOf(g, me, "Bear", "Creature — Bear", "{1}{G}", "")
	kept := effectstest.HandCardOf(g, me, "Kept", "Creature — Bear", "{1}{G}", "")
	effectstest.LengDiscard(t, g, me, bear, kept)
	effectstest.B30Reanimate(t, g, bear, me.ID)
	effectstest.Destroy(t, g, bear)
	if err := tlCast(t, g, me, "Shadow of the Grave", "Instant", tlShadow); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(bear) {
		t.Error("a card that died after it was discarded and reanimated came back to hand")
	}
	if !me.Hand.Contains(kept) {
		t.Error("the discarded card did not come back to hand")
	}
}

func TestQuicksilverServitorIgnoresACardThatLeftTheHandItWasPutInto(t *testing.T) {
	g, me, _ := tlTable(t)
	effectstest.B12Push(g, me.ID, "Quicksilver Servitor", "Creature — Phyrexian Cleric", f099Servitor, 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Counter Bear", "Creature — Bear", 2, 2)
	effectstest.PutCounters(t, g, bear, game.CounterPlusOne, 1)
	spell := effectstest.GraveyardCardOf(g, me, "Sorcery", "Sorcery", "", "")
	hand, yard := game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}
	if err := g.MoveCardByID(yard, hand, spell); err != nil {
		t.Fatal(err)
	}
	effectstest.LengDiscard(t, g, me, spell)
	g.WithWriteLock(func() {
		c, _ := g.LookupCardForEffect(spell)
		g.GrantCastPermissionToCardsForEffect(game.CastPermission{Player: me.ID, Zone: game.ZoneGraveyard}, []game.Card{c})
	})
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{FromZone: string(game.ZoneGraveyard)}); err != nil {
		t.Fatalf("cast from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ProliferatePrompt(g) != nil {
		t.Error("a spell cast from the graveyard counted as one put into your hand this turn")
	}
}

func TestShadowOfTheGraveReturnsAMadnessCardYouDeclinedToCast(t *testing.T) {
	g, me, _ := tlTable(t)
	temper := effectstest.HandCardOf(g, me, "Fiery Temper", "Instant", "{1}{R}{R}", effectstest.FieryTemperOracle)
	effectstest.LengDiscard(t, g, me, temper)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Graveyard.Contains(temper) {
		t.Fatal("the declined madness card is not in the graveyard")
	}
	if err := tlCast(t, g, me, "Shadow of the Grave", "Instant", tlShadow); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(temper) {
		t.Error("CR 702.35c: the discarded madness card should come back to hand")
	}
}

func TestCycleOfLifeWantsTheCastThatMadeThisCreatureToBeYours(t *testing.T) {
	g, me, opp := tlTable(t)
	cycle := effectstest.PushCatalogPermanent(g, me.ID, "Cycle of Life", "Enchantment", tlCycle, false)
	bear := effectstest.B12PlayFromHand(t, g, "Bear Cub", "Creature — Bear", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() {
		if err := g.ExileCardForEffect(bear); err != nil {
			t.Fatal(err)
		}
		c, _ := g.LookupCardForEffect(bear)
		g.GrantCastPermissionToCardsForEffect(game.CastPermission{Player: opp.ID, Zone: game.ZoneExile, Timing: game.TimingFlash}, []game.Card{c})
	})
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(opp.ID, bear, game.CastSpellParams{FromZone: string(game.ZoneExile)}); err != nil {
		t.Fatalf("the opponent casts the card: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the opponent's creature did not resolve")
	}
	if err := g.ActivateCatalogAbility(me.ID, cycle, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("a creature the opponent cast was a legal target for \"you cast this turn\"")
	}
}

// --- What a permanent did or had done to it this turn -------------------------

func TestKaustIgnoresACreatureThatReturnedAfterItWasTurnedFaceUp(t *testing.T) {
	for _, returned := range []bool{false, true} {
		g, me, opp := tlTable(t)
		effectstest.PushCatalogPermanent(g, me.ID, "Kaust, Eyes of the Glade", "Legendary Creature — Dryad Detective", tlKaust, false)
		effectstest.SeedLibrary(me, "A", "B")
		id := effectstest.MkmB1CastFaceDown(t, g, "Bubble Smuggler", "Creature — Octopus Fish", effectstest.MkmBubbleSmugglerOracle, 2, 1)
		g.WithWriteLock(func() {
			if !g.TurnFaceUpForEffect(uuid.Nil, me.ID, id) {
				t.Fatal("not turned face up")
			}
		})
		effectstest.PassPriorityAroundTable(t, g)
		if returned {
			tlBounceAndReturn(t, g, id)
		}
		hand := me.Hand.Size()
		effectstest.DealCombatDamageToPlayer(g, id, opp.ID, 2)
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Hand.Size() - hand; (got == 1) == returned {
			t.Errorf("returned=%v: %d cards drawn", returned, got)
		}
	}
}

func TestThirstingAxeIgnoresWhatTheOldObjectFought(t *testing.T) {
	g, me, opp := tlTable(t)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 5)
	wall := effectstest.B12Creature(g, opp.ID, "Wall", "Creature — Wall", 0, 9)
	axe := effectstest.SeedEquipment(g, me.ID, "Thirsting Axe", tlAxe)
	tlBlock(t, g, opp.ID, bear, wall)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	effectstest.PassPriorityAroundTable(t, g)
	tlBounceAndReturn(t, g, bear)
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.FillPool(me, 2)
	if err := g.ActivateCatalogAbility(me.ID, axe, 0, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the returned creature, which fought nothing, was not sacrificed")
	}
}

func TestBeastLosesFlyingWhenHeReturnsAsANewObject(t *testing.T) {
	g, me, _ := tlTable(t)
	beast := effectstest.B12Push(g, me.ID, "Beast, Erudite Aerialist", "Legendary Creature — Mutant Scientist Hero", tlBeast, 3, 3)
	if err := g.AddCounterBy(me.ID, beast, game.CounterPlusOne, 1); err != nil {
		t.Fatal(err)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, beast, "flying") {
		t.Fatal("no flying after the counter")
	}
	tlBounceAndReturn(t, g, beast)
	if effectstest.HasKeywordOnBattlefield(t, g, beast, "flying") {
		t.Error("the returned Beast flies for a counter put on the old object")
	}
}

func TestSpinyStarfishCountsOnlyThisObjectsRegenerations(t *testing.T) {
	for _, tc := range []struct {
		name string
		do   func(*testing.T, *game.Game, uuid.UUID)
		want int
	}{
		{"returned before the end step", func(t *testing.T, g *game.Game, fish uuid.UUID) {
			tlBounceAndReturn(t, g, fish)
			effectstest.AdvanceToStepOnThisTurn(t, g, game.StepEnd)
		}, 0},
		{"exiled with the trigger on the stack", func(t *testing.T, g *game.Game, fish uuid.UUID) {
			effectstest.AdvanceToStepOnThisTurn(t, g, game.StepEnd)
			g.WithWriteLock(func() { _ = g.ExileCardForEffect(fish) })
		}, 1},
		{"returned with the trigger on the stack", func(t *testing.T, g *game.Game, fish uuid.UUID) {
			effectstest.AdvanceToStepOnThisTurn(t, g, game.StepEnd)
			tlBounceAndReturn(t, g, fish)
		}, 1},
	} {
		g, me, _ := tlTable(t)
		fish := effectstest.B12Push(g, me.ID, "Spiny Starfish", "Creature — Starfish", tlStarfish, 0, 1)
		effectstest.B06AddMana(me, "U")
		if err := g.ActivateCatalogAbility(me.ID, fish, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.DestroyIt(t, g, fish)
		tc.do(t, g, fish)
		effectstest.PassPriorityAroundTable(t, g)
		if n := effectstest.CountOnBattlefield(g, "Starfish", me.ID); n != tc.want {
			t.Errorf("%s: %d Starfish tokens, want %d", tc.name, n, tc.want)
		}
	}
}

func TestDragonCultistDoesNotAddTwoObjectsDamage(t *testing.T) {
	g, me, opp := tlTable(t)
	gap227Background(g, me.ID, "Dragon Cultist", gap227DragonCultOracle)
	effectstest.B21Commander(g, me.ID, "My Commander", "Legendary Creature — Human", 3, 3)
	src := effectstest.B12Creature(g, me.ID, "Hitter", "Creature — Bear", 5, 5)
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 1, 9)
	effectstest.Pr6Damage(t, g, src, victim, 3)
	tlBounceAndReturn(t, g, src)
	effectstest.Pr6Damage(t, g, src, victim, 2)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountOnBattlefield(g, "Dragon", me.ID); n != 0 {
		t.Errorf("%d Dragons for two sources that dealt 3 and 2, want 0", n)
	}
}

func TestChurningReservoirReadsWhoControlledThePermanentWhenTheOilCameOff(t *testing.T) {
	for _, mineThen := range []bool{false, true} {
		g, me, opp := tlTable(t)
		reservoir := effectstest.PushCatalogPermanent(g, me.ID, "Churning Reservoir", "Artifact", tlReservoir, false)
		then, now := opp, me
		if mineThen {
			then, now = me, opp
		}
		bear := effectstest.PushVanillaCreature(g, then.ID, "Oily Bear", 2, 2)
		effectstest.PutCounters(t, g, bear, "oil", 1)
		if err := g.AddCounter(bear, "oil", -1); err != nil {
			t.Fatal(err)
		}
		g.WithWriteLock(func() {
			if !g.GainControlForEffect(uuid.Nil, bear, now.ID, game.Duration{}, "test") {
				t.Fatal("control did not change")
			}
			g.RecomputeLayersIfStaleLocked()
		})
		g.RunStateChecksForTest()
		effectstest.B06AddMana(me, "C", "C")
		err := g.ActivateCatalogAbility(me.ID, reservoir, 0, game.ActivateAbilityParams{})
		if (err == nil) != mineThen {
			t.Errorf("I controlled it as the oil came off: %v; activation error: %v", mineThen, err)
		}
	}
}

func TestSilumgarScavengerThatReturnedDidNotExploitTheOldOnesCreature(t *testing.T) {
	g, me, _, fodder := effectstest.VowExploitTable(t)
	id := effectstest.ExploitCast(t, g, me, "Silumgar Scavenger", "Creature — Zombie Bird", tlScavenger)
	effectstest.AnswerOwnPermanents(t, g, me.ID, fodder)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B30Reanimate(t, g, fodder, me.ID)
	tlBounceAndReturn(t, g, id)
	effectstest.NghcPassOnce(t, g)
	effectstest.AnswerOwnPermanents(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B18Kill(t, g, fodder)
	if got := effectstest.CountersOn(g, id, game.CounterPlusOne); got != 1 {
		t.Fatalf("%d +1/+1 counters, want 1", got)
	}
	if effectstest.HasKeywordOnBattlefield(t, g, id, "haste") {
		t.Error("the returned Scavenger, which exploited nothing, gained haste")
	}
}

func TestFreeRangeChickenThatReturnedHasNoEarlierTotals(t *testing.T) {
	g, me, _ := tlTable(t)
	chicken := effectstest.B12Push(g, me.ID, "Free-Range Chicken", "Creature — Bird", tlChicken, 3, 3)
	// Two dice have eleven totals, so twelve rolls repeat one.
	for i := 0; i < 12; i++ {
		if err := g.ActivateCatalogAbility(me.ID, chicken, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Battlefield.Contains(chicken) {
			t.Fatalf("activation %d: sacrificed for a total an earlier object rolled", i+1)
		}
		tlBounceAndReturn(t, g, chicken)
	}
}

func TestThreeTreeMascotThatReturnedMayActivateAgain(t *testing.T) {
	g, me, _ := tlTable(t)
	mascot := effectstest.PushCatalogPermanent(g, me.ID, "Three Tree Mascot", "Artifact Creature — Shapeshifter", effectstest.B40ThreeTreeMascotOracle, false)
	effectstest.B06AddMana(me, "C", "C")
	effectstest.B40TapForMana(t, g, me.ID, mascot, 0, "U")
	tlBounceAndReturn(t, g, mascot)
	if err := g.ActivateManaAbility(me.ID, mascot, 0, game.ManaAbilityParams{}); err != nil {
		t.Errorf("the returned Mascot has not activated its ability: %v", err)
	}
}

// --- "one of them", "those creatures": the objects of the batch --------------

func TestAnAttackerThatReturnedIsNotOneOfThoseCreatures(t *testing.T) {
	g, me, opp := tlTable(t)
	effectstest.B12Push(g, me.ID, "Tyvar the Bellicose", "Legendary Creature — Elf Warrior", tlTyvar, 5, 4)
	effectstest.B12Push(g, me.ID, "Frenzied Gorespawn", "Creature — Horror", tlGorespawn, 4, 4)
	effectstest.B12Push(g, opp.ID, "Sabotage Strategist", "Creature — Vedalken Ranger", tlStrategist, 2, 2)
	stayed := effectstest.B12Creature(g, me.ID, "Stayed", "Creature — Elf Scout", 3, 3)
	left := effectstest.B12Creature(g, me.ID, "Left", "Creature — Elf Scout", 3, 3)
	effectstest.DeclareAttack(t, g, opp.ID, stayed, left)
	tlBounceAndReturn(t, g, left)
	effectstest.B30SettleOrder(t, g)
	for _, kw := range []string{"deathtouch", "menace"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, stayed, kw) {
			t.Errorf("the attacker that stayed has no %s", kw)
		}
		if effectstest.HasKeywordOnBattlefield(t, g, left, kw) {
			t.Errorf("the returned creature, which did not attack, gained %s", kw)
		}
	}
	if p := effectstest.EffectivePower(t, g, stayed); p != 2 {
		t.Errorf("the attacker that stayed has power %d, want 2", p)
	}
	if p := effectstest.EffectivePower(t, g, left); p != 3 {
		t.Errorf("the returned creature has power %d, want 3", p)
	}
}

func TestADamageDealerThatReturnedIsNotOneOfThoseCreatures(t *testing.T) {
	for _, tc := range []struct{ name, typeLine, oracle string }{
		{"Descendants' Fury", "Enchantment", tlFury},
		{"Kaito, Dancing Shadow", "", tlKaito},
		{"The King of Grixis", "Legendary Creature — Human", tlGrixis},
	} {
		for _, returned := range []bool{false, true} {
			g, me, opp := tlTable(t)
			if tc.typeLine == "" {
				effectstest.S82Walker(g, me.ID, tc.name, tc.oracle, 3)
			} else {
				effectstest.B12Push(g, me.ID, tc.name, tc.typeLine, tc.oracle, 4, 4)
			}
			dragon := effectstest.B12Creature(g, me.ID, "Hitter", "Creature — Dragon", 2, 2)
			effectstest.DealCombatDamageToPlayer(g, dragon, opp.ID, 2)
			g.RunStateChecksForTest()
			if returned {
				tlBounceAndReturn(t, g, dragon)
			}
			effectstest.PassPriorityAroundTable(t, g)
			c := effectstest.LatestChooseCards(g, me.ID)
			offered := c != nil && effectstest.HasID(c.ChooseCards, dragon)
			if offered == returned {
				t.Errorf("%s, returned=%v: offered the creature = %v", tc.name, returned, offered)
			}
		}
	}
}

func TestZurgoAndOjutaiDoesNotReturnADragonThatIsANewObject(t *testing.T) {
	for _, returned := range []bool{false, true} {
		g, me, opp := tlTable(t)
		effectstest.B12Push(g, me.ID, "Zurgo and Ojutai", "Legendary Creature — Orc Dragon", tlZurgo, 4, 4)
		dragon := effectstest.B12Creature(g, me.ID, "Hitter", "Creature — Dragon", 2, 2)
		effectstest.SeedLibrary(me, "A", "B", "C")
		effectstest.DealCombatDamageToPlayer(g, dragon, opp.ID, 2)
		g.RunStateChecksForTest()
		if returned {
			tlBounceAndReturn(t, g, dragon)
		}
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.LatestChooseCards(g, me.ID)
		if c == nil || len(c.ChooseCards) != 3 {
			t.Fatalf("no look at the top three: %+v", c)
		}
		effectstest.AnswerChooseCards(t, g, me.ID, c.ChooseCards[0])
		if order := effectstest.LatestChoiceOfKindFor(g, game.PendingChoicePutInLibrary, me.ID); order != nil {
			if err := g.ResolvePutInLibrary(order.ID, me.ID, order.ScryCards, nil); err != nil {
				t.Fatal(err)
			}
		}
		back := effectstest.LatestChooseCards(g, me.ID)
		offered := back != nil && effectstest.HasID(back.ChooseCards, dragon)
		if offered == returned {
			t.Errorf("returned=%v: offered the Dragon = %v", returned, offered)
		}
	}
}

func TestRinoaDoesNotReturnAnAttackerThatDiedAgain(t *testing.T) {
	g, me, opp := tlTable(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Rinoa, Angel Wing", "Legendary Creature — Human Rebel Warlock", tlRinoa, false)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	g.RunStateChecksForTest()
	effectstest.B30Reanimate(t, g, bear, me.ID)
	g.WithWriteLock(func() { _ = g.DestroyPermanentForEffect(bear) })
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestChooseCards(g, me.ID); p != nil && effectstest.HasID(p.ChooseCards, bear) {
		t.Error("offered a card whose latest death was not as an attacker")
	}
}

func TestMadcapJesterGrantsNothingOverACardThatLeftExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := gapB02Active(g)
	tops := gapB02JesterAttacks(t, g, me)
	effectstest.PassPriorityAroundTable(t, g)
	pr := effectstest.LatestTriggerPromptFor(g, me.ID)
	if pr == nil {
		t.Fatal("no \"you may play those cards\" offer")
	}
	var moved uuid.UUID
	for owner, id := range tops {
		hand, exile := game.ZoneRef{Kind: game.ZoneHand, Owner: owner}, game.ZoneRef{Kind: game.ZoneExile}
		if err := g.MoveCardByID(exile, hand, id); err != nil {
			t.Fatal(err)
		}
		if err := g.MoveCardByID(hand, exile, id); err != nil {
			t.Fatal(err)
		}
		moved = id
		break
	}
	if err := g.ResolveTriggerPrompt(pr.ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range tops {
		perm := g.CastPermissionOnCardByIDForEffect(id)
		if granted := perm != nil && perm.Player == me.ID; granted == (id == moved) {
			t.Errorf("card exiled again from a hand: %v; granted: %v", id == moved, granted)
		}
	}
}

func TestDunbarrowRevivalistBoonSkipsACreatureThatReturned(t *testing.T) {
	g, me, _ := effectstest.EoTable(t)
	effectstest.EnterFromHand(t, g, me.ID, "Dunbarrow Revivalist", "Creature — Human Warlock", f101RevivalistOracle)
	effectstest.PassPriorityAroundTable(t, g)
	bear := effectstest.EnterFromHand(t, g, me.ID, "Grizzly Bears", "Creature — Bear", "")
	g.RunStateChecksForTest()
	tlBounceAndReturn(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Wicked Role" && c.AttachedTo.ID == bear {
			t.Error("the Role was attached to a creature that is not one of those that entered")
		}
	}
}

// --- counting the objects of one card -----------------------------------------

// A creature that attacks, returns as a new object and attacks again in an
// additional combat is two creatures that attacked (CR 400.7). One that stays
// and attacks in both combats is one.
func TestACreatureThatReturnedAndAttackedAgainCountsAsAnother(t *testing.T) {
	for _, returned := range []bool{true, false} {
		g, me, opp := tlTable(t)
		g.WithWriteLock(func() {
			g.AddPhasesForEffect(uuid.Nil, game.PhaseAnchor{Kind: game.AnchorThisMainPhase}, game.PhaseKindCombat)
		})
		bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
		effectstest.DeclareAttack(t, g, opp.ID, bear)
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		if returned {
			tlBounceAndReturn(t, g, bear)
			// Haste, so that it may attack.
			g.WithWriteLock(func() {
				ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: me.ID, SourceCardID: uuid.New()})
				if err := (effects.GrantKeywordUntilEOT{Target: bear, Keywords: []string{"haste"}, Label: "haste"}).Apply(ctx); err != nil {
					t.Fatal(err)
				}
			})
		} else {
			effectstest.UntapForTest(g, bear)
		}
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		effectstest.DeclareAttack(t, g, opp.ID, bear)
		effectstest.AdvanceTo(t, g, game.StepEndCombat)
		if got := effects.MinasTirithAttackedWithTwo(g, me.ID, uuid.Nil); got != returned {
			t.Errorf("returned %v: attacked with two = %v (Minas Tirith)", returned, got)
		}
		if got := effects.AttackedWithAtLeastThisTurn(2)(g, me.ID); got != returned {
			t.Errorf("returned %v: attacked with two = %v (Windbrisk Heights)", returned, got)
		}
		want := 1
		if returned {
			want = 2
		}
		if got := effects.SncCreaturesYouControlledThatDealtCombatDamageToAPlayer(g, me.ID); got != want {
			t.Errorf("returned %v: %d creatures dealt combat damage, want %d (Excess)", returned, got, want)
		}
	}
}

// A Chicken that left and came back while its ability waited is not "this
// creature": the roll neither pumps nor sacrifices it (CR 400.7).
func TestFreeRangeChickenThatReturnedIsNotTheOneThatRolled(t *testing.T) {
	for i := 0; i < 60; i++ { // a double comes up about ten times
		g, me, _ := tlTable(t)
		chicken := effectstest.B12Push(g, me.ID, "Free-Range Chicken", "Creature — Bird", tlChicken, 3, 3)
		if err := g.ActivateCatalogAbility(me.ID, chicken, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatal(err)
		}
		tlBounceAndReturn(t, g, chicken)
		effectstest.PassPriorityAroundTable(t, g)
		c := effectstest.B12Card(t, g, chicken)
		if p := c.CurrentPower(); p != 3 {
			t.Fatalf("roll %d: the new Chicken has power %d, want 3", i+1, p)
		}
	}
}

// "If that creature was dealt excess damage this turn" is about the creature
// the Electromancer damaged, not an earlier object of the same card
// (CR 400.7), and still about it when it has died and come back.
func TestOverclockedElectromancerReadsTheExcessOfTheCreatureItDamaged(t *testing.T) {
	setup := func(t *testing.T, toughness int) (g *game.Game, me *game.Player, wall uuid.UUID, fight func()) {
		g, me, opp := tlTable(t)
		mancer := effectstest.M3cb1Push(g, me.ID, game.Card{Name: "Overclocked Electromancer", TypeLine: "Creature — Lizard Wizard",
			OracleID: gapB45Electromancer, ManaCost: "{2}{R}", Power: 2, Toughness: 2})
		wall = effectstest.M3cb1Push(g, opp.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: toughness})
		return g, me, wall, func() {
			gapB45AdvanceToAttackers(t, g, me, false)
			effectstest.DeclareAttack(t, g, opp.ID, mancer)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
			if err := g.DeclareBlocker(wall, mancer); err != nil {
				t.Fatalf("DeclareBlocker: %v", err)
			}
			effectstest.LockInBlocks(t, g)
			effectstest.PassPriorityAroundTable(t, g)
			effectstest.AdvanceTo(t, g, game.StepCombatDamage)
		}
	}
	t.Run("the earlier object's excess does not count", func(t *testing.T) {
		g, me, wall, fight := setup(t, 6)
		g.WithWriteLock(func() {
			ctx := effects.NewContext(g, &game.StackItem{ID: uuid.New(), Controller: me.ID, SourceCardID: uuid.New()})
			if err := (effects.DealDamage{Source: uuid.New(), Target: wall, Amount: 9}).Apply(ctx); err != nil {
				t.Fatal(err)
			}
		})
		tlBounceAndReturn(t, g, wall)
		fight() // 4 damage to an undamaged 0/6
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Counters["energy"]; got != 0 {
			t.Errorf("energy %d, want 0: the new object was dealt no excess damage", got)
		}
	})
	t.Run("the damaged creature comes back while the trigger waits", func(t *testing.T) {
		g, me, wall, fight := setup(t, 1)
		fight()
		if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneGraveyard, Owner: effectstest.B12Card(t, g, wall).Owner},
			game.ZoneRef{Kind: game.ZoneBattlefield}, wall); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Counters["energy"]; got != 3 {
			t.Errorf("energy %d, want 3 for the excess dealt to the creature that died", got)
		}
	})
}
