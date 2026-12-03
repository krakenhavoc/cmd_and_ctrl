package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f106_test.go — GAP7 batch f106 (#6479): Alchemy seek cards.

const (
	f106Crucias   = "e0e36c5a-0245-43ba-a832-95d343cae335"
	f106Norns     = "404d8766-28bc-427b-99a7-eb74c8d8bf18"
	f106Perilous  = "3bfb1c8d-ea6f-448a-b8a3-a879a27dfe4d"
	f106Drone     = "02a283fc-ca38-48fb-b53c-0d863fca4b08"
	f106Arius     = "a9efb84d-b19f-44b7-89a5-127c38b2ea6b"
	f106Mastasaur = "adb34f27-abfd-4323-9b5a-b68166213a46"
	f106Moose     = "de19cc3f-e93c-4fde-94e6-398565e1d747"
	f106Spectacle = "5c7f81ef-3c11-423c-a158-951275881f0b"
	f106Surge     = "75f77d67-6702-4311-870c-0209d3a687b6"
)

func TestF106CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f106Crucias: "Crucias, Titan of the Waves", f106Norns: "Norn's Disassembly", f106Perilous: "Perilous Iteration",
		f106Drone: "Urza's Construction Drone", f106Arius: "Arius, Flyby Trawler", f106Mastasaur: "Chomping Mastasaur",
		f106Moose: "Routeway Moose", f106Spectacle: "Spectacle of Destruction", f106Surge: "Surge of Acclaim",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f106Card(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

func f106EmptyHand(me *game.Player) { me.Hand.Cards = nil }

func f106HandCard(me *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: me.ID, Controller: me.ID})
	return id
}

func f106Attack(t *testing.T, g *game.Game, attacker uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(attacker, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF106NornsDisassemblySacrificesAHistoricPermanentToSeekAHistoricCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	norns := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Norn's Disassembly", OracleID: f106Norns, TypeLine: "Enchantment"})
	legend := effectstest.B12Push(g, me.ID, "Some Legend", "Legendary Creature — Human", "", 2, 2)
	ids := effectstest.GsSetLibrary(me, f106Card("Bear", "Creature — Bear", "{1}{G}"), f106Card("Sol Ring", "Artifact", "{1}"), f106Card("Lightning Bolt", "Instant", "{R}"))
	effectstest.ApaMana(me, "W", "C")
	effectstest.ApaActivate(t, g, me, norns, 0, game.ActivateAbilityParams{SacrificeIDs: []uuid.UUID{legend}})
	if g.Battlefield.Contains(legend) {
		t.Error("the historic permanent was not sacrificed")
	}
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[2]) {
		t.Error("the historic card was not the one sought")
	}
}

func TestF106NornsDisassemblyRefusesANonhistoricSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	norns := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Norn's Disassembly", OracleID: f106Norns, TypeLine: "Enchantment"})
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.ApaMana(me, "W", "C")
	if err := g.ActivateCatalogAbility(me.ID, norns, 0, game.ActivateAbilityParams{Strict: true, SacrificeIDs: []uuid.UUID{bear}}); err == nil {
		t.Error("a nonhistoric permanent paid the cost")
	}
}

func TestF106PerilousIterationSeeksOneSmallAndOneBigCardAndDiscardsThemNextTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f106Card("Small", "Instant", "{R}"), f106Card("Big", "Creature — Giant", "{4}{R}"))
	effectstest.CastCatalogSpell(t, g, "Perilous Iteration", "Sorcery", f106Perilous, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) || !me.Hand.Contains(ids[1]) {
		t.Fatal("the mana value 1 card and the mana value 5 card were not both sought")
	}
	effectstest.GsSetLibrary(me, f106Land0(), f106Land0(), f106Land0(), f106Land0(), f106Land0(), f106Land0())
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) || !me.Hand.Contains(ids[1]) {
		t.Fatal("the cards were discarded this turn, not at your next turn's end step")
	}
	for i := 0; g.Turn.ActiveSeat == 0 && i < 100; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	for i := 0; g.Turn.ActiveSeat != 0 && i < 400; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	effectstest.AdvanceToEndStepOf(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Error("the sought cards were not discarded at the beginning of your next turn's end step")
	}
}

func f106Land0() game.Card { return f106Card("Forest", "Basic Land — Forest", "") }

