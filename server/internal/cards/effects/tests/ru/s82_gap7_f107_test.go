package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f107_test.go — GAP7 batch f107 (#6479): Alchemy seek cards.

const (
	f107Embercoiler = "31fe9643-3471-42d0-9097-d114f08687a8"
	f107TroveMage   = "42c4f725-bc6a-40f6-aa88-1dd5cf5c70cc"
	f107Treefolk    = "f515cdc8-c39f-4c98-a970-faafad458ec2"
	f107Recollect   = "d55f4fed-5296-4d5d-a8d6-b1a434874a0e"
	f107Effie       = "b0509fea-4850-4434-95f6-733fcfdd03bd"
	f107Heirloom    = "62f01e1e-0d4b-4944-9aec-a5c90e9675e8"
	f107Cavern      = "bfdc086d-29d3-442f-823e-89947cce715e"
	f107Simulacrum  = "482e9adf-aec0-44eb-9733-ccc8ff94c7c3"
)

func TestF107CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f107Embercoiler: "Ghitu Embercoiler", f107TroveMage: "Trove Mage", f107Treefolk: "Wandering Treefolk",
		f107Recollect: "Anguished Recollection", f107Effie: "Effie, Fast Learner", f107Heirloom: "Adherent's Heirloom",
		f107Cavern: "Echoing Cavern", f107Simulacrum: "Spirited Simulacrum",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f107Card(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

func f107Land() game.Card { return f107Card("Forest", "Basic Land — Forest", "") }

func f107HandCard(me *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: me.ID, Controller: me.ID})
	return id
}

func f107Enter(t *testing.T, g *game.Game, name, typeLine, oracle string) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, name, typeLine, oracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func TestF107TroveMageSeeksAnArtifactFromTheTopTenOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lib := []game.Card{}
	for i := 0; i < 10; i++ {
		lib = append(lib, f107Land())
	}
	lib[6] = f107Card("Top Rock", "Artifact", "{2}")
	lib = append(lib, f107Card("Deep Rock", "Artifact", "{2}"))
	ids := effectstest.GsSetLibrary(me, lib...)
	f107Enter(t, g, "Trove Mage", "Creature — Human Wizard", f107TroveMage)
	if !me.Hand.Contains(ids[6]) || me.Hand.Contains(ids[10]) {
		t.Error("the artifact among the top ten was not the one sought")
	}
	if len(me.Library.Cards) != 10 {
		t.Errorf("library %d, want 10", len(me.Library.Cards))
	}
}

func TestF107TroveMageIgnoresAnArtifactBelowTheTopTen(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lib := []game.Card{}
	for i := 0; i < 10; i++ {
		lib = append(lib, f107Land())
	}
	lib = append(lib, f107Card("Deep Rock", "Artifact", "{2}"))
	ids := effectstest.GsSetLibrary(me, lib...)
	f107Enter(t, g, "Trove Mage", "Creature — Human Wizard", f107TroveMage)
	if me.Hand.Contains(ids[10]) {
		t.Error("an artifact below the top ten was sought")
	}
}

func TestF107AnguishedRecollectionSeeksTwoCardsSharingNoTypeWithTheDiscard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Hand.Cards = nil
	disc := f107HandCard(me, "Giant", "Creature — Giant", "{4}")
	ids := effectstest.GsSetLibrary(me, f107Card("Bear", "Creature — Bear", "{1}{G}"), f107Card("Opt", "Instant", "{U}"),
		f107Card("Rock", "Artifact", "{1}"), f107Card("Artifact Creature", "Artifact Creature — Golem", "{3}"))
	effectstest.CastCatalogSpell(t, g, "Anguished Recollection", "Sorcery", f107Recollect, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, disc)
	if !me.Hand.Contains(ids[1]) || !me.Hand.Contains(ids[2]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[3]) {
		t.Error("the two cards sharing no card type with the creature were not sought")
	}
}

