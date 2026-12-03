package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f105_test.go — GAP7 batch f105 (#6479): the Alchemy seek cards
// Yuan-Ti Scaleshield … Traverse Valley. Each plays the real catalog entry
// through the real cast and trigger paths.

const (
	f105Scaleshield = "95b337ae-e15c-457d-bcc2-0c738cb94b1e"
	f105Bounty      = "b13c23f2-ef59-4ea8-b3e9-e462868e46d6"
	f105Faceless    = "21bafaa9-2b0d-489d-927a-595b7a4ae6fd"
	f105Manor       = "05b4e715-49d6-4cc0-9ae5-70c41b7ab58c"
	f105Lookout     = "5ff34179-8697-4075-9f6f-4f97ff7781d0"
	f105Buxton      = "f99b4c01-04f9-4ac1-b77e-e88f209b4e7e"
	f105Banisher    = "7728e8b6-c226-49dd-b065-512d81e63a2b"
	f105Pool        = "2069145f-d8af-4386-a874-52a2efb8c7a9"
)

func TestF105CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f105Scaleshield: "Yuan-Ti Scaleshield", f105Bounty: "Bounty of the Deep", f105Faceless: "Faceless Agent",
		f105Manor: "Manor Guardian", f105Lookout: "Skyshroud Lookout", f105Buxton: "Buxton, Decorated Host",
		f105Banisher: "Darkstar Banisher", f105Pool: "Pool Resources",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f105Card(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

func f105Land(name string) game.Card { return f105Card(name, "Basic Land — Forest", "") }

// f105Enter casts the creature and lets its spell and its trigger resolve.
func f105Enter(t *testing.T, g *game.Game, name, typeLine, oracle string) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func TestF105SkyshroudLookoutSeeksTheOnlyElf(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f105Land("Forest"), f105Card("Bear", "Creature — Bear", "{1}{G}"),
		f105Card("Llanowar Elves", "Creature — Elf Druid", "{G}"), f105Land("Forest 2"))
	before := me.Hand.Size()
	f105Enter(t, g, "Skyshroud Lookout", "Creature — Elf Archer", f105Lookout)
	if !me.Hand.Contains(ids[2]) || me.Hand.Size() != before+1 {
		t.Fatalf("the Elf was not sought into the hand (hand %d, was %d)", me.Hand.Size(), before)
	}
	if len(me.Library.Cards) != 3 {
		t.Errorf("library %d, want 3", len(me.Library.Cards))
	}
}

func TestF105SkyshroudLookoutWithNoElfSeeksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GsSetLibrary(me, f105Land("Forest"), f105Card("Bear", "Creature — Bear", "{1}{G}"))
	before := me.Hand.Size()
	f105Enter(t, g, "Skyshroud Lookout", "Creature — Elf Archer", f105Lookout)
	if me.Hand.Size() != before || len(me.Library.Cards) != 2 {
		t.Errorf("hand %d (was %d), library %d: a seek with no match moves nothing", me.Hand.Size(), before, len(me.Library.Cards))
	}
}

func TestF105FacelessAgentSeeksTheMostPrevalentCreatureType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me,
		f105Card("Goblin A", "Creature — Goblin", "{R}"), f105Card("Goblin B", "Creature — Goblin Warrior", "{R}"),
		f105Card("Elf A", "Creature — Elf", "{G}"), f105Land("Forest"))
	f105Enter(t, g, "Faceless Agent", "Artifact Creature — Shapeshifter", f105Faceless)
	if !me.Hand.Contains(ids[0]) && !me.Hand.Contains(ids[1]) {
		t.Fatal("no Goblin was sought")
	}
	if me.Hand.Contains(ids[2]) {
		t.Error("the Elf was sought though Goblin is the most prevalent type")
	}
}

