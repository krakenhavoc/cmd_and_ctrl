package testst

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Brewing Chef (S82 gap8 g024, seam S8-12): take a card that creates a
// token from the top six, and pump creature tokens per differently named
// token.

const brewingChefOracle = "46a87237-ff14-4b74-ba7f-ad21ab5ee837"

func TestTheBrewingChefIsFull(t *testing.T) {
	spec, ok := effects.Lookup(brewingChefOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("spec = %+v", spec)
	}
}

func TestTheBrewingChefTakesOnlyATokenMaker(t *testing.T) {
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		"maker": {Name: "Maker", Text: "When this enters, create a 1/1 white Soldier creature token."},
		"clue":  {Name: "Sleuth", Text: "Investigate. (Create a Clue token. It's an artifact with \"{2}, Sacrifice this artifact: Draw a card.\")"},
		"plain": {Name: "Plain", Text: "Flying"},
	})
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.Msc18Library(me, 4)
	var maker, clue, plain uuid.UUID
	g.WithWriteLock(func() {
		for _, c := range []struct {
			id     *uuid.UUID
			oracle string
		}{{&plain, "plain"}, {&clue, "clue"}, {&maker, "maker"}} {
			*c.id = uuid.New()
			me.Library.PushTop(game.Card{InstanceID: *c.id, Name: c.oracle, TypeLine: "Sorcery", OracleID: c.oracle, Owner: me.ID, Controller: me.ID})
		}
	})
	effectstest.EnterFromHand(t, g, me.ID, "The Brewing Chef", "Legendary Creature — Human Chef", brewingChefOracle)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no reveal prompt")
	}
	cands := pick.ChooseCards
	if !slices.Contains(cands, maker) || !slices.Contains(cands, clue) || slices.Contains(cands, plain) {
		t.Fatalf("offered %v; want the two token makers (%v, %v) and not %v", cands, maker, clue, plain)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, maker)
	effectstest.PassPriorityAroundTable(t, g)
	if !slices.ContainsFunc(me.Hand.Cards, func(c game.Card) bool { return c.InstanceID == maker }) {
		t.Error("the token maker is not in hand")
	}
	top := me.Library.Cards[len(me.Library.Cards)-1]
	if top.InstanceID == clue || top.InstanceID == plain {
		t.Error("the rest stayed on top instead of going to the bottom")
	}
}

func TestTheBrewingChefPumpsCreatureTokensPerDifferentName(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	chef := effectstest.PushCatalogPermanent(g, me.ID, "The Brewing Chef", "Legendary Creature — Human Chef", brewingChefOracle, false)
	s1 := effectstest.B32Token(g, me.ID, "Soldier", 1, 1)
	effectstest.B32Token(g, me.ID, "Soldier", 1, 1)
	effectstest.PushToken(g, me.ID, game.Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure"})
	effectstest.B32Token(g, opp.ID, "Goblin", 1, 1)
	theirs := effectstest.B32Token(g, opp.ID, "Zombie", 1, 1)
	g.BumpLayerVersionForTest()
	// Two different names among my tokens (Soldier, Treasure).
	if c := effectstest.LayeredCard(t, g, s1).Effective(); c.Power != 3 || c.Toughness != 3 {
		t.Errorf("my Soldier is %d/%d, want 3/3", c.Power, c.Toughness)
	}
	if c := effectstest.LayeredCard(t, g, theirs).Effective(); c.Power != 1 {
		t.Errorf("an opponent's token is %d/%d, want 1/1", c.Power, c.Toughness)
	}
	base := effectstest.FindBattlefieldCardForTest(g, chef).Power
	if c := effectstest.LayeredCard(t, g, chef).Effective(); c.Power != base {
		t.Errorf("the Chef (not a token) has power %d, want its own %d", c.Power, base)
	}
}
