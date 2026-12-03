package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f124_cards_test.go — S82 GAP7 batch f124 (#6479): Alchemy cards
// with perpetual changes (seam S7-04).

const (
	f124SpeartailOracle = "35c516e7-4431-4f23-a8a7-dbc8c0bbb615"
	f124AngelOracle     = "b7416785-651a-403b-ae64-8bc7251b5d3a"
	f124MycoidOracle    = "ee2cd22f-d159-42a2-bbe1-a7d53c0d658f"
)

func TestF124EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f124SpeartailOracle: "Stalwart Speartail", f124AngelOracle: "Angel of Unity", f124MycoidOracle: "Mycoid Resurrection",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f124Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f124Put(z *game.Zone, c game.Card, owner uuid.UUID) uuid.UUID {
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = owner, owner
	z.PushTop(c)
	return c.InstanceID
}

func f124Zone(g *game.Game, id uuid.UUID) game.ZoneKind {
	if z := g.FindCardZoneForEffect(id); z != nil {
		return z.Kind
	}
	return ""
}

func f124EmptyHand(me *game.Player) {
	for me.Hand.Size() > 0 {
		_, _ = me.Hand.PopTop()
	}
}

// --- Stalwart Speartail ------------------------------------------------------

func TestF124SpeartailEnrageGrowsOtherDinosaursEverywhere(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f124EmptyHand(me)
	tail := effectstest.B12Push(g, me.ID, "Stalwart Speartail", "Creature — Dinosaur", f124SpeartailOracle, 4, 4)
	other := effectstest.B12Push(g, me.ID, "Raptor", "Creature — Dinosaur", "", 2, 2)
	bear := effectstest.B12Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	handDino := f124Put(me.Hand, game.Card{Name: "Hand Rex", TypeLine: "Creature — Dinosaur", Power: 3, Toughness: 3}, me.ID)
	libDino := f124Put(me.Library, game.Card{Name: "Library Rex", TypeLine: "Creature — Dinosaur", Power: 3, Toughness: 3}, me.ID)
	handBear := f124Put(me.Hand, game.Card{Name: "Hand Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, me.ID)
	effectstest.Cmdr2B08Damage(g, bear, tail, 1)
	effectstest.PassPriorityAroundTable(t, g)
	for name, id := range map[string]uuid.UUID{"the other Dinosaur": other, "the Dinosaur in hand": handDino, "the Dinosaur in the library": libDino} {
		if n := len(f124Card(g, id).Perpetual); n != 1 {
			t.Errorf("%s has %d changes, want 1", name, n)
		}
	}
	for name, id := range map[string]uuid.UUID{"Speartail": tail, "a Bear": bear, "a Bear in hand": handBear} {
		if n := len(f124Card(g, id).Perpetual); n != 0 {
			t.Errorf("%s has %d changes, want 0", name, n)
		}
	}
	if c := f124Card(g, other); c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("the other Dinosaur is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
}

func TestF124SpeartailAttackDamagesEveryCreatureAndPlaneswalker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := effectstest.M3cb1Opponent(g)
	tail := effectstest.B12Push(g, me.ID, "Stalwart Speartail", "Creature — Dinosaur", f124SpeartailOracle, 4, 4)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, tail).SummonedThisTurn = false })
	small := effectstest.B12Push(g, opp.ID, "Llanowar Elves", "Creature — Elf Druid", "", 1, 1)
	big := effectstest.B12Push(g, opp.ID, "Hill Giant", "Creature — Giant", "", 3, 3)
	effectstest.DeclareAttack(t, g, opp.ID, tail)
	effectstest.PassPriorityAroundTable(t, g)
	if z := f124Zone(g, small); z != game.ZoneGraveyard {
		t.Errorf("the 1/1 is in %s, want the graveyard", z)
	}
	if z := f124Zone(g, big); z != game.ZoneBattlefield {
		t.Errorf("the 3/3 is in %s, want the battlefield", z)
	}
}

// --- Angel of Unity ----------------------------------------------------------

func TestF124AngelOfUnityGrowsAPartyCreatureCardOnEnteringAndOnAPartySpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f124EmptyHand(me)
	cleric := f124Put(me.Hand, game.Card{Name: "Healer", TypeLine: "Creature — Human Cleric", Power: 1, Toughness: 1}, me.ID)
	bear := f124Put(me.Hand, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, me.ID)
	f124Put(me.Hand, game.Card{Name: "Shock", TypeLine: "Instant"}, me.ID)
	effectstest.CastCatalogSpell(t, g, "Angel of Unity", "Creature — Angel Cleric", f124AngelOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no prompt on entering")
	}
	if len(pick.ChooseCards) != 1 || pick.ChooseCards[0] != cleric {
		t.Fatalf("offered %v, want only the Cleric card", pick.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, cleric)
	effectstest.PassPriorityAroundTable(t, g)
	if c := f124Card(g, cleric); c.CurrentPower() != 2 || c.CurrentToughness() != 2 {
		t.Fatalf("the Cleric card is %d/%d, want 2/2", c.CurrentPower(), c.CurrentToughness())
	}
	// A party spell cast later is one more trigger.
	rogue := game.Card{InstanceID: uuid.New(), Name: "Thief", TypeLine: "Creature — Human Rogue", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(rogue)
	if err := g.CastSpell(me.ID, rogue.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick = effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no prompt on casting a party spell")
	}
	if slices.Contains(pick.ChooseCards, bear) {
		t.Error("a Bear was offered as a party creature card")
	}
}

// --- Mycoid Resurrection -----------------------------------------------------

func TestF124MycoidResurrectionGrowsGraveyardCreaturesByTheCountThenReturnsOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	f124EmptyHand(me)
	a := f124Put(me.Graveyard, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}, me.ID)
	b := f124Put(me.Graveyard, game.Card{Name: "Hill Giant", TypeLine: "Creature — Giant", Power: 3, Toughness: 3}, me.ID)
	rock := f124Put(me.Graveyard, game.Card{Name: "Sol Ring", TypeLine: "Artifact"}, me.ID)
	spell := f124Put(me.Graveyard, game.Card{Name: "Shock", TypeLine: "Instant"}, me.ID)
	effectstest.CastCatalogSpell(t, g, "Mycoid Resurrection", "Sorcery", f124MycoidOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	// Three permanent cards (two creatures and an artifact): +3/+3 each.
	if c := f124Card(g, a); c.CurrentPower() != 5 || c.CurrentToughness() != 5 {
		t.Errorf("the Bear card is %d/%d, want 5/5", c.CurrentPower(), c.CurrentToughness())
	}
	if c := f124Card(g, b); c.CurrentPower() != 6 {
		t.Errorf("the Giant card has power %d, want 6", c.CurrentPower())
	}
	for _, id := range []uuid.UUID{rock, spell} {
		if n := len(f124Card(g, id).Perpetual); n != 0 {
			t.Errorf("a noncreature card changed (%d)", n)
		}
	}
	effectstest.AnswerChooseCards(t, g, me.ID, b)
	effectstest.PassPriorityAroundTable(t, g)
	if z := f124Zone(g, b); z != game.ZoneBattlefield {
		t.Fatalf("the chosen creature is in %s, want the battlefield", z)
	}
	if z := f124Zone(g, a); z != game.ZoneGraveyard {
		t.Errorf("the other creature card is in %s, want the graveyard", z)
	}
	if c := f124Card(g, b); c.CurrentPower() != 6 || c.CurrentToughness() != 6 {
		t.Errorf("it returned as %d/%d, want 6/6", c.CurrentPower(), c.CurrentToughness())
	}
}
