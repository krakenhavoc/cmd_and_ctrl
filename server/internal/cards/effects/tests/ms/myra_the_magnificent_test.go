package testsms

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// myra_the_magnificent_test.go — S9-14: a repeating delayed trigger bound
// to an Attraction's visits, for as long as that Attraction stays.

const (
	myraOracle        = "4f0c3154-1917-4bb5-9ba2-446943a88808"
	myraDivinationOID = "273b339c-964b-4a18-8eb5-ceb8abcdfd9e"
)

func myraTable(t *testing.T) (*game.Game, *game.Player, uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMainOf(t, g, 0)
	myra := effectstest.B12Push(g, me.ID, "Myra the Magnificent", "Legendary Creature — Human Performer", myraOracle, 2, 4)
	ride := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Test Ride", TypeLine: "Artifact — Attraction",
		Owner: me.ID, Controller: me.ID, AttractionLights: []int{1, 2, 3, 4, 5, 6}})
	div := game.NewCard("Divination", me.ID)
	div.TypeLine, div.ManaCost, div.OracleID = "Sorcery", "{2}{U}", myraDivinationOID
	me.Graveyard.PushTop(div)
	return g, me, myra, ride, div.InstanceID
}

func myraActivate(t *testing.T, g *game.Game, me *game.Player, myra, card uuid.UUID, x int) error {
	t.Helper()
	effectstest.FloatForTest(g, me, "CCC")
	return g.ActivateCatalogAbility(me.ID, myra, 0, game.ActivateAbilityParams{XValue: x, Targets: effectstest.CardRefs(card)})
}

func myraVisit(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.RollToVisitForEffect(me.ID, uuid.Nil); err != nil {
			t.Fatalf("roll to visit: %v", err)
		}
	})
	effectstest.PassPriorityAroundTable(t, g)
}

func TestMyraTheMagnificentCopiesTheExiledCardOnEachVisit(t *testing.T) {
	g, me, myra, ride, div := myraTable(t)
	if err := myraActivate(t, g, me, myra, div, 3); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPermanentPicks(t, g, me.ID, map[uuid.UUID][]uuid.UUID{me.ID: {ride}})
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(div) {
		t.Fatal("Divination was not exiled")
	}
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == ride && c.Counters["midway"] != 1 {
			t.Fatalf("the Attraction has %d midway counters, want 1", c.Counters["midway"])
		}
	}
	for visit := 1; visit <= 2; visit++ {
		hand := len(me.Hand.Cards)
		myraVisit(t, g, me)
		cp := effectstest.CopyOf(t, g, "Divination")
		if err := effectstest.CastCopy(g, me.ID, cp.InstanceID, true); err != nil {
			t.Fatalf("visit %d: casting the copy free: %v", visit, err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if got := len(me.Hand.Cards); got != hand+2 {
			t.Fatalf("visit %d: hand %d, want %d (the copy drew two)", visit, got, hand+2)
		}
		if !g.Exile.Contains(div) {
			t.Fatalf("visit %d: the exiled card left exile", visit)
		}
	}
}

func TestMyraTheMagnificentEndsWhenTheAttractionLeaves(t *testing.T) {
	g, me, myra, ride, div := myraTable(t)
	if err := myraActivate(t, g, me, myra, div, 3); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPermanentPicks(t, g, me.ID, map[uuid.UUID][]uuid.UUID{me.ID: {ride}})
	effectstest.PassPriorityAroundTable(t, g)
	// The Attraction leaves and comes back: a new object (CR 400.7).
	g.WithWriteLock(func() { _ = g.BounceToHandForEffect(ride) })
	for i := range me.Hand.Cards {
		if me.Hand.Cards[i].InstanceID == ride {
			me.Hand.Cards[i].AttractionLights = []int{1, 2, 3, 4, 5, 6}
		}
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, ride); err != nil {
		t.Fatalf("return: %v", err)
	}
	seq := len(g.Events)
	myraVisit(t, g, me)
	visited := false
	for _, ev := range g.Events[seq:] {
		if ev.Kind == game.EventVisitAttraction && ev.CardID == ride {
			visited = true
		}
	}
	if !visited {
		t.Fatal("the returned Attraction was not visited, so the test proves nothing")
	}
	for _, c := range g.Exile.Cards {
		if c.Name == "Divination" && c.InstanceID != div {
			t.Fatal("a copy was made for a visit to a new Attraction object")
		}
	}
}

func TestMyraTheMagnificentRefusesAWrongManaValue(t *testing.T) {
	g, me, myra, _, div := myraTable(t)
	effectstest.FloatForTest(g, me, "CC")
	if err := g.ActivateCatalogAbility(me.ID, myra, 0, game.ActivateAbilityParams{XValue: 2, Targets: effectstest.CardRefs(div), Strict: true}); err == nil {
		t.Fatal("X=2 targeted a mana value 3 card")
	}
}

func TestMyraTheMagnificentOpensAnAttractionOnACastFromHand(t *testing.T) {
	g, me, _, _, _ := myraTable(t)
	me.AttractionDeck = &game.Zone{Kind: game.ZoneCommand, Owner: me.ID}
	me.AttractionDeck.PushTop(game.Card{InstanceID: uuid.New(), Name: "Deck Ride", TypeLine: "Artifact — Attraction", Owner: me.ID, Controller: me.ID})
	spell := game.NewCard("Opt", me.ID)
	spell.TypeLine, spell.ManaCost = "Instant", "{U}"
	me.Hand.PushTop(spell)
	effectstest.FloatForTest(g, me, "U")
	if err := g.CastSpell(me.ID, spell.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.AttractionDeck.Cards) != 0 {
		t.Fatal("no Attraction was opened")
	}
}
