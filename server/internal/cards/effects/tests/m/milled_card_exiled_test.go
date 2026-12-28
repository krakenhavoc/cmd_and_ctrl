package testsm

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 701.17c: "An effect that refers to a milled card can find that card in the
// zone it moved to from the library, as long as that zone is a public zone." So
// a card Rest in Peace or Leyline of the Void exiled instead was still milled.

func milledExiledOracle(t *testing.T, name string) string {
	t.Helper()
	for s := range effects.Each() {
		if s.Name == name {
			return s.OracleID
		}
	}
	t.Fatalf("no card %q", name)
	return ""
}

func milledExiledRestInPeace(g *game.Game) {
	effectstest.PushTokenReplacementCard(g, effectstest.RestInPeaceOracle, "Rest in Peace", "Enchantment", g.Seats[2].ID)
}

func requireExiled(t *testing.T, g *game.Game, ids ...uuid.UUID) {
	t.Helper()
	for _, id := range ids {
		if z := effectstest.E2Zone(g, id); z != game.ZoneExile {
			t.Fatalf("setup: a milled card is in %q, want exile", z)
		}
	}
}

// Counting the milled cards, through the shared MillToZone door.
func TestDuneChanterCountsMilledLandsThatWereExiled(t *testing.T) {
	for _, tc := range []struct {
		name   string
		exiled bool
		second string
		want   int
	}{
		{"two lands exiled", true, "Basic Land — Island", 2},
		{"a land and an instant exiled", true, "Instant", 1},
		{"two lands in the graveyard", false, "Basic Land — Island", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			if tc.exiled {
				milledExiledRestInPeace(g)
			}
			chanter := effectstest.PushCatalogPermanent(g, me.ID, "Dune Chanter", "Creature — Plant Druid", milledExiledOracle(t, "Dune Chanter"), false)
			ids := effectstest.ZnrStackLibrary(me,
				game.Card{Name: "Milled Forest", TypeLine: "Basic Land — Forest"},
				game.Card{Name: "Milled Second", TypeLine: tc.second})
			life := me.Life
			effectstest.B16Activate(t, g, me.ID, chanter, 0, game.ActivateAbilityParams{})
			if tc.exiled {
				requireExiled(t, g, ids...)
			}
			if got := me.Life - life; got != tc.want {
				t.Errorf("gained %d life, want %d", got, tc.want)
			}
		})
	}
}

// The cards that call the game door themselves.
func TestRenegadeReaperSeesAMilledAngelThatWasExiled(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	milledExiledRestInPeace(g)
	angel := effectstest.SeedLibraryTop(me, "Milled Angel", "Creature — Angel", "{W}")
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Renegade Reaper", "Creature — Angel Berserker", milledExiledOracle(t, "Renegade Reaper"), nil)
	effectstest.PassPriorityAroundTable(t, g)
	requireExiled(t, g, angel)
	if me.Life != life+4 {
		t.Errorf("life %d, want %d: the exiled Angel card was milled", me.Life, life+4)
	}
}

// Exile to hand. A creature card exiled the same way is still not offered.
func TestLeylineDowserTakesAnExiledMilledInstant(t *testing.T) {
	for _, instant := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.AdvanceToMain(t, g)
		milledExiledRestInPeace(g)
		dowser := effectstest.PushCatalogPermanent(g, me.ID, "Leyline Dowser", "Artifact", milledExiledOracle(t, "Leyline Dowser"), false)
		typeLine := "Creature — Bear"
		if instant {
			typeLine = "Instant"
		}
		top := effectstest.SeedLibraryTop(me, "Milled Card", typeLine, "{R}")
		effectstest.FillPool(me, 1)
		effectstest.B16Activate(t, g, me.ID, dowser, 0, game.ActivateAbilityParams{})
		requireExiled(t, g, top)
		pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
		if !instant {
			if pick != nil {
				t.Error("a creature card was offered")
			}
			continue
		}
		if pick == nil || len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != top {
			t.Fatalf("offer %+v, want the exiled instant", pick)
		}
		effectstest.AnswerChooseCards(t, g, me.ID, top)
		if !me.Hand.Contains(top) || g.Exile.Contains(top) {
			t.Error("the exiled instant did not go to hand")
		}
	}
}

