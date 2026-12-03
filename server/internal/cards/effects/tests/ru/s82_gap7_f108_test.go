package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f108_test.go — GAP7 batch f108 (#6479): Alchemy seek cards.

const (
	f108Stoic      = "b842f058-ff01-45a0-ae23-51bbb2ed2d93"
	f108Worldweave = "c8e634a3-b250-480e-9136-f630444a63ce"
	f108Killian    = "42ad6fc9-09ff-4bf6-87d2-e3dc83eb4425"
	f108Dusks      = "2bdb2495-cc67-4750-a300-7881b0346514"
	f108Heralds    = "d533b356-ffa6-44b5-a501-a06954b9345b"
	f108Pirates    = "14d06354-4827-41b4-a9b7-e1cd89dfaf40"
	f108Geistblast = "385d93ac-2bac-46b4-8a5d-84c186de57a6"
	f108Alpha      = "17408ccd-d13c-46f7-adee-1d49832a9c50"
)

func TestF108CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f108Stoic: "Stoic Star-Captain", f108Worldweave: "Worldweave", f108Killian: "Killian, Spotlight Chaser",
		f108Dusks: "Dusk's Landing", f108Heralds: "Herald's Reveille", f108Pirates: "Pirate's Landing",
		f108Geistblast: "Frenzied Geistblaster", f108Alpha: "Geistpack Alpha",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func f108Card(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

func f108Land() game.Card { return f108Card("Forest", "Basic Land — Forest", "") }

func TestF108WorldweavePutsASoughtLandOntoTheBattlefieldTappedOnACreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Worldweave", OracleID: f108Worldweave, TypeLine: "Enchantment"})
	ids := effectstest.GsSetLibrary(me, f108Card("Opt", "Instant", "{U}"), f108Land())
	effectstest.CastCatalogSpell(t, g, "Bear", "Creature — Bear", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	land := effectstest.FindBattlefieldCardForTest(g, ids[1])
	if land == nil || !land.Tapped {
		t.Fatalf("the land was not put onto the battlefield tapped: %+v", land)
	}
}

func TestF108WorldweaveIgnoresANoncreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Worldweave", OracleID: f108Worldweave, TypeLine: "Enchantment"})
	ids := effectstest.GsSetLibrary(me, f108Land())
	effectstest.CastCatalogSpell(t, g, "Zap", "Instant", "", nil)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(ids[0]) {
		t.Error("a noncreature spell triggered Worldweave")
	}
}

func TestF108KillianSeeksTheDamageDealtAndDiscardsItAtTheEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	killian := effectstest.B12Push(g, me.ID, "Killian, Spotlight Chaser", "Legendary Creature — Human Bard", f108Killian, 2, 2)
	ids := effectstest.GsSetLibrary(me, f108Card("Three", "Creature — Giant", "{2}{R}"), f108Card("Two", "Instant", "{1}{R}"), f108Card("Two B", "Sorcery", "{1}{B}"))
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(killian, opp.ID, 2); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[0]) || (!me.Hand.Contains(ids[1]) && !me.Hand.Contains(ids[2])) {
		t.Fatal("a card with mana value 2 was not sought")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[2]) {
		t.Error("the sought card was not discarded at the next end step")
	}
}

func TestF108DusksLandingDrawsWithoutTheLifeConditions(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f108Card("Vampire A", "Creature — Vampire", "{B}"), f108Card("Vampire B", "Creature — Vampire", "{B}"), f108Land())
	effectstest.CastCatalogSpell(t, g, "Dusk's Landing", "Sorcery", f108Dusks, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Error("only the top card should have been drawn")
	}
}

func TestF108PiratesLandingDrawsWithoutTreasureMana(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f108Card("Pirate", "Creature — Human Pirate", "{1}{R}"), f108Land())
	effectstest.CastCatalogSpell(t, g, "Pirate's Landing", "Sorcery", f108Pirates, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) {
		t.Error("the top card was not drawn")
	}
}

func TestF108HeraldsReveilleDrawsWithoutAnExplore(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f108Card("Merfolk", "Creature — Merfolk", "{U}"), f108Land())
	effectstest.CastCatalogSpell(t, g, "Herald's Reveille", "Sorcery", f108Heralds, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Error("the top card was not the one drawn")
	}
}

func TestF108GeistpackAlphaSeeksAPermanentOfManaValueEqualToItsLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	alpha := effectstest.B12Push(g, me.ID, "Geistpack Alpha", "Creature — Wolf", f108Alpha, 5, 4)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	ids := effectstest.GsSetLibrary(me, f108Card("One", "Creature — Bear", "{G}"), f108Card("Two Spell", "Instant", "{1}{G}"),
		f108Card("Two Rock", "Artifact", "{2}"), f108Card("Three", "Creature — Giant", "{2}{G}"))
	effectstest.KillCreature(t, g, me.ID, alpha)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[2]) || me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[3]) {
		t.Error("the permanent card with mana value 2 was not the card sought")
	}
}