func TestF106AriusSeeksANonSharkAttacksAndDiscardsItAtTheEndStepGrowing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	arius := effectstest.B12Push(g, me.ID, "Arius, Flyby Trawler", "Legendary Creature — Shark Pirate", f106Arius, 1, 1)
	ids := effectstest.GsSetLibrary(me, f106Card("Shark", "Creature — Shark", "{2}{U}"), f106Card("Cat", "Creature — Cat", "{1}"))
	f106Attack(t, g, arius)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Fatal("the non-Shark card was not the one sought")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[1]) {
		t.Error("the sought card was not discarded at the beginning of the next end step")
	}
	if n := effectstest.FindBattlefieldCardForTest(g, arius).Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("Arius has %d +1/+1 counters, want 1 for the discard", n)
	}
}

func TestF106MastasaurDiscardsSeeksAndDealsTheDiscardedManaValue(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f106EmptyHand(me)
	big := f106HandCard(me, "Big Spell", "Sorcery", "{3}{R}")
	ids := effectstest.GsSetLibrary(me, f106Land0(), f106Card("Opt", "Instant", "{U}"))
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Chomping Mastasaur", "Creature — Dinosaur", f106Mastasaur, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, big)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) {
		t.Error("no nonland card was sought after the discard")
	}
	if opp.Life != life-4 {
		t.Errorf("opponent life %d → %d, want 4 damage (the discarded card's mana value)", life, opp.Life)
	}
}

func TestF106MastasaurWithAnEmptyHandStillSeeksAndDealsNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f106EmptyHand(me)
	ids := effectstest.GsSetLibrary(me, f106Card("Opt", "Instant", "{U}"))
	life := opp.Life
	effectstest.CastCatalogSpell(t, g, "Chomping Mastasaur", "Creature — Dinosaur", f106Mastasaur, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) {
		t.Error("the seek did not happen with nothing to discard")
	}
	if opp.Life != life {
		t.Error("damage was dealt with no discarded card")
	}
}

func TestF106RoutewayMoosePutsASoughtLandOntoTheBattlefieldTappedWhenSaddled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	moose := effectstest.B12Push(g, me.ID, "Routeway Moose", "Creature — Elk Mount", f106Moose, 3, 3)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, moose).Saddled = true })
	ids := effectstest.GsSetLibrary(me, f106Card("Opt", "Instant", "{U}"), f106Land0())
	f106Attack(t, g, moose)
	land := effectstest.FindBattlefieldCardForTest(g, ids[1])
	if land == nil || !land.Tapped {
		t.Fatalf("the land was not put onto the battlefield tapped: %+v", land)
	}
}

func TestF106RoutewayMooseDoesNothingWhenNotSaddled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	moose := effectstest.B12Push(g, me.ID, "Routeway Moose", "Creature — Elk Mount", f106Moose, 3, 3)
	ids := effectstest.GsSetLibrary(me, f106Land0())
	f106Attack(t, g, moose)
	if g.Battlefield.Contains(ids[0]) {
		t.Error("the Moose sought without being saddled")
	}
}

func TestF106SpectacleCountsDeathsThenSeeksAtUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spec := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Spectacle of Destruction", OracleID: f106Spectacle, TypeLine: "Enchantment"})
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 2, 2)
	effectstest.KillCreature(t, g, me.ID, bear)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FindBattlefieldCardForTest(g, spec).Counters["wreck"]; n != 1 {
		t.Fatalf("%d wreck counters, want 1", n)
	}
	ids := effectstest.GsSetLibrary(me, f106Land0(), f106Card("Opt", "Instant", "{U}"))
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FindBattlefieldCardForTest(g, spec).Counters["wreck"]; n != 0 {
		t.Errorf("%d wreck counters left, want 0", n)
	}
	if !me.Hand.Contains(ids[1]) {
		t.Error("no nonland card was sought at the upkeep")
	}
}

func TestF106SpectacleWithNoCounterDoesNotTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Spectacle of Destruction", OracleID: f106Spectacle, TypeLine: "Enchantment"})
	effectstest.GsSetLibrary(me, f106Card("Opt", "Instant", "{U}"), f106Card("Shock", "Instant", "{R}"), f106Card("Bolt", "Instant", "{R}"))
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Library.Cards) < 2 {
		t.Errorf("library %d: the turn drew one card and nothing was sought, want at least 2 left", len(me.Library.Cards))
	}
}

func TestF106SurgeOfAcclaimSeeksANonlandCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f106Land0(), f106Card("Opt", "Instant", "{U}"))
	effectstest.CastCatalogSpellWithModes(t, g, "Surge of Acclaim", "Instant", f106Surge, []int{1})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the nonland card was not sought")
	}
}