func TestF105FacelessAgentTiedTypesSeekOneOfThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me,
		f105Card("Goblin A", "Creature — Goblin", "{R}"), f105Card("Elf A", "Creature — Elf", "{G}"),
		f105Card("Bear", "Creature — Bear", "{G}"), f105Land("Forest"))
	before := me.Hand.Size()
	f105Enter(t, g, "Faceless Agent", "Artifact Creature — Shapeshifter", f105Faceless)
	if me.Hand.Size() != before+1 {
		t.Fatalf("hand %d, want one card sought (was %d)", me.Hand.Size(), before)
	}
	if me.Hand.Contains(ids[3]) {
		t.Error("a land was sought")
	}
}

func TestF105FacelessAgentWithNoCreatureTypeSeeksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GsSetLibrary(me, f105Land("Forest"), f105Card("Opt", "Instant", "{U}"))
	before := me.Hand.Size()
	f105Enter(t, g, "Faceless Agent", "Artifact Creature — Shapeshifter", f105Faceless)
	if me.Hand.Size() != before {
		t.Errorf("hand %d, want %d", me.Hand.Size(), before)
	}
}

func TestF105ManorGuardianDyingMakesEachPlayerSeekASmallNonlandCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine := effectstest.GsSetLibrary(me, f105Card("Big", "Creature — Giant", "{4}{R}"), f105Card("Small", "Instant", "{U}"), f105Land("Forest"))
	theirs := effectstest.GsSetLibrary(opp, f105Land("Island"), f105Card("Two", "Sorcery", "{1}{B}"), f105Card("Three", "Sorcery", "{2}{B}"))
	guard := effectstest.B12Push(g, me.ID, "Manor Guardian", "Creature — Demon", f105Manor, 4, 3)
	effectstest.KillCreature(t, g, me.ID, guard)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(mine[1]) || me.Hand.Contains(mine[0]) {
		t.Error("the controller did not seek the mana value 1 card only")
	}
	if !opp.Hand.Contains(theirs[1]) || opp.Hand.Contains(theirs[2]) {
		t.Error("the opponent did not seek the mana value 2 card only")
	}
}

func TestF105BountyWithNoLandInHandSeeksALandAndANonland(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	ids := effectstest.GsSetLibrary(me, f105Land("Forest"), f105Card("Opt", "Instant", "{U}"), f105Card("Shock", "Instant", "{R}"))
	effectstest.CastCatalogSpell(t, g, "Bounty of the Deep", "Sorcery", f105Bounty, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) {
		t.Error("no land was sought")
	}
	if me.Hand.Size() != 2 {
		t.Errorf("hand %d, want the land and one nonland card", me.Hand.Size())
	}
}

func TestF105BountyWithALandInHandSeeksTwoNonlandCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: me.ID, Controller: me.ID})
	ids := effectstest.GsSetLibrary(me, f105Land("Forest"), f105Card("Opt", "Instant", "{U}"), f105Card("Shock", "Instant", "{R}"))
	effectstest.CastCatalogSpell(t, g, "Bounty of the Deep", "Sorcery", f105Bounty, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[0]) || !me.Hand.Contains(ids[1]) || !me.Hand.Contains(ids[2]) {
		t.Error("the two nonland cards were not sought")
	}
}

func TestF105PoolResourcesDrawsTwoWithoutTheGift(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f105Land("Forest"), f105Land("Forest 2"), f105Card("Opt", "Instant", "{U}"))
	effectstest.CastCatalogSpell(t, g, "Pool Resources", "Instant", f105Pool, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) || !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[2]) {
		t.Error("the top two cards were not drawn")
	}
}

func TestF105PoolResourcesWithTheGiftSeeksTwoNonlandCardsInsteadOfDrawing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := effectstest.GsSetLibrary(me, f105Land("Forest"), f105Land("Forest 2"), f105Card("Opt", "Instant", "{U}"), f105Card("Shock", "Instant", "{R}"))
	before := me.Hand.Size()
	effectstest.MustCastWithGift(t, g, "Pool Resources", "Instant", f105Pool, nil, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Error("a land was drawn though the gift replaces the draw")
	}
	if !me.Hand.Contains(ids[2]) || !me.Hand.Contains(ids[3]) || me.Hand.Size() != before+2 {
		t.Errorf("the two nonland cards were not sought (hand %d, was %d)", me.Hand.Size(), before)
	}
	fish := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == opp.ID && c.Name == "Fish" && c.Tapped {
			fish++
		}
	}
	if fish != 1 {
		t.Errorf("the opponent has %d tapped Fish, want 1", fish)
	}
}

