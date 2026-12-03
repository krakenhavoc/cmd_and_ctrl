package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f112_test.go — GAP7 batch f112 (#6479): seek cards of Tarkir:
// Dragonstorm and Wilds of Eldraine.

const (
	f112Knuckle = "e4751e45-8bb6-4f21-9659-cc8c1eb22456"
	f112Azure   = "fce450a6-1a17-4315-9b2a-d9e7abf65aa6"
	f112Hamza   = "a06a5a46-612e-4cd2-8a21-3857ace4b1f9"
	f112Oasis   = "934b3918-2105-46a7-a8d8-5c4d880d67fd"
	f112Counsel = "91617de2-4aab-4efc-94a1-053dfaac3ae5"
	f112Song    = "298c5cab-0fa8-40b4-9d6b-446207a9b4de"
	f112Cerise  = "8ae76292-daf2-4200-924f-58a92fa1ba29"
	f112Conundr = "13aa8233-fbfe-4632-86c8-8185553e304e"
)

func TestF112EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f112Knuckle: "Audacious Knuckleblade", f112Azure: "Cunning Azurescale", f112Azure + "#1": "Divining Dive",
		f112Hamza: "Hamza, Might of the Yathan", f112Oasis: "Oasis of Renewal", f112Counsel: "Ureni's Counsel",
		f112Song: "Song of Seasons", f112Cerise: "Cerise, Slayer of Fear", f112Conundr: "The Conundrum of Bowls",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f112Card(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

func f112Has(p *game.Player, ids []uuid.UUID) int {
	n := 0
	for _, id := range ids {
		if p.Hand.Contains(id) {
			n++
		}
	}
	return n
}

func TestF112KnucklebladeSeeksItselfOntoTheBattlefieldTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	k := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Audacious Knuckleblade", OracleID: f112Knuckle, TypeLine: "Creature — Ogre Warrior Wizard", Power: 4, Toughness: 4})
	ids := effectstest.GsSetLibrary(me, f112Card("Other", "Creature — Bear", "{1}"), game.Card{Name: "Audacious Knuckleblade", TypeLine: "Creature — Ogre Warrior Wizard", ManaCost: "{G}{U}{R}"})
	effectstest.B06AddMana(me, "G", "C", "C")
	effectstest.ApaActivate(t, g, me, k, 0, game.ActivateAbilityParams{})
	c := effectstest.FindBattlefieldCardForTest(g, ids[1])
	if c == nil || !c.Tapped {
		t.Fatal("the named copy did not enter tapped")
	}
	if effectstest.FindBattlefieldCardForTest(g, ids[0]) != nil {
		t.Error("another card entered")
	}
	effectstest.B06AddMana(me, "G", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, k, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("an exhaust ability was activated twice")
	}
}

func TestF112KnucklebladeHasteForTheTeam(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	k := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Audacious Knuckleblade", OracleID: f112Knuckle, TypeLine: "Creature — Ogre Warrior Wizard", Power: 4, Toughness: 4})
	b := effectstest.ApaPush(g, me.ID, me.ID, effectstest.ApaCreature("Bear", "", 2, 2))
	effectstest.B06AddMana(me, "R")
	effectstest.ApaActivate(t, g, me, k, 2, game.ActivateAbilityParams{})
	if !effectstest.EffectiveAbilitiesContain(t, g, b, "haste") {
		t.Error("creatures you control did not gain haste")
	}
}

func TestF112CunningAzurescaleSecretlyChoosesThenSeeksTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me, f112Card("Spell", "Instant", "{U}"), f112Card("Forest A", "Basic Land — Forest", ""), f112Card("Forest B", "Basic Land — Forest", ""), f112Card("Forest C", "Basic Land — Forest", ""))
	me.Hand.Cards = nil
	effectstest.B06AddMana(me, "U", "C", "C", "C", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Cunning Azurescale", "Creature — Dragon", "{5}{U}", f112Azure, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.VoteFor(t, g, me.ID, "Land")
	effectstest.PassPriorityAroundTable(t, g)
	if f112Has(me, ids[1:]) != 2 || me.Hand.Contains(ids[0]) {
		t.Errorf("hand %d: want two lands sought, not the instant", me.Hand.Size())
	}
}

func TestF112HamzaLandfallSeeksAndManifestsACreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Hamza, Might of the Yathan", OracleID: f112Hamza, TypeLine: "Legendary Creature — Elephant Warrior", Power: 5, Toughness: 6})
	ids := effectstest.GsSetLibrary(me, f112Card("Spell", "Instant", "{U}"), f112Card("Bear", "Creature — Bear", "{1}{G}"))
	effectstest.PlayLandFromHand(t, g, "Forest", "")
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.FindBattlefieldCardForTest(g, ids[1])
	if c == nil || !c.FaceDown {
		t.Errorf("the sought creature was not manifested face down: %+v", c)
	}
}