func TestF107AnguishedRecollectionWithAnEmptyHandSeeksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Hand.Cards = nil
	effectstest.GsSetLibrary(me, f107Card("Opt", "Instant", "{U}"), f107Card("Rock", "Artifact", "{1}"))
	effectstest.CastCatalogSpell(t, g, "Anguished Recollection", "Sorcery", f107Recollect, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != 0 {
		t.Errorf("hand %d, want 0: nothing was discarded", me.Hand.Size())
	}
}

func TestF107HeirloomSeeksTheMostPrevalentCreatureTypeAndMakesCreatureMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f107Card("Goblin A", "Creature — Goblin", "{R}"), f107Card("Goblin B", "Creature — Goblin", "{R}"),
		f107Card("Elf", "Creature — Elf", "{G}"))
	h := f107Enter(t, g, "Adherent's Heirloom", "Artifact", f107Heirloom)
	if me.Hand.Contains(ids[2]) || (!me.Hand.Contains(ids[0]) && !me.Hand.Contains(ids[1])) {
		t.Error("a Goblin was not the card sought")
	}
	if err := g.ActivateManaAbility(me.ID, h, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("the Heirloom's mana ability: %v", err)
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceMana && c.Chooser == me.ID {
			if err := g.ResolveManaChoice(c.ID, me.ID, "G"); err != nil {
				t.Fatalf("ResolveManaChoice: %v", err)
			}
		}
	}
	if me.ManaPool.Total() != 1 || len(me.ManaPool.Units()[0].Restrictions) == 0 {
		t.Errorf("the mana must carry the creature-spell restriction: %+v", me.ManaPool)
	}
}

func TestF107SimulacrumPutsASoughtLandTappedAndSeeksWhenItLeaves(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f107Card("Opt", "Instant", "{U}"), f107Land(), f107Card("Shock", "Instant", "{R}"))
	sim := f107Enter(t, g, "Spirited Simulacrum", "Artifact Creature — Robot", f107Simulacrum)
	land := effectstest.FindBattlefieldCardForTest(g, ids[1])
	if land == nil || !land.Tapped {
		t.Fatalf("the land was not put onto the battlefield tapped: %+v", land)
	}
	before := me.Hand.Size()
	effectstest.KillCreature(t, g, me.ID, sim)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() != before+1 {
		t.Errorf("hand %d, want one nonland card sought when it left (was %d)", me.Hand.Size(), before)
	}
}

func TestF107TreefolkSeeksACreatureForTheDomainDiscount(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	tf := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Wandering Treefolk", OracleID: f107Treefolk, TypeLine: "Creature — Treefolk", Power: 2, Toughness: 3})
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	ids := effectstest.GsSetLibrary(me, f107Card("Opt", "Instant", "{U}"), f107Card("Bear", "Creature — Bear", "{1}{G}"))
	effectstest.ApaMana(me, "G", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, tf, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("five mana paid an ability that costs {5}{G} with two basic land types: that is six")
	}
	effectstest.ApaMana(me, "C")
	effectstest.ApaActivate(t, g, me, tf, 0, game.ActivateAbilityParams{})
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the creature card was not sought")
	}
}

func TestF107EffieCountersEveryTappedCreatureThenSeeksASurvivor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effie := effectstest.B12Push(g, me.ID, "Effie, Fast Learner", "Legendary Creature — Human Survivor", f107Effie, 3, 3)
	other := effectstest.B12Push(g, me.ID, "Other", "Creature — Bear", "", 2, 2)
	untapped := effectstest.B12Push(g, me.ID, "Untapped", "Creature — Bear", "", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, effie).Tapped = true
		effectstest.FindBattlefieldCardForTest(g, other).Tapped = true
	})
	ids := effectstest.GsSetLibrary(me, f107Card("Big Survivor", "Creature — Human Survivor", "{4}{W}"),
		f107Card("Small Survivor", "Creature — Human Survivor", "{1}{W}"), f107Card("Not a Survivor", "Creature — Bear", "{1}"))
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FindBattlefieldCardForTest(g, effie).Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("Effie has %d +1/+1 counters, want 1", n)
	}
	if n := effectstest.FindBattlefieldCardForTest(g, other).Counters[game.CounterPlusOne]; n != 1 {
		t.Errorf("the other tapped creature has %d counters, want 1", n)
	}
	if n := effectstest.FindBattlefieldCardForTest(g, untapped).Counters[game.CounterPlusOne]; n != 0 {
		t.Errorf("the untapped creature has %d counters, want 0", n)
	}
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[2]) {
		t.Error("the Survivor with mana value 2 or less was not the card sought")
	}
}