func TestF105YuanTiScaleshieldSeeksACreatureWhenAnOpponentCastACheapSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f105Land("Forest"), f105Card("Bear", "Creature — Bear", "{1}{G}"))
	g.WithWriteLock(func() {
		g.TurnTally.SpellManaValues = append(g.TurnTally.SpellManaValues, game.CastManaValueRecord{Player: g.Seats[1].ID, Spell: uuid.New(), ManaValue: 3})
	})
	effectstest.B12Push(g, me.ID, "Ally", "Creature — Bear", "", 2, 2)
	effectstest.CastCatalogSpell(t, g, "Yuan-Ti Scaleshield", "Instant", f105Scaleshield, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) {
		t.Error("the creature was not sought")
	}
}

func TestF105YuanTiScaleshieldDoesNotSeekWhenTheOpponentsSpellCostMore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GsSetLibrary(me, f105Land("Forest"), f105Card("Bear", "Creature — Bear", "{1}{G}"))
	g.WithWriteLock(func() {
		g.TurnTally.SpellManaValues = append(g.TurnTally.SpellManaValues,
			game.CastManaValueRecord{Player: g.Seats[1].ID, Spell: uuid.New(), ManaValue: 4},
			game.CastManaValueRecord{Player: me.ID, Spell: uuid.New(), ManaValue: 1})
	})
	before := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Yuan-Ti Scaleshield", "Instant", f105Scaleshield, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before {
		t.Errorf("hand %d, want %d: only an opponent's cheap spell counts", me.Hand.Size(), before)
	}
}

func TestF105BuxtonSeeksAPermanentCardPutOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	buxton := effectstest.B12Push(g, me.ID, "Buxton, Decorated Host", "Legendary Creature — Rabbit Noble", f105Buxton, 4, 4)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, buxton).Tapped = true })
	ids := effectstest.GsSetLibrary(me, f105Card("Too Big", "Creature — Giant", "{4}{R}"), f105Card("Instant", "Instant", "{U}"),
		f105Land("Forest"), f105Card("Cheap Bear", "Creature — Bear", "{G}"))
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(ids[3]) {
		t.Fatal("the mana value 1 permanent card was not put onto the battlefield")
	}
	if g.Battlefield.Contains(ids[0]) || g.Battlefield.Contains(ids[2]) || me.Hand.Contains(ids[3]) {
		t.Error("a card that does not match, or the sought card in hand, went wrong")
	}
}

func TestF105BuxtonDoesNotTriggerWithoutATappedCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Buxton, Decorated Host", "Legendary Creature — Rabbit Noble", f105Buxton, 4, 4)
	ids := effectstest.GsSetLibrary(me, f105Card("Cheap Bear", "Creature — Bear", "{G}"))
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ids[0]) {
		t.Error("Buxton sought with no tapped creature")
	}
}

func TestF105DarkstarBanisherExilesThenItsLeavingGivesTheOwnerASeek(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Push(g, opp.ID, "Their Bear", "Creature — Bear", "", 2, 2)
	ids := effectstest.GsSetLibrary(opp, f105Land("Island"), f105Card("Other Creature", "Creature — Cat", "{2}"), f105Card("Instant", "Instant", "{U}"))
	banisher := effectstest.CastCatalogSpell(t, g, "Darkstar Banisher", "Creature — Bat Cleric", f105Banisher, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, victim) {
		t.Fatal("the target was not exiled")
	}
	effectstest.KillCreature(t, g, me.ID, banisher)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(ids[1]) || opp.Hand.Contains(ids[0]) || opp.Hand.Contains(ids[2]) {
		t.Error("the exiled card's owner did not seek the creature card")
	}
}