func TestF108GeistblasterDoesNothingWithFewerThanTwentyInstantsAndSorceries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Hand.Cards = nil
	ids := effectstest.GsSetLibrary(me, f108Card("Opt", "Instant", "{U}"))
	effectstest.CastCatalogSpell(t, g, "Frenzied Geistblaster", "Creature — Human Wizard", f108Geistblast, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[0]) {
		t.Error("the Geistblaster sought with fewer than twenty instants and sorceries")
	}
}

func TestF108GeistblasterWithTwentyMaySeekAfterDiscarding(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Hand.Cards = nil
	disc := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: disc, Name: "Discard Me", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	lib := []game.Card{f108Card("Sought", "Sorcery", "{R}")}
	for i := 0; i < 19; i++ {
		lib = append(lib, f108Card("Filler Instant", "Instant", "{U}"))
	}
	ids := effectstest.GsSetLibrary(me, lib...)
	effectstest.CastCatalogSpell(t, g, "Frenzied Geistblaster", "Creature — Human Wizard", f108Geistblast, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, disc)
	got := 0
	for _, id := range ids {
		if me.Hand.Contains(id) {
			got++
		}
	}
	if got != 1 {
		t.Errorf("%d instant or sorcery cards were sought, want 1", got)
	}
}

func TestF108StoicStarCaptainGivesEveryCreatureTwoMoreCrewPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Stoic Star-Captain", "Creature — Human Pilot", f108Stoic, 2, 3)
	bear := effectstest.B12Push(g, me.ID, "Bear", "Creature — Bear", "", 1, 1)
	var got int
	g.ReadSnapshot(func() {
		c := effectstest.FindBattlefieldCardForTest(g, bear)
		got = c.CountedPower(game.CostPowerCrew)
	})
	if got != 3 {
		t.Errorf("a 1-power creature counts %d toward crew, want 3", got)
	}
}

func TestF108StoicStarCaptainExhaustSeeksASpacecraftOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	cap := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Stoic Star-Captain", OracleID: f108Stoic, TypeLine: "Creature — Human Pilot", Power: 2, Toughness: 3})
	ids := effectstest.GsSetLibrary(me, f108Card("Opt", "Instant", "{U}"), f108Card("Ship", "Artifact — Spacecraft", "{3}"))
	effectstest.ApaMana(me, "W", "C")
	effectstest.ApaActivate(t, g, me, cap, 0, game.ActivateAbilityParams{})
	if !me.Hand.Contains(ids[1]) || me.Hand.Contains(ids[0]) {
		t.Error("the Spacecraft card was not sought")
	}
	effectstest.ApaMana(me, "W", "C")
	if err := g.ActivateCatalogAbility(me.ID, cap, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the exhaust ability was activated twice")
	}
}

func TestF108DusksLandingSeeksTwoVampiresAfterLifeWasLostAndGained(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ids := effectstest.GsSetLibrary(me, f108Land(), f108Card("Vampire A", "Creature — Vampire", "{B}"),
		f108Card("Vampire B", "Creature — Vampire", "{1}{B}"), f108Card("Vampire C", "Creature — Vampire", "{2}{B}"))
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(me.ID, opp.ID, -1); err != nil {
			t.Fatalf("opponent life loss: %v", err)
		}
		if err := g.ChangePlayerLifeForEffect(me.ID, me.ID, 2); err != nil {
			t.Fatalf("life gain: %v", err)
		}
	})
	before := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, "Dusk's Landing", "Sorcery", f108Dusks, nil)
	effectstest.PassPriorityAroundTable(t, g)
	vamps := 0
	for _, id := range ids[1:] {
		if me.Hand.Contains(id) {
			vamps++
		}
	}
	if vamps != 2 || me.Hand.Contains(ids[0]) || me.Hand.Size() != before+2 {
		t.Errorf("%d Vampires in hand, hand %d (was %d): want two sought and no card drawn", vamps, me.Hand.Size(), before)
	}
}

func TestF108DusksLandingWithOnlyLifeGainedStillDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := effectstest.GsSetLibrary(me, f108Land(), f108Card("Vampire A", "Creature — Vampire", "{B}"))
	g.WithWriteLock(func() {
		if err := g.ChangePlayerLifeForEffect(me.ID, me.ID, 2); err != nil {
			t.Fatalf("life gain: %v", err)
		}
	})
	effectstest.CastCatalogSpell(t, g, "Dusk's Landing", "Sorcery", f108Dusks, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) || me.Hand.Contains(ids[1]) {
		t.Error("the top card was not drawn")
	}
}
