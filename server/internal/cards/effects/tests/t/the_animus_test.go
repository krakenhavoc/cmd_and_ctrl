package testst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// the_animus_test.go — #6124: a memory counter put on a card as it is
// exiled, a target clause for "creature card in exile with a memory counter
// on it", and a copy of that card lasting until your next turn whose values
// stay fixed once it begins.

const theAnimusOracle = "7e0062fb-aff8-4c41-96eb-1af656d8b195"

func TestTheAnimusIsFullWithNoCaveats(t *testing.T) {
	spec, ok := effects.Lookup(theAnimusOracle)
	if !ok {
		t.Fatal("The Animus is not registered")
	}
	if spec.Name != "The Animus" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%q: %v with caveats %v, want The Animus, full with none", spec.Name, spec.Completeness, spec.Caveats)
	}
	known := false
	for _, k := range game.KnownCardCounters {
		known = known || k == game.CounterMemory
	}
	if !known {
		t.Error("the memory counter is missing from KnownCardCounters")
	}
}

// theAnimusTable puts The Animus and a legendary creature on seat 0's
// battlefield.
func theAnimusTable(t *testing.T) (g *game.Game, me, opp *game.Player, animus, hero uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	animus = effectstest.B12Push(g, me.ID, "The Animus", "Legendary Artifact", theAnimusOracle, 0, 0)
	hero = effectstest.B12Creature(g, me.ID, "Hero of Legend", "Legendary Creature — Human Assassin", 3, 3)
	return g, me, opp, animus, hero
}

// theAnimusExiled puts a creature card owned by `owner` into exile with
// `memory` memory counters on it.
func theAnimusExiled(g *game.Game, owner uuid.UUID, name string, power, toughness, memory int) uuid.UUID {
	id := uuid.New()
	c := game.Card{
		InstanceID: id, Name: name, TypeLine: "Creature — Giant", Power: power, Toughness: toughness,
		Owner: owner, Controller: owner,
	}
	if memory > 0 {
		c.Counters = map[string]int{game.CounterMemory: memory}
	}
	g.Exile.PushTop(c)
	return id
}