func TestF106SurgeOfAcclaimSeeksACardWithStartYourEngines(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	racer := f106Card("Racer", "Creature — Human", "{1}{R}")
	racer.Keywords = []string{game.KeywordStartYourEngines}
	ids := effectstest.GsSetLibrary(me, f106Card("Opt", "Instant", "{U}"), racer)
	effectstest.CastCatalogSpellWithModes(t, g, "Surge of Acclaim", "Instant", f106Surge, []int{0})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the start-your-engines card was not sought")
	}
}

func TestF106SurgeOfAcclaimWithMaxSpeedChoosesBoth(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	racer := f106Card("Racer", "Creature — Human", "{1}{R}")
	racer.Keywords = []string{game.KeywordStartYourEngines}
	ids := effectstest.GsSetLibrary(me, racer, f106Card("Opt", "Instant", "{U}"))
	g.SetSpeedForTest(me.ID, 4)
	effectstest.CastCatalogSpellWithModes(t, g, "Surge of Acclaim", "Instant", f106Surge, []int{0, 1})
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) || !me.Hand.Contains(ids[1]) {
		t.Error("both bullets did not happen with max speed")
	}
}

func TestF106DroneConjuresTheThreeLandsIntoTheLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.GsSetLibrary(me, f106Card("Bear", "Creature — Bear", "{1}{G}"))
	effectstest.CastCatalogSpell(t, g, "Urza's Construction Drone", "Artifact Creature — Construct", f106Drone, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	names := map[string]bool{}
	for _, c := range me.Library.Cards {
		names[c.Name] = true
		if c.Name != "Bear" && c.Owner != me.ID {
			t.Errorf("%s is owned by %v, want the controller", c.Name, c.Owner)
		}
	}
	for _, n := range []string{"Urza's Mine", "Urza's Power Plant", "Urza's Tower"} {
		if !names[n] {
			t.Errorf("%s was not conjured into the library", n)
		}
	}
	if len(me.Library.Cards) != 4 {
		t.Errorf("library %d, want 4", len(me.Library.Cards))
	}
}

func TestF106DroneAttackingSeeksAnUrzasLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := effectstest.GsSetLibrary(me, f106Card("Bear", "Creature — Bear", "{1}{G}"), f106Card("Urza's Mine", "Land — Urza's Mine", ""))
	drone := effectstest.B12Push(g, me.ID, "Urza's Construction Drone", "Artifact Creature — Construct", f106Drone, 3, 3)
	f106Attack(t, g, drone)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the Urza's land was not sought when the Drone attacked")
	}
}

func TestF106DroneDyingSeeksAnUrzasLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f106Card("Bear", "Creature — Bear", "{1}{G}"),
		f106Card("Urza's Tower", "Land — Urza's Tower", ""), f106Land0())
	drone := effectstest.B12Push(g, me.ID, "Urza's Construction Drone", "Artifact Creature — Construct", f106Drone, 3, 3)
	effectstest.KillCreature(t, g, me.ID, drone)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[2]) {
		t.Error("the Urza's land was not the card sought")
	}
}

func TestF106CruciasDiscardsForATreasureAndSeeksAGreaterCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Crucias, Titan of the Waves", "Legendary Creature — Human Pirate", f106Crucias, 3, 1)
	f106EmptyHand(me)
	two := f106HandCard(me, "Two", "Sorcery", "{1}{B}")
	ids := effectstest.GsSetLibrary(me, f106Card("One", "Instant", "{B}"), f106Card("Two B", "Instant", "{1}{R}"), f106Card("Five", "Creature — Giant", "{4}{R}"))
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, two)
	effectstest.BlbSTPickOption(t, g, me.ID, "Ambitious — seek a card with greater mana value than the discarded card")
	if !me.Hand.Contains(ids[2]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Error("the card with greater mana value was not sought")
	}
	treasures := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me.ID && c.Name == "Treasure" {
			treasures++
		}
	}
	if treasures != 1 {
		t.Errorf("%d Treasures, want 1", treasures)
	}
}

func TestF106CruciasExpedientSeeksALesserCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Crucias, Titan of the Waves", "Legendary Creature — Human Pirate", f106Crucias, 3, 1)
	f106EmptyHand(me)
	two := f106HandCard(me, "Two", "Sorcery", "{1}{B}")
	ids := effectstest.GsSetLibrary(me, f106Card("Five", "Creature — Giant", "{4}{R}"), f106Card("One", "Instant", "{B}"))
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, two)
	effectstest.BlbSTPickOption(t, g, me.ID, "Expedient — seek a card with lesser mana value than the discarded card")
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the card with lesser mana value was not sought")
	}
}