// Exile to the top of the library.
func TestLluwenPutsAnExiledMilledCreatureOnTop(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	milledExiledRestInPeace(g)
	elf := effectstest.SeedLibraryTop(me, "Milled Elf", "Creature — Elf", "{G}")
	effectstest.Ecl6Cast(t, g, me, "Lluwen, Imperfect Naturalist", "Legendary Creature — Elf Druid",
		milledExiledOracle(t, "Lluwen, Imperfect Naturalist"), 1, 3, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	requireExiled(t, g, elf)
	effectstest.AnswerChooseCards(t, g, me.ID, elf)
	if top, err := me.Library.Top(); err != nil || top.Name != "Milled Elf" {
		t.Errorf("the top of the library is %q (%v), want the milled Elf", top.Name, err)
	}
	if g.Exile.Contains(elf) {
		t.Error("the Elf is still in exile")
	}
}

// Exile to the battlefield, together. The cards that entered are new objects
// (CR 400.7), and the rest of the spell is about those.
func TestRandomEncounterPutsExiledMilledCreaturesOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	milledExiledRestInPeace(g)
	me.Library.Cards = nil // four cards, so the shuffle cannot matter
	ids := effectstest.ZnrStackLibrary(me,
		game.Card{Name: "Bear One", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Bear Two", TypeLine: "Creature — Bear", Power: 2, Toughness: 2},
		game.Card{Name: "Milled Land", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Milled Spell", TypeLine: "Sorcery"})
	effectstest.CastCatalogSpell(t, g, "Random Encounter", "Sorcery", milledExiledOracle(t, "Random Encounter"), nil)
	effectstest.PassPriorityAroundTable(t, g)
	requireExiled(t, g, ids[2], ids[3])
	bears := []string{"Bear One", "Bear Two"}
	for _, name := range bears {
		on := effectstest.BattlefieldIDsNamed(g, name)
		if len(on) != 1 {
			t.Fatalf("%d of %s on the battlefield, want 1", len(on), name)
		}
		if !effectstest.FinB3Has(effectstest.S58p6View(t, g, on[0]), "haste") {
			t.Errorf("%s lacks haste", name)
		}
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	for _, name := range bears {
		if !effectstest.HandHasNamed(me, name) {
			t.Errorf("%s was not returned to hand at the end step", name)
		}
	}
}

// Permission to play the milled card, from exile.
func TestArkOfHungerPlaysTheMilledCardFromExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	milledExiledRestInPeace(g)
	ark := effectstest.PushCatalogPermanent(g, me.ID, "Ark of Hunger", "Artifact", milledExiledOracle(t, "Ark of Hunger"), false)
	bear := effectstest.ZnrStackLibrary(me, game.Card{Name: "Milled Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})[0]
	effectstest.B16Activate(t, g, me.ID, ark, 0, game.ActivateAbilityParams{})
	requireExiled(t, g, bear)
	life := opp.Life
	effectstest.FloatForTest(g, me, "GG")
	if err := g.CastSpell(me.ID, bear, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("cast the milled card from exile: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(effectstest.BattlefieldIDsNamed(g, "Milled Bear")) != 1 {
		t.Error("the milled Bear did not resolve")
	}
	if opp.Life != life {
		t.Error("the Ark drained, but no card left a graveyard")
	}
}

// Each player mills, and my Leyline of the Void exiles only the opponents'
// cards: another player's card is taken from exile, mine from my graveyard.
func TestGyrudaOffersAnOpponentsExiledMilledCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushTokenReplacementCard(g, effectstest.LeylineOfTheVoidOracle, "Leyline of the Void", "Enchantment", me.ID)
	mine := effectstest.ZnrStackLibrary(me, game.Card{Name: "My Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})[0]
	theirs := effectstest.ZnrStackLibrary(opp, game.Card{Name: "Their Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})[0]
	effectstest.CastCatalogSpell(t, g, "Gyruda, Doom of Depths", "Legendary Creature — Demon Kraken", milledExiledOracle(t, "Gyruda, Doom of Depths"), nil)
	effectstest.PassPriorityAroundTable(t, g)
	requireExiled(t, g, theirs)
	if !me.Graveyard.Contains(mine) {
		t.Fatal("setup: my own card reaches my graveyard")
	}
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil || len(pick.ChooseCards) != 2 || !effectstest.HasID(pick.ChooseCards, mine) || !effectstest.HasID(pick.ChooseCards, theirs) {
		t.Fatalf("offer %+v, want both Bears", pick)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, theirs)
	on := effectstest.BattlefieldIDsNamed(g, "Their Bear")
	if len(on) != 1 {
		t.Fatalf("%d of their Bear on the battlefield, want 1", len(on))
	}
	if c := effectstest.FindTestCard(g, on[0]); c.Controller != me.ID || c.Owner != opp.ID {
		t.Error("the Bear should be mine to control and theirs to own")
	}
}

// Dryad Militant exiles only the instant, so one pick spans two zones.
func TestRipplesOfUndeathPicksAcrossTheGraveyardAndExile(t *testing.T) {
	for _, takeExiled := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushPermanentForTest(g, me.ID, "Ripples of Undeath", effectstest.RipplesOfUndeathOracle, "Enchantment")
		effectstest.PushTestPermanent(g, g.Seats[2].ID, game.Card{Name: "Dryad Militant", OracleID: milledExiledOracle(t, "Dryad Militant"),
			TypeLine: "Creature — Dryad Soldier", Power: 2, Toughness: 1})
		bear := effectstest.SeedLibraryTop(me, "Milled Bear", "Creature — Bear", "{G}")
		bolt := effectstest.SeedLibraryTop(me, "Milled Bolt", "Instant", "{R}")
		effectstest.AdvanceToPrecombatMainOf(t, g, 0)
		effectstest.PassPriorityAroundTable(t, g)
		requireExiled(t, g, bolt)
		if !me.Graveyard.Contains(bear) {
			t.Fatal("setup: the creature card reaches the graveyard")
		}
		effectstest.B06AddMana(me, "B")
		effectstest.AnswerPayUnless(t, g, me.ID, true)
		pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
		if pick == nil || len(pick.ChooseCards) != 3 || !effectstest.HasID(pick.ChooseCards, bolt) {
			t.Fatalf("offer %+v, want all three milled cards", pick)
		}
		take := bear
		if takeExiled {
			take = bolt
		}
		effectstest.AnswerChooseCards(t, g, me.ID, take)
		if !me.Hand.Contains(take) {
			t.Errorf("exiled=%v: the picked card is not in hand", takeExiled)
		}
	}
}

// "Put into your graveyard this way" is a different sentence: an exiled card
// was milled and never got there.
func TestPutIntoTheGraveyardThisWayIgnoresAnExiledCard(t *testing.T) {
	for _, exiled := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		effectstest.AdvanceToMain(t, g)
		if exiled {
			milledExiledRestInPeace(g)
		}
		for range 3 {
			effectstest.SeedLibraryTop(me, "Milled Bear", "Creature — Bear", "{G}")
		}
		wantLoss, wantZombies := 4, 1
		if exiled {
			wantLoss, wantZombies = 0, 0
		}
		life := opp.Life
		effectstest.CastXSpell(t, g, "Liliana's Indignation", "Sorcery", milledExiledOracle(t, "Liliana's Indignation"), "{X}{B}", 2, effectstest.Pr6Player(opp.ID))
		effectstest.PassPriorityAroundTable(t, g)
		if got := life - opp.Life; got != wantLoss {
			t.Errorf("exiled=%v: Liliana's Indignation took %d life, want %d", exiled, got, wantLoss)
		}
		effectstest.CastXSpell(t, g, "Dread Summons", "Sorcery", milledExiledOracle(t, "Dread Summons"), "{X}{B}{B}", 1, nil)
		effectstest.PassPriorityAroundTable(t, g)
		if got := len(effectstest.BattlefieldIDsNamed(g, "Zombie")); got != wantZombies {
			t.Errorf("exiled=%v: Dread Summons made %d Zombies, want %d", exiled, got, wantZombies)
		}
	}
}