func TestF112OasisSeeksALandAndANonlandOnEnter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me, f112Card("Spell", "Instant", "{U}"), f112Card("Forest", "Basic Land — Forest", ""), f112Card("Other", "Artifact", "{2}"))
	me.Hand.Cards = nil
	effectstest.B06AddMana(me, "B", "G", "U")
	effectstest.CastFromHandForTest(t, g, me, "Oasis of Renewal", "Legendary Enchantment", "{B}{G}{U}", f112Oasis, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityUntilTriggerOrderPrompt(t, g)
	effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Size() != 2 {
		t.Errorf("hand %d: want exactly the sought land and one nonland", me.Hand.Size())
	}
}

func TestF112UrenisCounselSeeksADragonAndCostsLessPerDragon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me, f112Card("Bear", "Creature — Bear", "{1}"), f112Card("Dragon A", "Creature — Dragon", "{4}{R}"), f112Card("Dragon B", "Creature — Dragon", "{5}{R}"))
	effectstest.B06AddMana(me, "U", "C", "C", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "Ureni's Counsel", "Sorcery", "{6}{U}", f112Counsel, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if f112Has(me, ids[1:]) != 1 || me.Hand.Contains(ids[0]) {
		t.Error("the seek did not take exactly one Dragon")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("pool %d: {6}{U} less two Dragons in the library costs 5 mana", me.ManaPool.Total())
	}
}

func TestF112SongOfSeasonsPutsOneOntoTheBattlefieldAndOneIntoTheGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me, f112Card("Mountain", "Basic Land — Mountain", ""), f112Card("Forest", "Basic Land — Forest", ""), f112Card("Gate", "Land — Gate", ""), f112Card("Spell", "Instant", "{U}"))
	me.Hand.Cards = nil
	effectstest.B06AddMana(me, "R", "G", "C")
	effectstest.CastFromHandForTest(t, g, me, "Song of Seasons", "Sorcery", "{1}{R}{G}", f112Song, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, ids[0])
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, ids[1])
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.FindBattlefieldCardForTest(g, ids[0]) == nil || !effectstest.InGraveyard(me, ids[1]) || !me.Hand.Contains(ids[2]) || me.Hand.Contains(ids[3]) {
		t.Error("expected Mountain on the battlefield, Forest in the graveyard, the Gate in hand, the instant untouched")
	}
}

func TestF112CeriseSeeksTheHighestUpToTheLifeGained(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Cerise, Slayer of Fear", OracleID: f112Cerise, TypeLine: "Legendary Creature — Human Cleric Knight", Power: 5, Toughness: 5})
	ids := effectstest.GsSetLibrary(me, f112Card("One", "Artifact", "{1}"), f112Card("Three", "Artifact", "{3}"), f112Card("Five", "Artifact", "{5}"))
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 4) })
	for g.Turn.Step != game.StepPostcombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[2]) {
		t.Error("with 4 life gained the seek should take the mana value 3 card")
	}
}

func TestF112CeriseDoesNothingWithoutLifeGain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Cerise, Slayer of Fear", OracleID: f112Cerise, TypeLine: "Legendary Creature — Human Cleric Knight", Power: 5, Toughness: 5})
	effectstest.GsSetLibrary(me, f112Card("One", "Artifact", "{1}"))
	for g.Turn.Step != game.StepPostcombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Library.Cards) != 1 {
		t.Error("sought without having gained life")
	}
}

func TestF112ConundrumChaptersSeekAroundTheHandSize(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := effectstest.GsSetLibrary(me, f112Card("Zero", "Land", ""), f112Card("Two", "Artifact", "{2}"), f112Card("Nine", "Artifact", "{9}"))
	me.Hand.Cards = nil
	for i := 0; i < 3; i++ {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Hand", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	effectstest.B06AddMana(me, "U", "U", "C", "C")
	effectstest.CastFromHandForTest(t, g, me, "The Conundrum of Bowls", "Enchantment — Saga", "{2}{U}{U}", f112Conundr, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	// chapter I: hand was 3 once the Saga left it (3 filler cards), so the seek takes MV < 3
	got := f112Has(me, ids[:2])
	if got != 1 || me.Hand.Contains(ids[2]) {
		t.Errorf("chapter I sought %d of the cheap cards and the nine: want exactly one cheap card", got)
	}
}

func TestF112HamzaMakesATurnedUpCreatureEndureByItsToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Hamza, Might of the Yathan", OracleID: f112Hamza, TypeLine: "Legendary Creature — Elephant Warrior", Power: 5, Toughness: 6})
	// Basilica Stalker: a 3/3 flying disguise creature.
	id := effectstest.MkmB1CastFaceDown(t, g, "Basilica Stalker", "Creature — Vampire Rogue", "e335485a-80fc-40d4-8be6-7eabf2bab571", 3, 3)
	effectstest.MkmB1TurnFaceUp(t, g, me, id, "B", "B", "C", "C", "C")
	effectstest.PassPriorityAroundTable(t, g)
	pc := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
	if pc == nil {
		t.Fatal("no endure choice")
	}
	if err := g.ResolveOptionPick(pc.ID, me.ID, 1); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.FindBattlefieldCardForTest(g, id).Counters[game.CounterPlusOne]; n != 3 {
		t.Errorf("%d +1/+1 counters, want 3 (its toughness)", n)
	}
}