func TestTheAnimusExilesALegendaryCreatureCardWithAMemoryCounter(t *testing.T) {
	g, me, opp, _, _ := theAnimusTable(t)
	legend := uuid.New()
	opp.Graveyard.PushTop(game.Card{
		InstanceID: legend, Name: "Fallen Legend", TypeLine: "Legendary Creature — Human", Power: 4, Toughness: 4,
		Owner: opp.ID, Controller: opp.ID,
	})
	plain := uuid.New()
	opp.Graveyard.PushTop(game.Card{
		InstanceID: plain, Name: "Fallen Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.AdvanceTo(t, g, game.StepEnd)
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for the graveyard card")
	}
	if effectstest.HasID(p.PickTargetCards, plain) {
		t.Error("a nonlegendary creature card was offered")
	}
	effectstest.AnswerPickTarget(t, g, legend)
	effectstest.PassPriorityAroundTable(t, g)
	z := g.FindCardZoneForEffect(legend)
	if z == nil || z.Kind != game.ZoneExile {
		t.Fatalf("the legendary card is in %v, want exile", z)
	}
	c, _ := g.LookupCardForEffect(legend)
	if c.Counters[game.CounterMemory] != 1 {
		t.Errorf("memory counters %d, want 1", c.Counters[game.CounterMemory])
	}
	if pz := g.FindCardZoneForEffect(plain); pz == nil || pz.Kind != game.ZoneGraveyard {
		t.Error("the untargeted card moved")
	}
}

func TestTheAnimusEndStepWithNoTargetDoesNothing(t *testing.T) {
	g, _, opp, _, _ := theAnimusTable(t)
	plain := uuid.New()
	opp.Graveyard.PushTop(game.Card{
		InstanceID: plain, Name: "Fallen Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if z := g.FindCardZoneForEffect(plain); z == nil || z.Kind != game.ZoneGraveyard {
		t.Error("a nonlegendary card was exiled")
	}
}

func activateTheAnimus(g *game.Game, me *game.Player, animus, hero, card uuid.UUID) error {
	return g.ActivateCatalogAbility(me.ID, animus, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{
			{Kind: game.TargetCard, ID: hero},
			{Kind: game.TargetCard, ID: card},
		},
	})
}

func TestTheAnimusCopiesAnExiledCardUntilYourNextTurnAndKeepsItsValues(t *testing.T) {
	g, me, opp, animus, hero := theAnimusTable(t)
	startSeat := g.Turn.ActiveSeat
	giant := theAnimusExiled(g, opp.ID, "Remembered Giant", 6, 6, 1)
	effectstest.AdvanceToMain(t, g)
	if err := activateTheAnimus(g, me, animus, hero, giant); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.BattlefieldCardFor(g, hero)
	if c == nil || c.Name != "Remembered Giant" || c.Power != 6 || c.Toughness != 6 {
		t.Fatalf("hero is %+v, want a 6/6 Remembered Giant", c)
	}

	// The exiled card leaves exile: the copy keeps the values it took
	// (CR 707.2) and does not end.
	if ok, err := g.ReturnFromAnyZoneToHandForEffect(opp.ID, uuid.Nil, giant); err != nil || !ok {
		t.Fatalf("return to hand: %v %v", ok, err)
	}
	if c := effectstest.BattlefieldCardFor(g, hero); c == nil || c.Name != "Remembered Giant" || c.Power != 6 {
		t.Fatalf("after the card left exile the hero is %+v, want still a 6/6 Remembered Giant", c)
	}

	effectstest.AdvanceToNextSeatsTurn(t, g)
	if c := effectstest.BattlefieldCardFor(g, hero); c == nil || c.Name != "Remembered Giant" {
		t.Fatalf("the copy ended at the end of the turn it was made on: %+v", c)
	}
	for g.Turn.ActiveSeat != startSeat {
		effectstest.AdvanceToNextSeatsTurn(t, g)
	}
	if c := effectstest.BattlefieldCardFor(g, hero); c == nil || c.Name != "Hero of Legend" || c.Power != 3 {
		t.Errorf("at your next turn the hero is %+v, want Hero of Legend 3/3 again", c)
	}
}

func TestTheAnimusTargetsOnlyLegendaryCreaturesYouControlAndMemoryCards(t *testing.T) {
	g, me, opp, animus, hero := theAnimusTable(t)
	giant := theAnimusExiled(g, opp.ID, "Remembered Giant", 6, 6, 1)
	forgotten := theAnimusExiled(g, opp.ID, "Forgotten Giant", 5, 5, 0)
	plain := effectstest.B12Creature(g, me.ID, "Plain Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Legend", "Legendary Creature — Elf", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := activateTheAnimus(g, me, animus, hero, forgotten); err == nil {
		t.Error("an exiled card with no memory counter was accepted")
	}
	if err := activateTheAnimus(g, me, animus, plain, giant); err == nil {
		t.Error("a nonlegendary creature was accepted")
	}
	if err := activateTheAnimus(g, me, animus, theirs, giant); err == nil {
		t.Error("an opponent's legendary creature was accepted")
	}
}

func TestTheAnimusActivatesOnlyAsASorcery(t *testing.T) {
	g, me, opp, animus, hero := theAnimusTable(t)
	giant := theAnimusExiled(g, opp.ID, "Remembered Giant", 6, 6, 1)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if err := activateTheAnimus(g, me, animus, hero, giant); err == nil {
		t.Error("activated outside a main phase")
	}
}

func TestTheAnimusCopyFizzlesWhenTheCardLeavesExileInResponse(t *testing.T) {
	g, me, opp, animus, hero := theAnimusTable(t)
	giant := theAnimusExiled(g, opp.ID, "Remembered Giant", 6, 6, 1)
	effectstest.AdvanceToMain(t, g)
	if err := activateTheAnimus(g, me, animus, hero, giant); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if ok, err := g.ReturnFromAnyZoneToHandForEffect(opp.ID, uuid.Nil, giant); err != nil || !ok {
		t.Fatalf("return to hand: %v %v", ok, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c := effectstest.BattlefieldCardFor(g, hero); c == nil || c.Name != "Hero of Legend" {
		t.Errorf("hero is %+v, want unchanged", c)
	}
}

// TestExileWithCounterOnItPutsTheCounterInExileAndItEndsWhenTheCardLeaves
// is the seam: the counter goes on once the card is in exile, a card that
// leaves exile is a new object with none (CR 122.2), and a card that no
// longer exists is nothing to exile.
func TestExileWithCounterOnItPutsTheCounterInExileAndItEndsWhenTheCardLeaves(t *testing.T) {
	g, me, _, animus, _ := theAnimusTable(t)
	card := uuid.New()
	me.Graveyard.PushTop(game.Card{
		InstanceID: card, Name: "Fallen Legend", TypeLine: "Legendary Creature — Human", Power: 4, Toughness: 4,
		Owner: me.ID, Controller: me.ID,
	})
	ctx := effects.KeyedContext(g, me.ID, animus)
	if err := (effects.ExileWithCounterOnIt{Target: card, Kind: game.CounterMemory}).Apply(ctx); err != nil {
		t.Fatal(err)
	}
	c, _ := g.LookupCardForEffect(card)
	if z := g.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneExile || c.Counters[game.CounterMemory] != 1 {
		t.Fatalf("card in %v with %v, want exile with one memory counter", z, c.Counters)
	}
	if ok, err := g.ReturnFromAnyZoneToHandForEffect(me.ID, uuid.Nil, card); err != nil || !ok {
		t.Fatalf("return to hand: %v %v", ok, err)
	}
	c, _ = g.LookupCardForEffect(card)
	if c.Counters[game.CounterMemory] != 0 {
		t.Errorf("the card kept %d memory counters out of exile", c.Counters[game.CounterMemory])
	}

	gone := uuid.New()
	if err := (effects.ExileWithCounterOnIt{Target: gone, Kind: game.CounterMemory}).Apply(ctx); err != nil {
		t.Errorf("a card that no longer exists: %v", err)
	}
}