func TestF107EffieUntappedDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effie := effectstest.B12Push(g, me.ID, "Effie, Fast Learner", "Legendary Creature — Human Survivor", f107Effie, 3, 3)
	ids := effectstest.GsSetLibrary(me, f107Card("Small Survivor", "Creature — Human Survivor", "{1}"))
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[0]) || effectstest.FindBattlefieldCardForTest(g, effie).Counters[game.CounterPlusOne] != 0 {
		t.Error("an untapped Effie triggered")
	}
}

func f107Cavern0(t *testing.T, g *game.Game, me *game.Player, tribe string) uuid.UUID {
	t.Helper()
	return effectstest.PushNamedTribePermanent(t, g, me.ID, "Echoing Cavern", "Land — Cave", f107Cavern, tribe)
}

func TestF107EchoingCavernExhaustSeeksACardOfTheChosenTypeOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	cave := f107Cavern0(t, g, me, "Elf")
	ids := effectstest.GsSetLibrary(me, f107Card("Goblin", "Creature — Goblin", "{R}"), f107Card("Elf", "Creature — Elf Druid", "{G}"),
		f107Card("Changer", "Creature — Shapeshifter", "{2}"))
	effectstest.ApaMana(me, "C", "C", "C", "C")
	effectstest.ApaActivate(t, g, me, cave, 0, game.ActivateAbilityParams{})
	if me.Hand.Contains(ids[0]) {
		t.Error("a Goblin was sought for the chosen type Elf")
	}
	if !me.Hand.Contains(ids[1]) && !me.Hand.Contains(ids[2]) {
		t.Error("no Elf was sought")
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, cave).Tapped = false })
	effectstest.ApaMana(me, "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, cave, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the exhaust ability was activated twice")
	}
}

func TestF107EchoingCavernManaCarriesTheChosenTypeRestriction(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	cave := f107Cavern0(t, g, me, "Elf")
	if err := g.ActivateManaAbility(me.ID, cave, 1, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("the restricted half: %v", err)
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceMana && c.Chooser == me.ID {
			if err := g.ResolveManaChoice(c.ID, me.ID, "G"); err != nil {
				t.Fatalf("ResolveManaChoice: %v", err)
			}
		}
	}
	if me.ManaPool.Total() != 1 || len(me.ManaPool.Units()[0].Restrictions) == 0 {
		t.Errorf("the picked mana must carry a restriction: %+v", me.ManaPool)
	}
}

func TestF107EmbercoilerDiscardsSeeksGreaterAndMayPlayIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Hand.Cards = nil
	disc := f107HandCard(me, "Two", "Sorcery", "{1}{R}")
	effectstest.B12Push(g, me.ID, "Ghitu Embercoiler", "Creature — Human Wizard", f107Embercoiler, 2, 2)
	all := effectstest.GsSetLibrary(me, f107Land(), f107Card("One", "Instant", "{R}"), f107Card("Five", "Sorcery", "{4}{R}"))
	ids := all[1:]
	for i := 0; i < 600 && effectstest.DiscardChoiceFor(g, me.ID) == nil; i++ {
		if _, err := g.AdvanceStep(); err != nil && effectstest.DiscardChoiceFor(g, me.ID) == nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	effectstest.AnswerDiscard(t, g, me.ID, disc)
	if !effectstest.InExile(g, ids[1]) {
		t.Fatal("the card with greater mana value was not exiled")
	}
	if me.Hand.Contains(ids[1]) {
		t.Error("the sought card went to the hand, not exile")
	}
	if !effectstest.LibraryContains(me, ids[0]) {
		t.Error("the smaller card left the library")
	}
}
